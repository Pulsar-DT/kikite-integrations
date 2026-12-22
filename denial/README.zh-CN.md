[English](README.md) | **简体中文**

# `denial_kikite`

面向 Denial 桌面合成器的插件，将 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 的播放控制、同步歌词、专辑封面、快捷操作与曲库搜索直接集成到 Denial Shell 中。

正在播放的元数据与状态指示通过 Denial 的媒体服务监听 Kikite 的 MPRIS 服务（`org.mpris.MediaPlayer2.kikite`），而播放控制、同步歌词、专辑封面与曲库搜索则通过 **Kikite Desktop IPC 协议（`v1`）** 实现（包括 `GET /events`、`GET /cover`、`GET /lyrics`、`GET /search` 以及包含 `playTrack` 在内的 `POST /control`）。

完整 IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

## 提供的组件

- **正在播放界面与控制**（MPRIS 状态 + IPC `POST /control` 的 `previous`、`togglePlayPause`、`next`）：
  - `ShellSurface`（`denial_kikite.desktop_widget`）— 带进度条与播放控制的桌面正在播放卡片。
  - `ShellDashboardCard`（`denial_kikite.dashboard_card`）— 仪表盘中的紧凑型正在播放卡片。
  - `ShellLockWidget`（`denial_kikite.lock_widget`）— 锁屏界面上带播放控制的正在播放卡片。
- **IPC SSE 实时界面：**
  - `ShellSurface`（`denial_kikite.lyrics_overlay`，`aboveWindows` 图层）— 同步歌词浮层，订阅 `GET /events`（SSE）并拉取 `GET /lyrics?trackId=<id>`，结合 `positionUpdatedAtMs` 与 `speed` 在客户端进行播放进度插值。
  - `ShellSurface`（`denial_kikite.cover_visualizer`，`desktop` 图层）— 专辑封面展示面，订阅 `GET /events` 并通过 `GET /cover?trackId=<id>` 加载封面图片。
- **快捷控制与 Shell 操作**（`POST /control`）：
  - `ShellQuickTile`（`denial_kikite.quick_tile`）— 显示 Kikite 当前曲目，点击即可切换播放/暂停。
  - `ShellAction`（共 3 项）— `Kikite: Play/Pause`、`Kikite: Next Track` 与 `Kikite: Previous Track`。
- **启动器搜索：**
  - `ShellLauncherSource`（`denial_kikite.launcher_source`）— 通过 `GET /search?q=<query>` 搜索 Kikite 当前连接的 OpenSubsonic 曲库，并通过 `POST /control`（`{"action":"playTrack","trackId":"<id>"}`）播放所选曲目。
- **状态栏与窗口规则：**
  - `ShellStatusMark`（`denial_kikite.status_mark`）— 状态栏中的播放/暂停指示图标。
  - `ShellWindowRules` — 将 Kikite（`com.pulsar.kikite`）默认设为 `1100×720` 的浮动窗口打开。

当 Kikite 不是当前活跃播放器或其 IPC 服务不可达时，所有界面与状态指示器均会自动隐藏。

## 端点发现

插件按以下优先级解析 Kikite 的 IPC 基础 URL：

1. `KIKITE_IPC_URL` 环境变量
2. `$XDG_RUNTIME_DIR/kikite/ipc.json`（回退路径 `~/.cache/kikite/ipc.json`）
3. 默认本地回环 URL：`http://127.0.0.1:47823`

## 构建与安装

`denial_kikite` 通过 `denial-plugin-manager` 从源码构建（在本仓库的 `denial/` 目录中执行）：

```sh
denial-plugins prepare
denial-plugins add "$PWD"
denial-plugins apply
```
