#!/bin/bash
set -eu
umask 077
cd "$(dirname "$0")"
root="$HOME/Library/Application Support/KtcDeskflowLink"
label=io.github.mouseshuo.ktc-deskflow
plist="$HOME/Library/LaunchAgents/$label.plist"
domain="gui/$(id -u)"
mkdir -p "$root" "$HOME/Library/LaunchAgents"
if [ "$(pwd)" != "$root" ]; then install -m 700 login.sh "$root/login.sh"; install -m 600 watch_direct.py "$root/watch_direct.py"; fi
/bin/bash -n "$root/login.sh"
python3 - "$plist" "$root/login.sh" "$label" <<'PY'
import os,plistlib,sys
target,script,label=sys.argv[1:]
if os.path.exists(target):
    with open(target,'rb') as f:
        old=plistlib.load(f)
    if old.get("Label")!=label or old.get("ProgramArguments")!=['/bin/bash',script]:
        raise RuntimeError("Login item already belongs to a different command")
data=dict(Label=label, ProgramArguments=['/bin/bash',script], RunAtLoad=True, KeepAlive=False, LimitLoadToSessionType='Aqua')
with open(target+'.new','wb') as f:
    plistlib.dump(data,f)
os.replace(target+'.new',target)
PY
plutil -lint "$plist"
if launchctl print "$domain/$label" >/dev/null 2>&1; then launchctl bootout "$domain/$label";fi
launchctl enable "$domain/$label"
launchctl bootstrap "$domain" "$plist"
launchctl print "$domain/$label" | grep -E 'state =|program =|runs =|last exit code|properties ='
