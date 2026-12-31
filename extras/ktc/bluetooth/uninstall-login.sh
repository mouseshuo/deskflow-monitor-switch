#!/bin/bash
set -eu
label=io.github.mouseshuo.ktc-deskflow
plist="$HOME/Library/LaunchAgents/$label.plist"
domain="gui/$(id -u)"
if launchctl print "$domain/$label" >/dev/null 2>&1; then launchctl bootout "$domain/$label";fi
if [ -e "$plist" ] && [ "$(plutil -extract Label raw -o - "$plist")" = "$label" ]; then rm "$plist";fi
printf '%s\n' 'KTC login item removed. Running apps have not been stopped.'
