package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

//go:embed page.html
var page []byte

//go:embed catalog.json
var catalog []byte

const addr = "127.0.0.1:11500"

var (
	up    = &url.URL{Scheme: "http", Host: "127.0.0.1:11434"}
	hard  = regexp.MustCompile(`(?i)\b(code|debug|refactor|architect|prove|analy[sz]e|design|algorithm|step by step|build|optimi[sz]e)\b`)
	mid   = regexp.MustCompile(`(?i)\b(explain|summari[sz]e|compare|write|translate|plan|why|how)\b`)
	routed = []string{"/v1/chat/completions", "/v1/completions", "/v1/messages", "/v1/responses", "/api/chat", "/api/generate"}
)

func cfgPath() string { h, _ := os.UserHomeDir(); return filepath.Join(h, ".modelswitch.json") }

func tiers() map[string]string {
	t := map[string]string{"low": "qwen3.5:2b", "medium": "qwen3.5:4b", "high": "qwen3.5:9b"}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		json.Unmarshal(b, &t)
	}
	return t
}

func installed() []string {
	c := http.Client{Timeout: 5 * time.Second}
	r, err := c.Get(up.String() + "/api/tags")
	if err != nil {
		return nil
	}
	defer r.Body.Close()
	var v struct{ Models []struct{ Name string } }
	json.NewDecoder(r.Body).Decode(&v)
	out := []string{}
	for _, m := range v.Models {
		out = append(out, m.Name)
	}
	return out
}

func text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		s := ""
		for _, p := range x {
			if m, ok := p.(map[string]any); ok {
				s += text(m["text"]) + text(m["content"])
			}
		}
		return s
	}
	return ""
}

func level(b map[string]any) string {
	s := text(b["prompt"])
	list, ok := b["messages"].([]any)
	if !ok {
		list, ok = b["input"].([]any)
		if !ok {
			s += text(b["input"])
		}
	}
	for _, x := range list {
		if m, ok := x.(map[string]any); ok && m["role"] == "user" {
			if t := text(m["content"]); t != "" {
				s = t
			}
		}
	}
	tools, _ := b["tools"].([]any)
	switch {
	case strings.HasPrefix(s, "/hard") || len(s) > 1500 || hard.MatchString(s):
		return "high"
	case len(s) > 250 || len(tools) > 0 || mid.MatchString(s):
		return "medium"
	}
	return "low"
}

func pick(b map[string]any) string {
	t, have, lv := tiers(), installed(), level(b)
	m := t[lv]
	if len(have) > 0 && !slices.Contains(have, m) {
		m = have[0]
		for _, k := range []string{"high", "low", "medium"} {
			if slices.Contains(have, t[k]) {
				m = t[k]
			}
		}
	}
	fmt.Println(lv, "task ->", m)
	return m
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	proxy := &httputil.ReverseProxy{
		FlushInterval: -1,
		Rewrite:       func(r *httputil.ProxyRequest) { r.SetURL(up) },
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			reply(w, 502, map[string]string{"error": "Ollama is not running. Start Ollama and try again."})
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		own := "http://" + r.Host
		o := r.Header.Get("Origin")
		// only this computer, and no requests from other websites
		if (r.Host != addr && r.Host != "localhost:11500") || (o != "" && o != own) {
			reply(w, 403, map[string]string{"error": "Blocked"})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Write(screen())
			return
		}
		if r.Method == "GET" && r.URL.Path == "/state" {
			reply(w, 200, map[string]any{"tiers": tiers(), "installed": installed(), "catalog": json.RawMessage(catalog), "update": newVersion(), "repo": getRepo(), "version": version})
			return
		}
		if r.Method == "GET" && r.URL.Path == "/progress" {
			reply(w, 200, percent.Load())
			return
		}
		if r.Method == "POST" {
			if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				reply(w, 403, map[string]string{"error": "Send application/json"})
				return
			}
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 50<<20))
			var b map[string]any
			if err != nil || json.Unmarshal(raw, &b) != nil || b == nil {
				reply(w, 400, map[string]string{"error": "Bad request"})
				return
			}
			if r.URL.Path == "/repo" {
				s, _ := b["repo"].(string)
				if !repoName.MatchString(s) {
					reply(w, 400, map[string]string{"error": "Use the form username/modelswitch"})
					return
				}
				os.WriteFile(repoPath(), []byte(s), 0600)
				reply(w, 200, b)
				return
			}
			if r.URL.Path == "/update" {
				if err := update(); err != nil {
					reply(w, 500, map[string]string{"error": err.Error()})
					return
				}
				reply(w, 200, b)
				go restart()
				return
			}
			if r.URL.Path == "/tiers" {
				out, _ := json.Marshal(b)
				os.WriteFile(cfgPath(), out, 0600)
				reply(w, 200, b)
				return
			}
			if slices.Contains(routed, r.URL.Path) {
				b["model"] = pick(b)
				raw, _ = json.Marshal(b)
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
		}
		proxy.ServeHTTP(w, r)
	})
}

var srv *http.Server

func restart() {
	time.Sleep(time.Second)
	srv.Close()
	start()
	os.Exit(0)
}

func main() {
	srv = &http.Server{Addr: addr, Handler: handler(), ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	time.Sleep(300 * time.Millisecond)
	if len(os.Args) > 2 && os.Args[1] == "run" {
		args, env := connect(os.Args[2:], "http://"+addr)
		c := exec.Command(args[0], args[1:]...)
		c.Env = append(os.Environ(), env...)
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := c.Run(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}
	if os.Getenv("MODELSWITCH_NOBROWSER") == "" {
		openBrowser("http://" + addr)
	}
	fmt.Println("ModelSwitch is running. Keep this window open.")
	<-errc // already running, or stopped
}

// the screen's instructions are written for Windows; swap them on Linux
func screen() []byte {
	if runtime.GOOS == "windows" {
		return page
	}
	return []byte(strings.NewReplacer(`in PowerShell`, `in a terminal`,
		`&amp; "$env:LOCALAPPDATA\ModelSwitch\modelswitch.exe" run claude`, `~/.local/bin/modelswitch run claude`,
		`.openjarvis\cloud-keys.env`, `~/.openjarvis/cloud-keys.env`, `.openjarvis\config.toml`, `~/.openjarvis/config.toml`,
		`in your user folder, `, ``).Replace(string(page)))
}
