#!/usr/bin/env python3
"""Package an explicit list of Windows and macOS components and their source."""
import argparse
import hashlib
from pathlib import Path
import zipfile

root = Path(__file__).resolve().parents[1]
version = (root / "VERSION").read_text(encoding="ascii").strip()
source = root / "extras/ktc"
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--windows", type=Path, required=True, help="Directory with compiled tray and bluetooth/KtcDirect.exe")
parser.add_argument("--mac", type=Path, required=True, help="Signed, zipped KTC Direct.app")
parser.add_argument("--core", type=Path, required=True, help="Patched build's out/bin directory")
parser.add_argument("--deskflow-archive", type=Path, required=True, help="Matching, unmodified upstream tarball")
parser.add_argument("--out", type=Path, default=root / "dist")
args = parser.parse_args()
args.out.mkdir(exist_ok=True, parents=True)
target = args.out / f"deskflow-switch-{version}-ktc-kit.zip"
upstream = "7c9284e832da79a61de1ab5895005473e6d1d6d8eae2ed5da6902724381ad89b"
if hashlib.sha256(args.deskflow_archive.read_bytes()).hexdigest() != upstream:
    raise SystemExit("The Deskflow source archive does not match this release")

with zipfile.ZipFile(args.mac) as bundle:
    expected = {
        "KTC Direct.app/Contents/MacOS/KtcDirect",
        "KTC Direct.app/Contents/_CodeSignature/CodeResources",
        "KTC Direct.app/Contents/Info.plist",
    }
    names = [item.filename for item in bundle.infolist() if not item.is_dir()]
    if (set(names) != expected or len(names) != len(expected)
            or any(not name.startswith("KTC Direct.app/") or ".." in name.split("/") for name in bundle.namelist())):
        raise SystemExit("Unexpected content in the macOS helper bundle")

files = {
    "LICENSE": root / "LICENSE",
    "KtcDeskflowSwitch.exe": args.windows / "KtcDeskflowSwitch.exe",
    "bluetooth/KtcDirect.exe": args.windows / "bluetooth/KtcDirect.exe",
    "bluetooth/KTC-Direct-macOS.zip": args.mac,
    "smooth/deskflow-core.exe": args.core / "deskflow-core.exe",
    "smooth/LICENSE": args.core / "LICENSE",
    "smooth/LICENSE_EXCEPTION": args.core / "LICENSE_EXCEPTION",
    "source/deskflow-f9db2f5d.tar.gz": args.deskflow_archive,
}
for item in (
    "README.md", "config.example.ini", "install-ktc.ps1", "install-autostart.ps1",
    "uninstall-autostart.ps1", "bluetooth/setup-radio.ps1", "bluetooth/import-radio.sh",
    "bluetooth/install-login.sh", "bluetooth/uninstall-login.sh", "bluetooth/watch_direct.py",
    "bluetooth/login.sh", "smooth/install-core.ps1", "smooth/set-engine.ps1", "smooth/stock.ps1",
):
    files[item] = source / item

# Include buildable source for the tray, radio helpers and changed Deskflow
# core. Qt, OpenSSL and plugins come from the user's own Deskflow installation.
for item in (
    "KtcDeskflowSwitch.cs", "RemoteSession.cs", "build.ps1", "config.example.ini",
    "bluetooth/KtcDirect.cs", "bluetooth/KtcDirect.m", "bluetooth/KtcDirect-Info.plist",
    "bluetooth/build-direct.ps1", "bluetooth/build-mac.sh", "smooth/DesktopCore.cs",
    "smooth/MotionTests.cpp", "smooth/RemoteMotion.h", "smooth/prepare-qt.ps1",
    "smooth/deskflow-ktc.patch", "smooth/unpack.py", "smooth/build-core.ps1",
    "tests/SwitchTests.cs", "tests/run.ps1",
):
    files["source/" + item] = source / item

with zipfile.ZipFile(target, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as package:
    for name, path in sorted(files.items()):
        data = path.read_bytes()
        if name.endswith(".exe"):
            if not data.startswith(b"MZ") or len(data) < 4096:
                raise SystemExit(f"Invalid Windows helper {name}")
            for marker in ("\\users\\", "/users/", "\\desktop\\", "-----begin private key"):
                if any(marker.encode(enc) in data.lower() for enc in ("utf-8", "utf-16le")):
                    raise SystemExit(f"Private local build data in {name}")
        if name == "smooth/deskflow-core.exe":
            package.writestr("KTC-kit/smooth/deskflow-core.sha256", hashlib.sha256(data).hexdigest() + "\n")
        package.writestr("KTC-kit/" + name, data)
print(f"Built {target.name} from {len(files)} explicitly listed files")
