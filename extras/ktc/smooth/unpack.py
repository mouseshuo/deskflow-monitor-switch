"""Unpack the pinned Deskflow source for a Windows-only, non-installer build."""
import hashlib
from pathlib import Path, PurePosixPath
import shutil
import sys
import tarfile
import os
import urllib.request

SHA256 = "7c9284e832da79a61de1ab5895005473e6d1d6d8eae2ed5da6902724381ad89b"
out = Path(sys.argv[1]).resolve()
archive = Path(os.environ.get("DESKFLOW_SOURCE_ARCHIVE",str(out.parent / "deskflow-f9db2f5d.tar.gz")))
if not archive.exists():
    if "DESKFLOW_SOURCE_ARCHIVE" in os.environ:
        raise SystemExit("DESKFLOW_SOURCE_ARCHIVE does not exist")
    # GitHub archives the short revision under the same verified root name.
    with urllib.request.urlopen("https://codeload.github.com/deskflow/deskflow/tar.gz/f9db2f5d",timeout=60) as src:
        data=src.read(16*1024*1024)
    if hashlib.sha256(data).hexdigest()!=SHA256:
        raise SystemExit("Unexpected upstream source archive")
    with archive.open('xb') as output:
        output.write(data)
if hashlib.sha256(archive.read_bytes()).hexdigest() != SHA256:
    raise SystemExit("Unexpected Deskflow source checksum")
out.mkdir(parents=True,exist_ok=False)
with tarfile.open(archive, "r:gz") as source:
    for entry in source:
        # Installer and packaging symlinks are not needed by the Windows core.
        if not entry.isfile():
            continue
        parts = PurePosixPath(entry.name).parts
        if not parts or parts[0] != "deskflow-f9db2f5d" or ".." in parts:
            raise SystemExit("Unexpected archive path")
        path = out.joinpath(*parts[1:]).resolve()
        if out not in path.parents:
            raise SystemExit("Invalid archive destination")
        path.parent.mkdir(parents=True,exist_ok=True)
        with source.extractfile(entry) as item, path.open("xb") as dst:
            shutil.copyfileobj(item,dst)
print("Deskflow archive verified and extracted")
