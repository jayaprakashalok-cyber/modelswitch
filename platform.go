package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func assetName() string {
	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	if runtime.GOOS == "windows" {
		return "ModelSwitch-Setup-" + arch + ".exe"
	}
	return "modelswitch-linux-" + arch
}

func openBrowser(u string) {
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
		return
	}
	exec.Command("xdg-open", u).Start()
}

// puts the downloaded file in place of the running program; restores the old one on failure
func install(downloaded, self string) error {
	os.Remove(self + ".old")
	if err := os.Rename(self, self+".old"); err != nil {
		return err
	}
	var err error
	if runtime.GOOS == "windows" {
		err = exec.Command(downloaded, "/S").Run()
	} else {
		var data []byte
		if data, err = os.ReadFile(downloaded); err == nil {
			err = os.WriteFile(self, data, 0755)
		}
	}
	if err != nil {
		os.Rename(self+".old", self)
	}
	return err
}

func start() {
	self, _ := os.Executable()
	self = strings.TrimSuffix(self, ".old")
	if runtime.GOOS == "windows" {
		exec.Command("cmd", "/c", "start", "", self).Start()
		return
	}
	// same terminal, so closing it still stops the app
	c := exec.Command(self)
	c.Env = append(os.Environ(), "MODELSWITCH_NOBROWSER=1")
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	c.Run()
}
