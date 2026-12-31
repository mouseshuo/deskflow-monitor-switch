#!/usr/bin/env python3
"""Fail if the version's exact six release files aren't present."""
import hashlib
from pathlib import Path
import sys

base = Path(__file__).resolve().parents[1]
version = (base / "VERSION").read_text(encoding="ascii").strip()
folder = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else base / 'dist'
suffixes = ("windows-amd64.exe", "windows-arm64.exe", "linux-amd64.tar.gz",
            "linux-arm64.tar.gz", "macos-universal.zip", "ktc-kit.zip")
lines = []
for suffix in sorted(suffixes):
    filename = f"deskflow-switch-{version}-{suffix}"
    file = folder / filename
    if file.is_symlink() or not file.is_file() or file.stat().st_size < 65536:
        raise SystemExit(f"Missing artifact {filename}")
    lines.append(f"{hashlib.sha256(file.read_bytes()).hexdigest()}  {filename}\n")
with (folder / "SHA256SUMS.txt").open("w", encoding="ascii", newline="\n") as out:
    out.writelines(lines)
print("".join(lines), end="")
