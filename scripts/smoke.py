#!/usr/bin/env python3
"""Exercise a built application using only an isolated virtual monitor."""
import argparse
import json
from pathlib import Path
import subprocess
import tempfile
import time


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("binary", type=Path)
    parser.add_argument("--tray", action="store_true", help="also check a real desktop tray")
    args = parser.parse_args()
    executable = args.binary.resolve(strict=True)
    flags = getattr(subprocess, "CREATE_NO_WINDOW", 0)
    with tempfile.TemporaryDirectory(prefix="switch smoke ") as d:
        profile = Path(d) / "sample profile.json"
        cli = [str(executable), "--config", str(profile), "--demo", "--json"]

        def call(*command):
            result = subprocess.run(cli + list(command), capture_output=True, text=True, encoding="utf-8",
                                    creationflags=flags, timeout=15)
            if result.returncode:
                raise RuntimeError(f"Failed {command}: {result.stderr.strip()}")
            return json.loads(result.stdout) if result.stdout.strip() else {}

        start = cli + ["--no-browser"] + ([] if args.tray else ["--no-tray"]) + ["run"]
        p = subprocess.Popen(start, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE,
                             text=True, encoding="utf-8", creationflags=flags)
        try:
            until = time.monotonic() + 12
            while time.monotonic() < until:
                if p.poll() is not None:
                    raise RuntimeError("Exited before ready: " + p.stderr.read())
                # A CLI client also takes an exclusive lock for one-shot actions.
                # Wait for the first listener to acquire its lease.
                time.sleep(0.15)
                state = call("status")
                if state.get("input") == 15:
                    break
            else:
                raise RuntimeError("The demo controller was not ready")
            assert state["demo"] and state["config"]["mode"] == "click"
            assert call("list")[0]["id"] == "virtual:practice"
            assert call("probe")["input"] == 15
            assert call("demo-remote")["armed"]
            assert call("confirm")["input"] == 18
            assert call("pause")["paused"]
            assert not call("demo-local")["armed"]
            assert not call("resume")["paused"]
            assert call("switch", "local")["input"] == 15
            assert call("configure", "--mode", "follow")["mode"] == "follow"
            call("demo-remote")
            for _ in range(25):
                if call("status")["input"] == 18:
                    break
                time.sleep(0.05)
            else:
                raise RuntimeError("follow mode did not switch")
            if args.tray:
                issue = call("status").get("trayIssue")
                if issue:
                    raise RuntimeError(issue)
            call("stop")
            assert p.wait(8) == 0
            assert not profile.exists()
        finally:
            if p.poll() is None:
                p.terminate()
                p.wait(6)
        print("PASS: virtual handoff, confirmation, pause, resume, manual, follow and clean shutdown")


if __name__ == "__main__":
    main()
