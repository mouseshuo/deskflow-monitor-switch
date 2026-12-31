#!/usr/bin/env python3
"""Build self-contained Windows executables and Linux tarballs without editing the checkout."""
import argparse
import gzip
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
VERSION = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
if not re.fullmatch(r"\d+\.\d+\.\d+", VERSION):
    raise SystemExit("Expected a numeric release version")
PREFIX = f"deskflow-switch-{VERSION}"
WINRES = "github.com/tc-hib/go-winres@v0.3.3"


def release(target, arch, out, tool):
    suffix = ".exe" if target == "windows" else ""
    artifact = f"{PREFIX}-{target}-{arch}"
    with tempfile.TemporaryDirectory(prefix="deskflow-build-") as temp:
        wd = Path(temp)
        for name in ("cmd", "internal", "licenses"):
            shutil.copytree(ROOT / name, wd / name, ignore=shutil.ignore_patterns(
                "*.syso", "*.test", "*.exe", "__pycache__", "*.log"))
        for name in ("go.mod", "LICENSE", "notices.go"):
            shutil.copy2(ROOT / name, wd / name)
        if target == "windows":
            generator = [tool] if tool else ["go", "run", WINRES]
            # Run the generator for the host CPU even when cross-compiling.
            host = os.environ.copy()
            for k in ("GOARCH", "GOOS"):
                host.pop(k, None)
            subprocess.run(generator + [
                "make", "--in", str(ROOT / "packaging/windows/winres.json"),
                "--arch", arch, "--out", "cmd/deskflow-switch/rsrc",
                "--file-version", VERSION, "--product-version", VERSION
            ], check=True, cwd=wd, env=host)
        env = dict(os.environ, GOOS=target, GOARCH=arch, CGO_ENABLED="0")
        binary = wd / ("deskflow-switch" + suffix)
        subprocess.run([
            "go", "build", "-buildvcs=false", "-trimpath", "-ldflags",
            f"-s -w -buildid= -X main.version={VERSION}", "-o", str(binary),
            "./cmd/deskflow-switch"
        ], cwd=wd, env=env, check=True)
        if target == "windows":
            dest = out / (artifact + suffix)
            shutil.copy2(binary, dest)
        else:
            dest = out / (artifact + ".tar.gz")
            # Normalize metadata, including the build user's name and UID.
            with dest.open("wb") as stream, gzip.GzipFile(filename="", mode="wb", fileobj=stream, mtime=0) as gz, tarfile.open(fileobj=gz, mode="w") as bundle:
                for file, name, mode in [
                    (binary, "deskflow-switch", 0o755),
                    (ROOT / "packaging/linux/install.sh", "install.sh", 0o755),
                    (ROOT / "packaging/icon-256.png", "deskflow-switch.png", 0o644),
                    (ROOT / "LICENSE", "LICENSE", 0o644),
                    (ROOT / "licenses/Go.txt", "licenses/Go.txt", 0o644),
                    (ROOT / "packaging/linux/README.txt", "README.txt", 0o644),
                ]:
                    info = tarfile.TarInfo(f"{artifact}/{name}")
                    info.size, info.mode = file.stat().st_size, mode
                    with file.open("rb") as src:
                        bundle.addfile(info, src)
        print(f"Built {dest}", flush=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--target", choices=("all", "windows", "linux"), default="all")
    p.add_argument("--arch", choices=("all", "amd64", "arm64"), default="all")
    p.add_argument("--out", type=Path, default=ROOT / "dist")
    p.add_argument("--winres", default=shutil.which("go-winres"))
    args = p.parse_args()
    out = args.out.resolve()
    out.mkdir(exist_ok=True, parents=True)
    for target in ("windows", "linux") if args.target == "all" else (args.target,):
        for arch in ("amd64", "arm64") if args.arch == "all" else (args.arch,):
            release(target, arch, out, args.winres)


if __name__ == "__main__":
    main()
