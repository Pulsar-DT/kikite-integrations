[English](README.md) | **简体中文**

# AutoHotkey v2 全局快捷键（`kikite-hotkeys.ahk`）

面向 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 的轻量级 Windows 全局快捷键脚本，直接使用原生 **WinHTTP**（`WinHttp.WinHttpRequest.5.1`）通过 IPC 协议 `v1` 通信：

- **零外部依赖**（无需 Python、curl 或 PowerShell）
- **瞬时响应**，且**不会闪烁控制台窗口**
- **本地回环直连**（通过 `SetProxy(1)` 绕过系统/VPN 代理，确保本地 IPC 请求绝不被路由至代理服务器）
- **自动发现** `%LOCALAPPDATA%\kikite\ipc.json`（回退路径 `%APPDATA%\kikite\ipc.json`，支持 `KIKITE_IPC_URL` 覆盖及 `http://127.0.0.1:47823` 默认回退）
- 当 Kikite 未运行时静默忽略，不弹出错误

完整 IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

## 安装

1. 安装 [AutoHotkey v2.0+](https://www.autohotkey.com/)（或通过 winget 安装：`winget install AutoHotkey.AutoHotkey`）。
2. 从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `windows-scripts/v*` 标签下载 `kikite-windows-scripts-<version>.zip` 并解压：

   ```powershell
   $ver = "v0.0.1"
   Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/windows-scripts/$ver/kikite-windows-scripts-$ver.zip" -OutFile "kikite-windows-scripts.zip"
   Expand-Archive kikite-windows-scripts.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-windows-scripts" -Force
   ```

3. 双击 `autohotkey\kikite-hotkeys.ahk` 启动并在系统托盘驻留（鼠标悬停在托盘图标上会显示 **Kikite Global Hotkeys**）。

## 随 Windows 开机自启

1. 按下 `Win+R`，输入 `shell:startup` 并按 **Enter** 打开启动文件夹（`%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup`）。
2. 右键点击 `kikite-hotkeys.ahk` -> **创建快捷方式**（或按住 `Alt` 键将其拖入启动文件夹）。
3. 将快捷方式移入启动文件夹，之后每次登录 Windows 时都会静默自动启动。

## 默认快捷键

| 快捷键 | 操作 |
| --- | --- |
| `Media Play/Pause` | 切换播放 / 暂停 |
| `Media Next` | 下一曲 |
| `Media Previous` | 上一曲 / 重新播放当前曲目 |
| `Media Stop` | 停止播放并将进度重置为 0 |
| `Ctrl+Alt+S` | 收藏 / 取消收藏当前曲目 |
| `Ctrl+Alt+M` | 显示 / 隐藏 Kikite 窗口 |
| `Ctrl+Alt+Right` | 快进 `+10s` |
| `Ctrl+Alt+Left` | 快退 `-10s` |
| `Ctrl+Alt+Up` | 提高 Kikite 音量 `+5%` |
| `Ctrl+Alt+Down` | 降低 Kikite 音量 `-5%` |
| `Ctrl+Alt+H` | 切换随机播放 |
| `Ctrl+Alt+R` | 循环切换重复模式（`off` -> `all` -> `one`） |

## 自定义快捷键绑定

用任意文本编辑器打开 `kikite-hotkeys.ahk`，修改底部的快捷键定义，然后重新加载脚本（右键点击托盘图标 -> **Reload Script**）。

### 常用修饰键符号

| 符号 | 按键 |
| --- | --- |
| `^` | `Ctrl` |
| `!` | `Alt` |
| `+` | `Shift` |
| `#` | `Win` |
| `~` | 穿透模式（不拦截按键，允许其他应用同时接收该按键） |

### 示例

```autohotkey
; 独占捕获媒体键供 Kikite 使用（移除开头的 "~"）
Media_Play_Pause::SendKikiteControl("togglePlayPause")

; 更精细的 2% 音量步进，或更大跨度的 30 秒快进
^!PgUp::AdjustKikiteVolume(0.02)
^!PgDn::AdjustKikiteVolume(-0.02)
^+!Right::SendKikiteControl("seekRelative", "30000")

; 显式设置重复模式、播放倍速或唤起窗口
^!1::SendKikiteControl("repeat", '"one"')
^!0::SendKikiteControl("speed", "1.0")
^!k::SendKikiteControl("raiseWindow")
```

> **注意：** 传给 `SendKikiteControl` 的字符串参数必须是合法的 JSON 字符串（例如 `'"one"'`），而数字和布尔值无需额外加引号（例如 `"10000"`、`"1.25"`、`"true"`）。
