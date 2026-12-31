#!/usr/bin/env python3
"""Exercise Linux CLI, log tail and DDC subprocess boundary with a temporary device only."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time

TOOL = """#!/bin/sh
set -eu
case "$*" in
    'detect --brief')
        printf 'Display 1\\n   I2C bus: /dev/i2c-12345\\n   Monitor: TEST:Virtual display:TEST_SERIAL\\n'
        ;;
    '--bus 12345 getvcp 60 --terse')
        read -r code < "$STORE"
        printf 'VCP 60 SNC x%02x\\n' "$code"
        ;;
    '--bus 12345 setvcp 60 15 --noverify'|'--bus 12345 setvcp 60 18 --noverify')
        printf '%s\\n' "$5" > "$STORE"
        printf '%s\\n' "$5" >> "$STORE.history"
        ;;
    *) exit 4 ;;
esac
"""

def main():
    exe = Path(sys.argv[1]).resolve(strict=True)
    with tempfile.TemporaryDirectory(prefix="switch-virtual-") as d:
        folder = Path(d)
        tool = folder/"ddcutil"
        tool.write_text(TOOL)
        tool.chmod(0o700)
        log = folder/"server.log"
        log.write_text("INFO: leaving computer\n")
        store = folder/"source"
        store.write_text("15\n")
        env = dict(os.environ, HOME=d, PATH=d, STORE=str(store), XDG_SESSION_TYPE="wayland",
                   XDG_CONFIG_HOME=d, XDG_CACHE_HOME=d, WAYLAND_DISPLAY="wayland-test")
        # PATH deliberately contains only our fake ddcutil.
        def call(*args):
            result = subprocess.run([exe, "--json", *args], env=env, capture_output=True,
                                    encoding="utf-8", timeout=8, check=True)
            return json.loads(result.stdout) if result.stdout.strip() else {}
        def wait_for(valid):
            for _ in range(65):
                s = call("status")
                if valid(s):
                    return s
                time.sleep(.06)
            raise RuntimeError("state did not settle")
        def append(line):
            with log.open("a") as f:
                f.write("INFO: "+line+"\n")

        devices = call("list")
        assert len(devices)==1 and "TEST_SERIAL" not in str(devices)
        call("configure","--monitor",devices[0]["id"],"--local-name","host","--remote-name","client",
             "--log",str(log),"--cooldown","100")
        p = subprocess.Popen([exe,"--no-tray","run"],env=env)
        try:
            time.sleep(.5)
            s=wait_for(lambda x:x.get("logReady") and x.get("clickError") and x.get("input")==15)
            assert not s["armed"] and s["side"]=="unknown"
            append('switch from "host" to "client" at 302,40')
            wait_for(lambda x:x.get("armed"))
            assert call("confirm")["input"]==18
            call("configure","--mode","follow")
            wait_for(lambda x:x.get("logReady") and not x["busy"])
            append('switch from "client" to "host" at 0,40')
            wait_for(lambda x:x.get("input")==15)
            assert (folder/"source.history").read_text()=="18\n15\n"
            assert call("login","on")["enabled"]
            assert not call("login","off")["enabled"]
            call("stop")
            assert p.wait(5)==0
        finally:
            if p.poll() is None:
                p.terminate()
                p.wait(5)
    print("PASS: virtual ddcutil, Wayland explicit confirmation, follow, XDG login toggle")


if __name__=="__main__":
    main()
