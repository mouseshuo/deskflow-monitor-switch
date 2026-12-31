# 使用与排查

[返回首页](../README.md) · [KTC 增强包](../extras/ktc/README.md) · [构建与测试](build.md)

## 确认连接方式

两台电脑各接一条视频线到同一台外接显示器。将鼠标和键盘接到运行 Deskflow 服务端的电脑。在这台电脑上安装一个切屏程序。另一台电脑只需运行 Deskflow 客户端。

控制器依靠显示器的 DDC/CI 功能读取和设置输入源。显示器收到命令后，会自行恢复视频信号。黑屏持续时间与显示器握手、接口和线材有关。跨屏时不传输桌面画面。

**先测试返回路径。** 部分显示器切离某个接口后，会停止响应来自该接口的 DDC 命令。请先确认能从显示器菜单恢复本机输入源。对于这类显示器，软件能否切回取决于硬件。

## 试用虚拟显示器

首次打开时，选择「体验演示」。已有自动切换配置时，先暂停自动切换。面板中的「模拟鼠标移到」会生成一次虚拟跨屏事件。在单击确认模式中，先点「另一台电脑」，再点「确认切换」。切回本机时按相反的方向操作。

命令行也能单独启动演示。在第一个终端运行 `deskflow-switch demo`，在第二个终端依次执行以下命令。

```sh
deskflow-switch --demo demo-remote
deskflow-switch --demo status
deskflow-switch --demo confirm
deskflow-switch --demo switch local
deskflow-switch --demo stop
```

演示进程和真实控制器使用不同会话。已经运行的其他切屏程序仍会响应它们各自的触发条件。

## 在终端中操作

下文用 `deskflow-switch` 代表程序的完整路径。Windows 的示例假设在 PowerShell 中把下载的 EXE 重命名为 `deskflow-switch.exe`，并进入所在目录。

```powershell
.\deskflow-switch.exe --json list
.\deskflow-switch.exe doctor
.\deskflow-switch.exe configure --monitor "替换为上一步的完整 ID" --local 15 --remote 18 --mode manual
.\deskflow-switch.exe probe
.\deskflow-switch.exe open
```

在 macOS 上可先声明一个指向主程序的变量。Apple 芯片机型优先使用已安装的 m1ddc，也可使用应用包内的版本。要尝试 BetterDisplay，先启动它，再退出当前控制器，然后在终端选择后端。

```sh
app="/Applications/Deskflow Monitor Switch.app/Contents/MacOS/deskflow-switch"
"$app" list
DESKFLOW_SWITCH_MAC_DDC=betterdisplay "$app" open
```

在 Linux 上先执行 `ddcutil detect --brief`。如果无法访问 I²C 总线，请检查发行版提供的 ddcutil 设备规则。确认可以用普通用户读取显示器，再运行程序。

```sh
./deskflow-switch --json list
./deskflow-switch configure --monitor "ID_FROM_LIST" --local 15 --remote 18 --mode manual
./deskflow-switch probe
./deskflow-switch open
```

### 设置自动切换

在 Deskflow 服务端打开 Info 级别的文件日志，按实际布局设置电脑名。以下示例使用服务器 `desk` 和客户端 `laptop`。将示例中的 ID、绝对路径和名称换成本机的值。

```sh
deskflow-switch configure --monitor "ID_FROM_LIST" --local 15 --remote 18 \
  --mode click --log "/absolute/path/to/deskflow.log" \
  --local-name "desk" --remote-name "laptop" --cooldown 450
```

有多台客户端时建议填写 `--remote-name`，只跟随指定的客户端。留空时允许任意客户端。`--local-label` 和 `--remote-label` 仅修改面板上的显示名称。`--cooldown` 是连续写入之间的最短间隔，单位为毫秒，可设为 100 至 10000。Windows 还支持 `--hotkeys=true` 和 `--guard=true`。

### 常用命令

| 命令 | 作用 |
| --- | --- |
| `open` 或不带参数 | 启动控制器并打开面板。再次运行会打开已有会话 |
| `run` | 启动控制器和托盘，不自动打开浏览器 |
| `list` | 列出显示器和精确 ID |
| `probe` | 读取已选择的输入源，不写入 |
| `doctor` | 检查日志、原有托盘、显示器和已选输入源 |
| `switch local`、`switch remote` | 明确选择本机或另一台电脑的接口 |
| `confirm` | 确认一次待处理的跨屏操作 |
| `status` | 查看配置、状态和最近一次操作结果 |
| `pause`、`resume` | 暂停或恢复自动切换。暂停期间仍可手动切换 |
| `login on`、`login off`、`login status` | 开启、关闭或查询当前用户的登录启动 |
| `stop` | 退出当前配置的控制器 |
| `url` | 输出带有临时授权信息的本机面板地址。请勿分享 |
| `version`、`licenses` | 查看版本和许可声明 |

全局参数放在命令前。例如 `deskflow-switch --config "/absolute/path/profile.json" --json status`。无桌面环境时使用 `deskflow-switch --no-tray run`，再从另一个终端操作。一个配置只运行一个控制器。请勿用多个配置同时控制同一显示器。

## 常见问题

**键鼠到了另一台电脑，显示器没有跟随。** 检查当前模式、是否暂停、客户端名称和日志路径。程序只处理启动之后新增的记录。Deskflow 断开、日志被替换或截断时，程序会取消尚未确认的操作。移动回本机，再重新跨屏。

**切换后显示「暂时无法确认结果」。** 命令已经发出，但显示器未返回可核对的输入值。请等待视频信号稳定，再点「读取状态」。程序只重读，不连续重复写入。

**列表为空或读不到输入源。** 检查显示器菜单中的 DDC/CI，尝试直接接线，避开可能不透传 DDC 的扩展坞。Windows 先使用扩展桌面模式。Linux 要求当前用户有 I²C 设备访问权限。macOS 列表由系统显示器信息生成，能列出设备并不保证能读取 VCP 0x60。可使用另一台能读取输入源的电脑作为控制端。

**共享鼠标的滚轮方向和触控板习惯不同。** 在 Mac 的 Deskflow 客户端中单独调整纵向滚轮反转选项（`invertYScroll`）。这项设置只影响 Deskflow 收到的纵向滚动。要保持触控板的原有方向，请保留 macOS 的自然滚动设置。

**Wayland 没有全局左键。** 可在桌面快捷键中绑定 `deskflow-switch confirm`，或改成跟随模式。X11 左键确认需要 Python 3、libX11 和 libXi。桌面没有托盘支持时，重新运行程序可打开面板。

**原来的 KTC 托盘正在运行。** 如需继续用蓝牙增强包，保留原托盘即可。若要改用通用版，先从托盘退出原程序，再启动通用版。退出原托盘会同时停止由它管理的蓝牙辅助程序和自定义 Deskflow 核心。

**控制面板显示已关闭。** 原控制器退出后，临时地址失效。重新运行程序，或点托盘图标打开当前面板。不要收藏或转发带临时凭据的地址。

## 删除配置

先关闭登录启动，再从托盘退出。删除下载的程序或应用包即可移除程序。若还要清除配置，请只删除下表中属于本工具的目录。

| 系统 | 默认配置目录 |
| --- | --- |
| Windows | `%APPDATA%\Deskflow Monitor Switch` |
| macOS | `~/Library/Application Support/Deskflow Monitor Switch` |
| Linux | `$XDG_CONFIG_HOME/Deskflow Monitor Switch`，默认 `~/.config/Deskflow Monitor Switch` |

Linux 上使用过 `install.sh` 时，另有 `~/.local/bin/deskflow-switch`、`$XDG_DATA_HOME/applications/deskflow-switch.desktop` 和 `$XDG_DATA_HOME/icons/hicolor/256x256/apps/deskflow-switch.png`。数据目录默认是 `~/.local/share`。
