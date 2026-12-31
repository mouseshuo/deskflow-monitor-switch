#!/bin/sh
# Per-user launcher. No services or elevated permissions.
set -eu
cd "$(dirname "$0")"
bin="$HOME/.local/bin"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
apps="$data/applications"
icons="$data/icons/hicolor/256x256/apps"
case "$HOME" in
    *\"*|*\\*|*%*|*'$'*|*'`'*|*'
'*) echo 'Please run deskflow-switch directly on this home directory.' >&2; exit 2 ;;
esac
mkdir -p "$bin" "$apps" "$icons"
install -m 755 deskflow-switch "$bin/deskflow-switch"
install -m 644 deskflow-switch.png "$icons/deskflow-switch.png"
cat > "$apps/deskflow-switch.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Deskflow Monitor Switch
Comment=Switch an external monitor when Deskflow moves the pointer
Comment[zh_CN]=跟随 Deskflow 切换外接显示器输入源
Exec="$bin/deskflow-switch" open
Icon=deskflow-switch
Terminal=false
Categories=Utility;Settings;
EOF
printf 'Installed in %s\n' "$bin/deskflow-switch"
