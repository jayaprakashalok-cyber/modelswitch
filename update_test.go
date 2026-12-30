package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestUpdate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	os.WriteFile(repoPath(), []byte("me/modelswitch"), 0600)
	body := []byte("new program")
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			w.Write(body)
			return
		}
		fmt.Fprintf(w, `{"tag_name":"v9","assets":[{"name":%q,"digest":%q,"browser_download_url":"%s/file"}]}`, assetName(), digest, s.URL)
	}))
	defer s.Close()
	api = s.URL
	self, _ := os.Executable()
	defer os.Rename(self+".old", self)
	if newVersion() != "v9" {
		t.Fatal("update not offered")
	}
	digest = "sha256:wrong"
	if update() == nil {
		t.Fatal("bad download was accepted")
	}
	digest = fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	if err := update(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(self); string(got) != "new program" {
		t.Fatal("not replaced")
	}
}
