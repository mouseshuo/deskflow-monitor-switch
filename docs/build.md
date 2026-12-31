# Build and verify

[中文使用说明](guide.md) · [English overview](../README.en.md) · [KTC kit](../extras/ktc/README.md)

## Controller

The controller uses the Go standard library. Go 1.24 or later is required. Release verification uses Go 1.27.5. Packaging also uses Python 3.10 or later. No Node.js toolchain or external web host is needed. Run these commands from the repository root.

```sh
go test ./...
go vet ./...
go build -trimpath -o deskflow-switch ./cmd/deskflow-switch
./deskflow-switch demo
```

On Windows, use `-o deskflow-switch.exe`. A plain Go build creates the controller and embeds the web assets. The packaged Windows binary also contains a manifest, icon and version metadata. The macOS bundle adds the menu, display enumeration and click helpers.

### Windows and Linux

```sh
python3 scripts/build.py
python3 scripts/build.py --target linux --arch arm64
```

The default builds Windows and Linux for amd64 and arm64 into `dist`. For Windows resources the script looks for `go-winres` on PATH and otherwise runs `github.com/tc-hib/go-winres@v0.3.3` through Go. To use an offline copy, pass `--winres /absolute/path/to/go-winres`. On Windows replace `python3` with `python` if necessary.

### macOS

On a Mac with the Xcode Command Line Tools, run the following command.

```sh
bash scripts/build-macos.sh
```

The script compiles the Go controller and Swift helpers for x86_64 and arm64, creates universal executables, generates the application icon and verifies the ad hoc signature. Apple Silicon also gets a native build of [m1ddc v1.3.4](https://github.com/waydabber/m1ddc/tree/13d3c78010cf0d6e04cbfd5875cf55c2eaa2d5c7). The build checks the source archive SHA-256 and the bundled MIT license. To avoid a download, set `M1DDC_ARCHIVE` to the archive from the exact commit URL in the script. Intel uses the external BetterDisplay CLI.

### Tests without hardware

```sh
go test -race ./...
python3 scripts/smoke.py ./deskflow-switch
```

Run the race detector on a supported host with cgo and a C compiler. Pass the extracted executable path to `smoke.py`. Add `--tray` on an interactive desktop. Linux also supports `python3 scripts/linux-smoke.py ./deskflow-switch`. This replaces the subprocess search path with a temporary fake ddcutil. The X11 smoke test runs only in a dedicated CI Xvfb session.

On Windows, optional integration tests use a physical monitor for read-only queries and exercise registration of the left button observer. They do not inject input. Explicitly set `DESKFLOW_SWITCH_TEST_DDC=1` or `DESKFLOW_SWITCH_TEST_MOUSE=1` for `go test -count=1 ./internal/display`.

## Optional KTC kit

The controller builds independently of the KTC kit. Kit builds use Windows x64 with .NET Framework 4.8, a Windows SDK with WinRT metadata, Visual Studio C++ tools, CMake, Ninja, Python, Git, Deskflow 1.27.0, Qt 6.11.3 MSVC x64 and OpenSSL 3 development files. The Mac radio helper requires the Xcode Command Line Tools.

In PowerShell, run these commands from `extras\ktc` or the kit's `source` directory. Choose an unused build directory and provide local dependency paths.

```powershell
.\tests\run.ps1
.\build.ps1
.\bluetooth\build-direct.ps1 -Output "$PWD\bluetooth\KtcDirect.exe"
$env:DESKFLOW_SOURCE_ARCHIVE = "$PWD\deskflow-f9db2f5d.tar.gz"
.\smooth\build-core.ps1 -Qt 'C:\Qt\6.11.3\msvc2022_64' -OpenSSL 'C:\OpenSSL' -BuildDirectory "$PWD\build\core"
```

For a Git checkout, omit the `DESKFLOW_SOURCE_ARCHIVE` assignment to fetch the pinned upstream source. Omit `-Qt` to download the pinned Qt development packages to the user's build cache. The core builder verifies the upstream archive, applies [the patch](../extras/ktc/smooth/deskflow-ktc.patch), adds `RemoteMotion.h`, runs the scheduler tests and stages the result under `out\bin`. It does not replace a running installation. Keep the complete `out\bin` directory for a local build. Only the modified core, licenses and corresponding source travel in the public kit.

On a Mac, run `bash bluetooth/build-mac.sh` from the same source folder. Use the printed application path in the next command.

```sh
ditto -c -k --norsrc --keepParent "/path/to/KTC Direct.app" KTC-Direct-macOS.zip
```

Copy that ZIP to the packaging host. From the Git checkout root, generate the kit and checksums after gathering all platform artifacts into `dist`.

```sh
python3 scripts/package-ktc.py \
  --windows extras/ktc \
  --mac /path/to/KTC-Direct-macOS.zip \
  --core extras/ktc/build/core/out/bin \
  --deskflow-archive /path/to/deskflow-f9db2f5d.tar.gz
python3 scripts/checksums.py
```

The kit builder uses a fixed list of files. Do not zip a working installation. It may contain logs, personal screen names, certificates and Bluetooth pairing material.

## Verify a download

Compare the hexadecimal digest with the matching filename in [SHA256SUMS.txt](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.0/SHA256SUMS.txt). For example, in PowerShell use `Get-FileHash -Algorithm SHA256 .\deskflow-switch-1.0.0-windows-amd64.exe`. On macOS use `shasum -a 256` and on Linux use `sha256sum`. Checksums help detect a damaged transfer. They do not identify the publisher.
