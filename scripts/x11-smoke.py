#!/usr/bin/env python3
"""Run inside an isolated Xvfb session on a Linux CI runner. No real desktops."""
import ctypes as c
import os
from pathlib import Path
from select import select
import subprocess
import sys

if os.environ.get("GITHUB_ACTIONS") != "true" or not os.environ.get("DISPLAY","").startswith(":"):
    raise SystemExit("Only run this smoke test inside the CI Xvfb session")

x = c.CDLL("libX11.so.6")
xt = c.CDLL("libXtst.so.6")
x.XOpenDisplay.argtypes = [c.c_char_p]
x.XOpenDisplay.restype = c.c_void_p
x.XFlush.argtypes = [c.c_void_p]
xt.XTestFakeButtonEvent.argtypes = [c.c_void_p, c.c_uint, c.c_int, c.c_ulong]
dpy = x.XOpenDisplay(None)
assert dpy
helper = Path(__file__).resolve().parents[1] / "internal/display/linux_button.py"
proc = subprocess.Popen([sys.executable, "-I", "-S", str(helper)],
                        stdin=subprocess.PIPE, stdout=subprocess.PIPE, bufsize=0)
try:
    assert select([proc.stdout], [], [], 5)[0]
    assert proc.stdout.readline().strip() == b"ready"
    for button in (3, 1, 2, 4, 1):
        assert xt.XTestFakeButtonEvent(dpy, button, 1, 0)
        assert xt.XTestFakeButtonEvent(dpy, button, 0, 0)
    x.XFlush(dpy)
    for _ in range(2):
        assert select([proc.stdout], [], [], 4)[0], "click timeout"
        assert proc.stdout.readline().strip() == b"left"
    assert not select([proc.stdout], [], [], 0.3)[0]
    proc.stdin.close()
    assert proc.wait(3) == 0
finally:
    if proc.poll() is None:
        proc.terminate()
        proc.wait(3)
print("PASS: X11 left clicks only, EOF shutdown")
