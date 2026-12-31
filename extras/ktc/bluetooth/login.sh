#!/bin/bash
# Run once per GUI login. No KeepAlive. Manually quitting either app is respected.
set -eu
umask 077
base="$HOME/Library/Application Support/KtcDeskflowLink"
helper="$HOME/Applications/KTC Direct.app"
client="/Applications/Deskflow.app"
log="$base/login.log"
if [ ! -d "$base" ]; then exit 2; fi
if [ -e "$log" ] && [ "$(stat -f %z "$log")" -gt 65536 ]; then : > "$log"; fi
note() { printf '%s %s\n' "$(date -u +%FT%TZ)" "$1" >> "$log"; }
note "Login entry started"
if [ ! -d "$client" ]; then note "Deskflow not installed"; exit 1; fi
if [ -d "$helper" ] && [ -s "$base/direct.conf" ] && [ -s "$base/pair.conf" ] && [ -f "$base/direct.enabled" ] && [ ! -f "$base/direct.stop" ]; then
    if ! /usr/bin/pgrep -x KtcDirect >/dev/null; then
        if ! /usr/bin/open -g "$helper"; then note "Could not launch KTC Direct"; fi
    fi
    for n in {1..60}; do
        if /usr/sbin/lsof -nP -a -c KtcDirect -iTCP:24801 -sTCP:LISTEN 2>/dev/null | /usr/bin/grep -q '127.0.0.1:24801'; then
            note "Classic Bluetooth ready"
            break
        fi
        /bin/sleep .2
    done
fi
if ! /usr/bin/pgrep -x Deskflow >/dev/null; then
    /usr/bin/open -g "$client"
    note "Launched Deskflow"
else
    note "Deskflow already running"
fi
# Wait for process exit so a late Windows login can recover after the native
# helper's three connection attempts. The user's Quit always wins.
if [ -f "$base/watch_direct.py" ] && [ -f "$base/direct.enabled" ] && [ ! -f "$base/direct.stop" ]; then
    exec /usr/bin/python3 -I -B "$base/watch_direct.py"
fi
