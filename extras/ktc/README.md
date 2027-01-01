# KTC 增强包

适用于 **Windows x64 服务端 + macOS 14 及以上客户端**。KTC H27D9S 的示例接线是 Windows 接 DisplayPort 1，Mac 接 HDMI 2。其他型号需要核对硬件 ID 和端口编号。

这个包保留了原来的 Windows 托盘、经典蓝牙连接和可选的鼠标调度功能。只需要切屏时，建议使用[跨平台通用版](https://github.com/mouseshuo/deskflow-monitor-switch)。同一台显示器只运行一个切屏控制器。

## 准备工作

- 在两台电脑上安装 [Deskflow](https://github.com/deskflow/deskflow)，在 Windows 上配置服务端，开启 TLS 和 Info 级别的文件日志。在 Mac 上配置客户端。两端的电脑名须与服务端布局一致。
- 打开显示器菜单中的 DDC/CI，确认两台电脑输出的画面都可用。先熟悉显示器上的输入源按键，保留一条手动切回的路径。
- Windows 需要 .NET Framework 4.8。蓝牙直连还需要两台电脑都支持经典蓝牙 RFCOMM，并已在系统设置里完成配对。Mac 的导入和登录脚本使用 `/usr/bin/python3`。
- 请从[正式发布页](https://github.com/mouseshuo/deskflow-monitor-switch/releases)下载 KTC 增强包并核对 SHA-256。Windows 程序未签名，Mac 辅助程序使用本地签名，未经过 Apple 公证。安装脚本仅供首次安装使用。

## 1. 在 Windows 上安装托盘

解压后，在 `KTC-kit` 目录打开 PowerShell。以下命令将托盘和配置示例放入当前用户的应用目录。发现已有安装时，脚本会停止。

```powershell
.\install-ktc.ps1
$dir = Join-Path $env:LOCALAPPDATA 'KtcDeskflowSwitch'
notepad.exe "$dir\config.ini"
```

先保留 `enabled=false`。在 Windows 设备管理器的「监视器」中查看硬件 ID。`monitor_id` 填写型号代码，例如 `SKG27B6`。有相同型号的显示器时，用 `device_name` 指定显示设备。程序拒绝有歧义的选择。`win_input` 和 `mac_input` 使用十进制。`log_path` 指向 Deskflow 服务端的本地日志文件。

```powershell
& "$dir\KtcDeskflowSwitch.exe" --probe | Out-Null
Get-Content -LiteralPath "$dir\switch.log" -Tail 3
```

确认 `Probe: ok=True` 及当前输入值后，双击安装目录内的 `KtcDeskflowSwitch.exe`，从托盘勾选「启用自动切换联动」。

- `trigger_mode=click` 会等到 Deskflow 交出键鼠，再等一次左键。提示出现时，鼠标已经到达另一台电脑，无需移动到笔记本内屏。目标窗口仍然会收到这次点击。
- `trigger_mode=hover` 会在跨屏时直接切换。`handoff_hint=true` 控制 Windows 端的提示。`guard_uu=true` 会在检测到 UU 远程前台窗口时保护左侧边缘。
- Ctrl + Alt + F11 切到 Mac，Ctrl + Alt + F12 切回 Windows。关闭自动切换后，手动命令和快捷键仍然可用。

托盘的登录启动可以用 `.\install-autostart.ps1` 开启，用 `.\uninstall-autostart.ps1` 关闭。首次安装时也可以运行 `.\install-ktc.ps1 -Login`。安装路径是 `%LOCALAPPDATA%\KtcDeskflowSwitch`。

## 远程保护与升级

从 v1.0.1 起，其他设备通过 UU 远程连入 Windows 时，KTC 托盘自动暂停切屏、托管的 Smooth 内核和蓝牙转发。游戏在前台时保护仍然有效。手动切换输入源的快捷键可继续使用。托盘不会停止原版 Deskflow 服务，使用原版服务时，键鼠仍可能通过网络共享。

托盘在启动和运行期间检查当前 Windows 远程桌面标记，以及本次登录中的 UU 被控进程和会话信号，包括 UU 虚拟屏、显示缓存文件的修改时间和可用时的 NVIDIA 编码会话。仅有 UU 常驻进程不会触发保护。连续 5 秒未检测到远程会话后，托盘开始恢复共享。重新连入会取消恢复计时。可在托盘的运行日志里查找 `Remote guard` 核对状态。原有的 `guard_uu` 选项单独控制本机作为主控端时的左侧边缘保护。

**从公开版 v1.0.0 升级**时，在本机退出 Windows 的 KTC 托盘，将新增强包里的 `KtcDeskflowSwitch.exe` 复制到 `%LOCALAPPDATA%\KtcDeskflowSwitch` 覆盖同名文件，再启动该文件。保留配置、配对文件和原有的公开版 Smooth 内核。无需在 Mac 上重新配对。

## 2. 按需启用经典蓝牙

两台电脑在同一 Wi-Fi 下无法互访时，可以让蓝牙承载 Deskflow 的 TLS 连接。鼠标调度模块可单独使用。

**Windows 端**在 `KTC-kit` 目录运行以下命令。脚本为本机生成新的配对密钥，并启动蓝牙辅助程序。重复执行时会保护已有配对。

```powershell
.\bluetooth\setup-radio.ps1
```

通过受保护的通道把 `%LOCALAPPDATA%\KtcDeskflowSwitch\Bluetooth` 里的 `pair.conf` 和 `direct.conf` 传给自己的 Mac。前者包含共享密钥，后者包含蓝牙地址和通道号。不要将文件放进公开仓库、问题报告或公共网盘。`-PrepareOnly` 只准备密钥，需稍后运行 `KtcDirect.exe` 才会产生通道文件。

**Mac 端**解压 `bluetooth/KTC-Direct-macOS.zip`，将 `KTC Direct.app` 放到 `~/Applications`。在 `bluetooth` 目录中运行以下命令，把示例路径改为实际的私密传输目录。

```sh
bash import-radio.sh "/path/to/private-transfer"
open "$HOME/Applications/KTC Direct.app"
```

首次运行按系统提示授予蓝牙权限。程序从 `~/Library/Application Support/KtcDeskflowLink` 读取设置。导入脚本会验证文件格式，并拒绝覆盖已有设置。确认导入成功后，清理传输目录中的副本。

在 Mac 的 Deskflow 客户端中，将服务器地址设为 `127.0.0.1:24801`。Windows 的 Deskflow 服务器必须接受本机 `127.0.0.1:24800` 的连接。保持 TLS 开启，首次连接时核对两台电脑显示的证书指纹。托盘应显示蓝牙直连。Mac 上可用 `bash install-login.sh` 启用登录启动，用 `bash uninstall-login.sh` 取消。登录脚本要求 Deskflow 位于 `/Applications/Deskflow.app`。从应用菜单手动退出后，本次登录不会强制重启。

新版本默认只做一次初始往返检测。要临时测量，在 Mac 的设置目录创建名为 `benchmark.enabled` 的空文件并重启辅助程序。测完后删除该文件。

## 3. 按需启用鼠标调度

此步骤要求 Windows 已安装 **Deskflow 1.27.0 x64 和 Qt 6.11.3 运行库**。增强包包含单独编译的 `deskflow-core.exe`。安装脚本从已有的 Deskflow 目录复制所需运行库，在用户目录内校验版本，不替换系统安装。

先关闭 Windows 的 Deskflow 图形界面，确保没有其他用户的服务端会话。切换核心会短暂中断键鼠共享，请在 Windows 本机操作。

```powershell
.\smooth\install-core.ps1
.\smooth\set-engine.ps1 -Mode Smooth -Rate 125
```

支持 60 至 240 Hz。建议从 125 Hz 开始。调度器保留最新的绝对坐标，在按键、滚轮和按钮事件前发出尚未送达的位置。它会在断线时清空待发送的位置。实际延迟取决于鼠标、蓝牙链路和显示器。回到原版 Deskflow 可运行以下命令。

```powershell
.\smooth\set-engine.ps1 -Mode Stock
```

如已在 Mac 客户端设置备用网络地址，可将 Mac 的单个备用 IP 写入 Windows 安装目录的 `Smooth\fallback-peer.txt`。仅在蓝牙已验证、键鼠位于 Windows、空闲至少 8 秒并且唯一活动会话与该 IP 相符时，程序才尝试让客户端重新连接。未配置该文件时不会主动中断网络会话。

## 退出与移除

1. 已启用鼠标调度时，先切回 `Stock`。在两台电脑上关闭本包的登录启动。
2. 从 Windows 托盘和 Mac 菜单栏退出辅助程序。将 Mac 的 Deskflow 服务器地址恢复为原来的网络地址。
3. 确认不再需要配对时，删除本包的用户安装目录和 Mac 辅助应用。请保留独立安装的 Deskflow 及其证书。

## 对应源码

发布包的 `source` 目录含完整的 [Deskflow 上游源码归档](https://github.com/deskflow/deskflow/commit/f9db2f5d1c0c052c39f6ecb257d1f1b244fcae84)、补丁、调度器、托盘、蓝牙辅助程序和构建脚本。补丁在 2026 年 12 月 31 日（UTC）修改了鼠标事件调度、Windows 光标归位和构建标识。修改版为 `1.27.0.43 (f9db2f5d-ktc4)`，由本项目维护。许可见 `LICENSE`、`smooth/LICENSE_EXCEPTION` 和上游归档内的 `LICENSES`。

从源码重建时，将 `DESKFLOW_SOURCE_ARCHIVE` 指向 `source/deskflow-f9db2f5d.tar.gz`。详见[构建说明](https://github.com/mouseshuo/deskflow-monitor-switch/blob/v1.0.1/docs/build.md)。
