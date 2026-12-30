<p align="center"><img src="logo.svg" width="120" alt="ModelSwitch logo"></p>

# ModelSwitch

**The right local model for each job, chosen automatically.**

A small model answers quickly but struggles with hard questions. A big model does better but is slow on an ordinary PC. ModelSwitch sits between your app and [Ollama](https://ollama.com), looks at each request, and passes it to a small, medium or large model.

```
Your app  ->  ModelSwitch  ->  Ollama
                  |-- simple  ->  small model
                  |-- medium  ->  medium model
                  |-- hard    ->  big model
```

## Features
- Automatic model choice, with `/hard` to force the big one
- Install models from the app, all at once or one by one, with a progress bar
- Choose which model handles each level
- Works with apps that accept a local OpenAI, Ollama or Anthropic address
- Windows and Linux, x64 and ARM
- Asks before updating itself

The three bars in the logo stand for the three model sizes.

## Install
Install Ollama first, then download from the Releases page.

| System | File |
|---|---|
| Windows, Intel or AMD | `ModelSwitch-Setup-x64.exe` |
| Windows on ARM | `ModelSwitch-Setup-arm64.exe` |
| Linux, Intel or AMD | `ModelSwitch-linux-x64.tar.gz` |
| Linux on ARM | `ModelSwitch-linux-arm64.tar.gz` |

Windows may warn you because the installer is not code-signed.

Linux: `mkdir ms && tar -xzf ModelSwitch-linux-x64.tar.gz -C ms && sh ms/install.sh`

## Use
Open ModelSwitch and keep its window open. The screen at http://127.0.0.1:11500 lets you install models and choose one for each level.

| Level | Chosen when | Default |
|---|---|---|
| Simple | short, everyday messages | `qwen3.5:2b` |
| Medium | over 250 characters, uses tools, or asks to explain, write, compare or plan | `qwen3.5:4b` |
| Hard | over 1500 characters, mentions code, debugging or design, or starts with `/hard` | `qwen3.5:9b` |

This is a guess from keywords and length, so it can be wrong.

## Connect apps
- OpenAI-style apps: `http://127.0.0.1:11500/v1`, model `auto`, any key.
- Ollama or Anthropic style apps: `http://127.0.0.1:11500`.
- Open Ultron: set `OLLAMA_HOST=http://127.0.0.1:11500` in `.openjarvis/cloud-keys.env`.
- OpenJarvis: set `host` under `[engine.ollama]` in `.openjarvis/config.toml`.
- Claude Code, Codex, OpenCode: `modelswitch run claude` (or `codex`, `opencode`).

Connections to these apps have not yet been tested with the real programs.

## Security
Listens only on this computer and blocks requests from other websites. Other programs on your computer can use it. It has not had a security audit. Updates are installed only when you click, after a SHA-256 check against GitHub.

## Updates
Enter `username/modelswitch` under Updates. A release with a different version tag than yours shows **Update now**. Set `version` in `extra.go` to match each new tag.

## Build
```
GOOS=windows GOARCH=amd64 go build -o modelswitch-x64.exe .
makensis -DARCH=x64 setup.nsi
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o modelswitch-linux-x64 .
go test ./...
```
Use `arm64` for ARM. License: MIT.

## Credits
Built with help from Claude, by Anthropic.
