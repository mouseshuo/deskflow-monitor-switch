# Deskflow Monitor Switch

[简体中文](README.md) · [Releases](https://github.com/mouseshuo/deskflow-monitor-switch/releases/latest) · [Build from source](docs/build.md)

Share an external display between two computers. [Deskflow](https://github.com/deskflow/deskflow) moves your mouse and keyboard between computers. This companion changes the input on the monitor through DDC/CI. Run it on the Deskflow server, the computer with the physical keyboard and mouse.

In the default **click after crossing** mode, move the pointer onto the other computer. The display stays on the original input until you click. You can click anywhere after the handoff, even with the laptop lid closed. The click still reaches the target window. There is no fixed hotspot. Moving back and clicking confirms the return trip.

![English control panel with a virtual display](docs/panel-en.png)

## Download v1.0.1

| Platform | File | Getting started |
| --- | --- | --- |
| Windows 10 / 11 | [x64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-windows-amd64.exe) · [ARM64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-windows-arm64.exe) | Move the EXE to a local folder and double-click it |
| macOS 14+ | [Universal for Apple Silicon and Intel](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-macos-universal.zip) | Unzip and move the complete app into Applications |
| Linux | [x64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-linux-amd64.tar.gz) · [ARM64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-linux-arm64.tar.gz) | Extract and run `./deskflow-switch`. Optionally run `sh install.sh` to add a per-user launcher |

[SHA-256 checksums](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/SHA256SUMS.txt) · [Optional KTC kit](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-ktc-kit.zip)

Windows builds are unsigned. The Mac app is ad hoc signed and has no Apple notarization. The OS may display a warning or block the download. You can also [build a local copy](docs/build.md).

## First run

1. Open the app and choose **Try demo**. Simulate a handoff and confirm it. The virtual display never writes to a physical monitor or saves configuration.
2. Connect both computers to different ports on one monitor. Enable DDC/CI in the monitor's menu and locate its physical input selector in case you need to switch back.
3. Choose the exact monitor and the two connected ports. Start in **Manual** mode. Read the input, switch once, and verify you can return. Common decimal values are 15 for DisplayPort 1, 17 for HDMI 1 and 18 for HDMI 2. Use a custom code if your display differs.
4. For automatic switching, enable file logging at Info level on the Deskflow server. Check that pointer sharing works, then verify the server log path and computer name. Choose **Click after crossing** to wait for confirmation or **Follow pointer** to switch immediately.
5. Enable **Start in the background at login** if desired. Closing the browser leaves the controller running. Reopen the panel or quit from the tray or menu bar. Pause clears pending handoffs.

## Platform details

- **Windows** uses the [Windows monitor configuration API](https://learn.microsoft.com/en-us/windows/win32/api/lowlevelmonitorconfigurationapi/nf-lowlevelmonitorconfigurationapi-getvcpfeatureandvcpfeaturereply). Optional Ctrl + Alt + F11 selects the other input and Ctrl + Alt + F12 selects the local input. The default UU Remote guard skips automatic switches while a supported viewer is in front.
- **macOS** includes [m1ddc](https://github.com/waydabber/m1ddc) for Apple Silicon. Intel Macs need a running [BetterDisplay with CLI access](https://betterdisplay.pro/guide/integration/cli-examples/). Some HDMI ports and docks identify the display but cannot read VCP 0x60. Use a compatible connection or run the controller on the other computer.
- **Linux** needs [ddcutil and I²C access](https://www.ddcutil.com/i2c_permissions/). X11 click confirmation uses Python 3, libX11 and libXi. On Wayland, choose follow mode or bind `deskflow-switch confirm` to a compositor shortcut. Optional tray support needs an AppIndicator desktop, Python 3, PyGObject and GTK 3.

## Command line

Replace `deskflow-switch` with the path to your executable. Flags such as `--json` and `--config PATH` go before the command. The main macOS binary lives in `Deskflow Monitor Switch.app/Contents/MacOS`.

```sh
deskflow-switch demo
deskflow-switch --json list
deskflow-switch doctor
deskflow-switch configure --monitor "ID-FROM-LIST" --local 15 --remote 18 --mode manual
deskflow-switch probe
deskflow-switch switch remote
deskflow-switch switch local
deskflow-switch open
```

Automatic modes only process new Deskflow events. Log rotation, disconnection and pause clear stale requests. A read must succeed before an input write. If a switch disrupts DDC, the panel reports an unverified result and avoids blind retries. Try `probe` again or use the monitor buttons.

## Scope and privacy

The main app controls video inputs. It does not transport mouse or keyboard data. A separate [optional Windows x64 + Mac kit](extras/ktc/README.md) adds a Classic Bluetooth transport and an optional Deskflow pointer scheduler. Run only one switch controller at a time.

Starting with v1.0.1, the KTC tray pauses its managed Smooth core, Bluetooth forwarding and automatic input switching during an incoming UU Remote session. It starts restoring sharing after five seconds without a remote connection. The tray leaves independently installed Deskflow services running.

The control panel binds to `127.0.0.1` only. It uses embedded assets, has no telemetry, and needs no account. Keep the control URL, logs, display IDs, certificates and pairing files private. See [local data and reporting](SECURITY.md).

This independent project uses [GPL-2.0-only](LICENSE). The Deskflow patch retains the upstream [OpenSSL exception](licenses/LicenseRef-OpenSSL-Exception.txt). See [licenses](licenses) or run `deskflow-switch licenses` for dependency notices.
