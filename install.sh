#!/bin/sh
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/applications"
install -m 755 modelswitch "$HOME/.local/bin/modelswitch"
printf '[Desktop Entry]\nType=Application\nName=ModelSwitch\nExec="%s/.local/bin/modelswitch"\nTerminal=true\n' "$HOME" > "$HOME/.local/share/applications/modelswitch.desktop"
echo "Installed. Open ModelSwitch from your apps menu, or run ~/.local/bin/modelswitch"
