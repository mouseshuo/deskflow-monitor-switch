#!/bin/bash
# Only import an explicit peer bundle into a fresh per-user installation.
set -eu
umask 077
if [ "$#" != 1 ];then printf 'Usage: bash import-radio.sh /private/transfer/directory\n' >&2;exit 2;fi
base="$HOME/Library/Application Support/KtcDeskflowLink"
/usr/bin/python3 -I - "$1" "$base" <<'PY'
from pathlib import Path
from uuid import UUID
import base64,sys,re,os
source,base=map(Path,sys.argv[1:])
items=['pair.conf','direct.conf','direct.enabled']
if any((base/name).exists() or (base/name).is_symlink() for name in items):
    raise SystemExit("This account already has a Bluetooth configuration. No files changed.")
for name in items[:2]:
    p=source/name
    if not p.is_file() or p.is_symlink() or p.stat().st_size>1024:
        raise SystemExit("Invalid peer bundle")
pair=(source/'pair.conf').read_text(encoding='ascii').splitlines()
route=(source/'direct.conf').read_text(encoding='ascii').splitlines()
try:
    valid=len(pair)==2 and str(UUID(pair[0]))==pair[0].lower() and len(base64.b64decode(pair[1],validate=True))==32
    valid=valid and len(route)==2 and re.fullmatch(r'([0-9A-Fa-f]{2}-){5}[0-9A-Fa-f]{2}',route[0]) and 1<=int(route[1])<=30
except Exception:
    valid=False
if not valid: raise SystemExit("Invalid peer settings")
base.mkdir(mode=0o700,parents=True,exist_ok=True)
for name,values in zip(items,[pair,route,['on']]):
    with (base/name).open('x',encoding='ascii') as out:
        out.write('\n'.join(values)+'\n')
print('Settings imported. Open KTC Direct, then Deskflow.')
PY
