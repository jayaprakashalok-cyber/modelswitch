package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// set at build time with -ldflags "-X main.repo=user/modelswitch -X main.version=v1.1.0"
var version = "v1.4.0"

var api = "https://api.github.com"

var percent atomic.Int32

type counter struct {
	r           io.Reader
	done, total int64
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.done += int64(n)
	if c.total > 0 {
		percent.Store(int32(100 * c.done / c.total))
	}
	return n, err
}

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]{1,39}/[A-Za-z0-9._-]{1,100}$`)

func repoPath() string { h, _ := os.UserHomeDir(); return filepath.Join(h, ".modelswitch-repo") }

// the GitHub "user/project" to take updates from, saved from the app screen
func getRepo() string {
	b, _ := os.ReadFile(repoPath())
	if s := strings.TrimSpace(string(b)); repoName.MatchString(s) {
		return s
	}
	return ""
}

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name, Digest string
		URL          string `json:"browser_download_url"`
	}
}

func latest() (r release) {
	repo := getRepo()
	if repo == "" {
		return
	}
	c := http.Client{Timeout: 5 * time.Second}
	res, err := c.Get(api + "/repos/" + repo + "/releases/latest")
	if err != nil {
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 200 {
		json.NewDecoder(res.Body).Decode(&r)
	}
	return
}

func newVersion() string {
	if t := latest().Tag; t != version {
		return t
	}
	return ""
}

// downloads the new installer, checks it against GitHub's SHA-256, installs it
func update() error {
	percent.Store(0)
	for _, a := range latest().Assets {
		if a.Name != assetName() {
			continue
		}
		res, err := http.Get(a.URL)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(&counter{r: res.Body, total: res.ContentLength})
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if a.Digest != "sha256:"+hex.EncodeToString(sum[:]) {
			return errors.New("download failed the safety check")
		}
		f, err := os.CreateTemp("", "modelswitch-*.exe")
		if err != nil {
			return err
		}
		f.Write(data)
		f.Chmod(0755)
		f.Close()
		self, _ := os.Executable()
		return install(f.Name(), self)
	}
	return errors.New("no installer found in the latest release")
}

// sets up a known app for this run only; the app's own settings files are not edited
func connect(args []string, base string) ([]string, []string) {
	env := []string{"OPENAI_BASE_URL=" + base + "/v1", "OPENAI_API_KEY=local", "OLLAMA_HOST=" + base,
		"ANTHROPIC_BASE_URL=" + base, "ANTHROPIC_AUTH_TOKEN=local", "ANTHROPIC_API_KEY="}
	switch strings.ToLower(args[0]) {
	case "claude":
		args = append(args, "--model", "auto")
	case "codex":
		for _, c := range []string{"model_provider='modelswitch'", "model_providers.modelswitch.name='ModelSwitch'",
			"model_providers.modelswitch.base_url='" + base + "/v1'", "model_providers.modelswitch.wire_api='responses'"} {
			args = append(args, "-c", c)
		}
		args = append(args, "-m", "auto")
	case "opencode":
		env = append(env, `OPENCODE_CONFIG_CONTENT={"model":"modelswitch/auto","provider":{"modelswitch":{"npm":"@ai-sdk/openai-compatible","options":{"baseURL":"`+base+`/v1","apiKey":"local"},"models":{"auto":{}}}}}`)
	}
	return args, env
}
