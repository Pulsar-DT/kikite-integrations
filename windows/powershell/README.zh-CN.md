[English](README.md) | **简体中文**

# PowerShell 模块（`KikiteIpc.psm1`）

原生 **Windows PowerShell 5.1+** 与 **PowerShell 7+** 客户端模块，用于通过 IPC 协议 `v1` 控制 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 并实时订阅播放状态——零 Python、零外部依赖。

自动发现 `%LOCALAPPDATA%\kikite\ipc.json`（回退路径 `%APPDATA%\kikite\ipc.json`），支持 `KIKITE_IPC_URL` 环境变量，SSE 流式连接自动绕过系统/VPN 代理（`UseProxy = $false`），并最终回退至 `http://127.0.0.1:47823`。

完整 IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

## 下载

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `windows-scripts/v*` 标签下载 `kikite-windows-scripts-<version>.zip`（同时包含 `powershell/` 与 `autohotkey/`）：

```powershell
# 下载精确版本标签：
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/windows-scripts/$ver/kikite-windows-scripts-$ver.zip" -OutFile "kikite-windows-scripts.zip"
Expand-Archive kikite-windows-scripts.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-windows-scripts" -Force
```

## 快速上手

```powershell
Import-Module .\KikiteIpc.psm1

# 查看播放状态
$state = Get-KikiteState
"$($state.track.artist) - $($state.track.title) (playing: $($state.playing))"

# 播放与窗口控制
Send-KikiteControl -Action togglePlayPause
Send-KikiteControl -Action next
Send-KikiteControl -Action volume -Value 0.65
Send-KikiteControl -Action repeat -Value 'one'
Send-KikiteControl -Action shuffle
Send-KikiteControl -Action toggleStar
Send-KikiteControl -Action playTrack -Value '<trackId>'
Send-KikiteControl -Action toggleWindow

# 导出当前专辑封面与同步歌词
Save-KikiteCover -OutFile "$env:TEMP\kikite-cover.jpg"
Get-KikiteLyrics | ConvertTo-Json -Depth 5
```

## 无轮询实时进度（`Get-KikiteLivePosition`）

`Get-KikiteLivePosition` 根据 `positionMs`、`positionUpdatedAtMs`、`speed` 与 `durationMs` 在客户端插值计算当前播放进度（单位：毫秒）：

```powershell
$state = Get-KikiteState
$posMs = Get-KikiteLivePosition -State $state
$pos = [TimeSpan]::FromMilliseconds($posMs).ToString('mm\:ss')
$dur = [TimeSpan]::FromMilliseconds($state.durationMs).ToString('mm\:ss')
"$($state.track.title) [$pos / $dur]"
```

也支持直接通过管道传入状态快照：

```powershell
Get-KikiteState | Get-KikiteLivePosition
```

## 实时流式监听（`Watch-KikiteState`）

`Watch-KikiteState` 使用 `System.Net.Http.HttpClient`（显式设置 `UseProxy = $false`，确保 VPN 或企业代理不会拦截本地回环流量）向 `GET /events` 建立零轮询 Server-Sent Events（SSE）流，并在播放状态变化时将解析后的状态对象持续输出到管道：

```powershell
# 实时打印曲目变更（按 Ctrl+C 停止）
Watch-KikiteState | ForEach-Object {
    if ($_.track) {
        $icon = if ($_.playing) { '>' } else { '||' }
        $pos  = [TimeSpan]::FromMilliseconds((Get-KikiteLivePosition -State $_)).ToString('mm\:ss')
        Write-Host "$icon $($_.track.artist) - $($_.track.title) ($pos)"
    } else {
        Write-Host 'Idle'
    }
}

# 在 Kikite 重启后自动重连保持订阅
Watch-KikiteState -Reconnect -ReconnectDelayMs 2000 | ForEach-Object {
    # 每次状态变化时更新本地文件、小部件或状态栏
    if ($_.track) {
        "$($_.track.artist) - $($_.track.title)" | Set-Content "$env:TEMP\kikite-now-playing.txt" -Encoding UTF8
    }
}
```

## Stream Deck / 快捷方式单行命令

在 Elgato Stream Deck 的 **System -> Open**（或 Windows 快捷方式）中可直接配置：

```powershell
# PowerShell 7 (pwsh)
pwsh -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action toggleStar"

# 系统内置 Windows PowerShell 5.1
powershell.exe -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action togglePlayPause"

# 快进 15 秒
pwsh -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action seekRelative -Value 15000"
```

> **提示——超低延迟（<2 ms）快捷键与 Stream Deck 按键：** 每次按键启动新的 PowerShell 进程需要约 150–300 ms。如果你追求零延迟的全局快捷键或 Stream Deck 按键响应，建议优先使用原生 **`kikite-ctl.exe`** 二进制工具（[`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)）或 [AutoHotkey v2 脚本](../autohotkey/README.zh-CN.md)，两者均无 Shell 启动开销，可在 2 ms 内完成调用。

## 导出的函数

| 函数 | 对应端点 / 用途 |
| --- | --- |
| `Get-KikiteIpcUrl` | 解析 IPC 基础 URL（`-Url` -> `KIKITE_IPC_URL` -> `%LOCALAPPDATA%\kikite\ipc.json` -> `%APPDATA%\kikite\ipc.json` -> 默认值） |
| `Get-KikiteHealth` | `GET /health` 存活与协议版本检查 |
| `Get-KikiteState` | `GET /state` 获取当前播放状态快照 |
| `Get-KikiteLivePosition` | 客户端插值计算播放位置（毫秒，支持管道输入） |
| `Watch-KikiteState` | `GET /events` 零轮询 SSE 事件流（支持 `-Reconnect`、`-ReconnectDelayMs`、`-MaxEvents`） |
| `Send-KikiteControl` | `POST /control` 播放、音量、进度跳转、随机、循环、倍速、`toggleStar`、`playTrack` 与窗口控制 |
| `Save-KikiteCover` | `GET /cover` 将当前或指定曲目的专辑封面保存到磁盘 |
| `Get-KikiteLyrics` | `GET /lyrics` 返回 OpenSubsonic `StructuredLyrics` 对象 |

## 运行测试

单元测试基于 [Pester v5](https://pester.dev/)：

```powershell
Install-Module Pester -Scope CurrentUser -MinimumVersion 5.0.0 -Force
Invoke-Pester .\KikiteIpc.Tests.ps1 -Output Detailed
```
