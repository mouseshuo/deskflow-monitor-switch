#!/usr/bin/python3
"""Wait on the two login apps. Only retry an explicitly reported radio timeout."""
from contextlib import closing
from pathlib import Path
import datetime
import os
import select
import subprocess
import time

BASE = Path.home() / "Library/Application Support/KtcDeskflowLink"
HELPER = Path.home() / "Applications/KTC Direct.app"
CLIENT = Path("/Applications/Deskflow.app/Contents/MacOS/Deskflow")
RADIO = HELPER / "Contents/MacOS/KtcDirect"

def running(executable):
    candidates = subprocess.run(["/usr/bin/pgrep", "-u", str(os.getuid()), "-x", executable.name],
                                capture_output=True, text=True).stdout.split()
    for pid in candidates:
        command = subprocess.run(["/bin/ps", "-p", pid, "-o", "comm="],
                                 capture_output=True, text=True).stdout.strip()
        if command == str(executable):
            return int(pid)
    return None

def note(text):
    p = BASE / "login.log"
    mode = "w" if p.exists() and p.stat().st_size > 65536 else "a"
    with p.open(mode) as out:
        out.write(datetime.datetime.utcnow().strftime("%Y-%m-%dT%H:%M:%SZ ") + text + "\n")

def timed_out(log, since):
    try:
        if log.stat().st_mtime < since - 1:
            return False
        with log.open("rb") as f:
            f.seek(max(0, log.stat().st_size - 1024))
            tail = f.read().decode("utf-8", errors="ignore").splitlines()
        return bool(tail and tail[-1].endswith(" 经典蓝牙暂不可用"))
    except OSError:
        return False

def enabled():
    return (BASE / "direct.enabled").is_file() and not (BASE / "direct.stop").exists()

def wait_exit(pids, seconds=None):
    # No polling in a healthy session. The kernel wakes us when an app exits.
    with closing(select.kqueue()) as queue:
        events = [select.kevent(pid, filter=select.KQ_FILTER_PROC,
                                flags=select.KQ_EV_ADD | select.KQ_EV_ONESHOT,
                                fflags=select.KQ_NOTE_EXIT) for pid in pids]
        try:
            return bool(queue.control(events, 1, seconds))
        except ProcessLookupError:
            return True

def main():
    since = time.time() - 25
    for _ in range(20):
        gui = running(CLIENT)
        if gui:
            break
        time.sleep(0.25)
    if not gui or not enabled():
        return
    backoff = 15
    while enabled() and running(CLIENT) == gui:
        radio = running(RADIO)
        if radio:
            started = time.monotonic()
            wait_exit([radio, gui])
            if time.monotonic() - started > 240:
                backoff = 15
        if running(CLIENT) != gui or not enabled():
            return
        if not timed_out(BASE / "direct.log", since):
            # An explicit tray quit, user stop, app upgrade or error is final.
            note("Bluetooth helper closed without a radio timeout")
            return
        note("Waiting for the other computer before retrying Bluetooth")
        if wait_exit([gui], backoff) or not enabled() or running(CLIENT) != gui:
            return
        backoff = min(backoff * 2, 60)
        since = time.time()
        if not running(RADIO):
            if subprocess.call(["/usr/bin/open", "-g", str(HELPER)]) != 0:
                return
            for _ in range(24):
                if running(RADIO):
                    break
                time.sleep(0.25)

if __name__ == "__main__":
    main()
