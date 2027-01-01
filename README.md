# Deskflow Monitor Switch

[English](README.en.md) · [下载最新版](https://github.com/mouseshuo/deskflow-monitor-switch/releases/latest) · [命令行与排查](docs/guide.md) · [从源码构建](docs/build.md)

两台电脑共用一台外接显示器时，[Deskflow](https://github.com/deskflow/deskflow) 负责把键鼠交给另一台电脑，Deskflow Monitor Switch 负责切换显示器的输入源。只在连接键鼠的电脑上运行一个控制器即可。

默认使用**跨屏后单击**。例如 Windows 接 DisplayPort，Mac 接 HDMI 2，Mac 位于 Windows 左侧。把鼠标向左移，Deskflow 交出键鼠后，显示器仍显示 Windows。此时在任意位置单击左键，即可切到 Mac。无需继续移动到笔记本内屏，也无需点中屏幕边缘。左键仍会传给目标窗口。

![在中文面板中选择本机或另一台电脑的输入源](docs/panel-zh.png)

## 下载

| 系统 | v1.0.1 | 启动方式 |
| --- | --- | --- |
| Windows 10 / 11 | [x64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-windows-amd64.exe) · [ARM64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-windows-arm64.exe) | 将 EXE 放在当前用户可访问的本地目录，双击运行 |
| macOS 14 及以上 | [通用版，支持 Apple 芯片和 Intel](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-macos-universal.zip) | 解压后把整个应用移到「应用程序」 |
| Linux | [x64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-linux-amd64.tar.gz) · [ARM64](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-linux-arm64.tar.gz) | 解压后运行 `./deskflow-switch`，可用 `sh install.sh` 添加应用菜单项 |

[SHA-256 校验值](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/SHA256SUMS.txt) · [可选的 KTC 增强包](https://github.com/mouseshuo/deskflow-monitor-switch/releases/download/v1.0.1/deskflow-switch-1.0.1-ktc-kit.zip)

Windows 版未使用商业代码签名证书。macOS 版使用本地签名，未经过 Apple 公证。系统可能提示无法验证开发者。可按[构建说明](docs/build.md)自行编译。

## 第一次使用

1. 打开程序，在本机浏览器里选择「体验演示」。先模拟移到另一台电脑，再点「确认切换」。演示使用虚拟显示器，不会写入真实设备或保存配置。
2. 用两条视频线把两台电脑接到同一台显示器。在显示器菜单里启用 DDC/CI。先确认能通过显示器按键切回本机。
3. 在 Deskflow 服务端打开文件日志，级别选 Info。确认鼠标能移到另一台电脑。只用手动模式时可以跳过这一步。
4. 退出演示，选中外接显示器和两台电脑各自的接口。核对 Deskflow 日志路径和本机名，先用手动模式保存设置。首次保存只读取当前输入源。
5. 单击「读取状态」，核对读数。先试手动切换和返回，再启用自动切换。确认可用后，可在设置中勾选「登录后在后台启动」。

关闭浏览器标签页后，控制器继续运行。通过托盘或菜单栏可以重新打开面板、暂停自动切换和退出。暂停会取消待确认的跨屏操作。登录启动默认关闭。

## 三种切换方式

| 方式 | 触发条件 |
| --- | --- |
| 跨屏后单击 | Deskflow 转交键鼠后，等待左键、面板按钮或 `deskflow-switch confirm` 确认 |
| 跟随鼠标 | Deskflow 转交键鼠时直接切换输入源 |
| 手动切换 | 使用面板、托盘、命令行或已启用的 Windows 快捷键 |

本机和另一台电脑的输入值使用十进制。常见的 DisplayPort 1 是 15，HDMI 1 是 17，HDMI 2 是 18。不同显示器可能采用不同编号，面板支持自定义输入值。程序只对选中的显示器操作。读不到当前输入源时，程序会停止切换。

## 平台要求

- **Windows** 通过 [Windows 显示器 API](https://learn.microsoft.com/en-us/windows/win32/api/lowlevelmonitorconfigurationapi/nf-lowlevelmonitorconfigurationapi-getvcpfeatureandvcpfeaturereply) 读写输入源。可选用 Ctrl + Alt + F11 切到另一台电脑，用 Ctrl + Alt + F12 返回本机。UU 远程处于前台时，默认暂停自动切换。
- **macOS** 的 Apple 芯片版随附 [m1ddc](https://github.com/waydabber/m1ddc)。Intel Mac 需要另行安装并运行已启用[命令行接口的 BetterDisplay](https://betterdisplay.pro/guide/integration/cli-examples/)。识别出屏幕后还要检查 DDC/CI 是否可读。部分 HDMI 连接或扩展坞不支持读取输入源，可以让另一台电脑控制显示器。
- **Linux** 需要 [ddcutil 和 I²C 访问权限](https://www.ddcutil.com/i2c_permissions/)。X11 下的左键确认需要 Python 3、libX11 和 libXi。Wayland 下使用跟随模式，或在桌面快捷键中绑定 `deskflow-switch confirm`。托盘需要桌面支持 AppIndicator，并安装 Python 3、PyGObject 和 GTK 3。

## 键鼠延迟和蓝牙

通用版只负责切屏，不传输键鼠数据。若两台电脑在同一 Wi-Fi 下无法互访，可以查看 [KTC 增强包的安装说明](extras/ktc/README.md)。增强包适用于 Windows x64 服务端和 Mac 客户端，提供经典蓝牙连接、切屏提示和可选的鼠标调度模块。

从 v1.0.1 起，使用 KTC 增强包的 Smooth 模式时，其他设备通过 UU 远程连入 Windows 会自动暂停键鼠共享和自动切屏。断开 5 秒后开始恢复。详见[远程保护与升级](extras/ktc/README.md#远程保护与升级)。

已有 KTC 托盘时，请保留现有配对文件，只运行一个切屏控制器。通用版检测到原托盘后会阻止切屏。两种程序都不修改触控板滚动方向、屏幕缩放或合盖休眠设置。

## 数据与许可

控制面板只监听本机 `127.0.0.1`，网页资源随程序提供。无需注册，无遥测。请勿分享控制地址、蓝牙配对文件、证书、完整日志或显示器标识。详见[数据说明](SECURITY.md)。

本项目是独立的社区工具，采用 [GPL-2.0-only](LICENSE)。Deskflow 补丁沿用上游的 [OpenSSL 例外条款](licenses/LicenseRef-OpenSSL-Exception.txt)。其他组件的许可见 [licenses](licenses) 和 `deskflow-switch licenses`。
