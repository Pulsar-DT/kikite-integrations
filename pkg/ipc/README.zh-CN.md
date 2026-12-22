[English](README.md) | **简体中文**

# `pkg/ipc` — Kikite Desktop IPC（`v1`）官方 Go 客户端

零外部依赖（仅使用 Go 标准库）的 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop IPC 协议 `v1` 客户端，支持 **Linux、macOS 和 Windows**。

完整线协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

## 安装

```bash
go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc
```

需要 **Go 1.23+**。

## 端点发现

`ipc.NewClient()` 按以下优先级自动发现正在运行的 Kikite 实例：

1. **显式选项：** `ipc.WithURL(...)` 或 `ipc.WithSocket(...)`（同时支持 `ipc.WithHTTPClient(...)` 以自定义传输层或超时配置）
2. **环境变量：** `KIKITE_IPC_URL` 或 `KIKITE_IPC_SOCKET`
3. **发现文件（`ipc.json`）：**
   - **Linux：** `$XDG_RUNTIME_DIR/kikite/ipc.json`（回退路径 `~/.cache/kikite/ipc.json`）
   - **macOS：** `~/Library/Application Support/kikite/ipc.json`
   - **Windows：** `%LOCALAPPDATA%\kikite\ipc.json`（回退路径 `%APPDATA%\kikite\ipc.json`）
   - 在 Linux 和 macOS 上，若未显式指定 HTTP URL 且磁盘上存在 `socketPath`，则优先使用 Unix 域套接字；若残留套接字无法连接，则透明回退至本地回环 `url`。
   - 内置 TCP Transport 显式设置 `Proxy: nil`，确保系统代理或 VPN 代理绝不会拦截本地回环 IPC 请求。
4. **默认本地回环回退地址：** `http://127.0.0.1:47823`

## 使用指南

### 查询状态与控制播放

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func main() {
	ctx := context.Background()
	client := ipc.NewClient()

	state, err := client.State(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if state.Track != nil {
		pos := state.LivePositionMs(time.Now())
		fmt.Printf("%s — %s [%s / %s]\n",
			ipc.TruncateRunes(state.Track.Title, 40),
			state.Track.DisplayArtist(),
			ipc.FormatDuration(pos),
			ipc.FormatDuration(state.DurationMs),
		)
	}

	// 强类型播放与窗口控制
	_ = client.TogglePlayPause(ctx)
	_ = client.SetVolume(ctx, 0.75)
	_ = client.SetRepeat(ctx, ipc.RepeatAll)
	_ = client.SetShuffle(ctx, true)
	_ = client.SeekRelative(ctx, 10_000)
}
```

### 实时 SSE 状态推送（零轮询）

`WatchLoop` 通过 `GET /events` 持续接收实时状态更新；断连时会向回调函数通知一次 `nil`，并在 Kikite 重启时采用指数退避（`1s`–`5s`）自动重新解析 `ipc.json` 并重连：

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

client := ipc.NewClient()
_ = client.WatchLoop(ctx, func(state *ipc.State) {
	if state == nil {
		fmt.Println("disconnected")
		return
	}
	if state.Track == nil {
		fmt.Println("idle")
		return
	}
	fmt.Printf("playing=%v %s — %s\n", state.Playing, state.Track.Title, state.Track.DisplayArtist())
})
```

如果你只需要单次不自动重连的 SSE 会话，可调用 `client.Watch(ctx, func(state ipc.State) { ... })`。

### 专辑封面、同步歌词与曲库搜索

```go
// 封面字节数据与 HTTP Content-Type（trackID 为空表示当前播放曲目）
data, contentType, err := client.Cover(ctx, "")

// 结构化 OpenSubsonic 歌词（或使用 LyricsRaw 获取原始 JSON）
lyrics, err := client.Lyrics(ctx, "")
rawLyrics, err := client.LyricsRaw(ctx, "")

// 在当前活跃的 OpenSubsonic 服务器上搜索最多 20 首匹配曲目
results, err := client.Search(ctx, "night drive")
if err == nil && len(results) > 0 {
	// 按 ID 播放曲目（来自当前队列）
	_ = client.PlayTrack(ctx, results[0].ID)
}
```

### API 速览

- **端点发现与健康检查：** `DiscoveryFilePath()`、`ReadDiscovery()`、`ResolveEndpoint(url, socket)`、`client.Endpoint()`、`client.Health(ctx)`
- **状态查询与流式订阅：** `client.State(ctx)`、`client.Watch(ctx, fn)`、`client.WatchLoop(ctx, fn)`、`state.LivePositionMs(now)`、`track.DisplayArtist()`
- **媒体资源与搜索：** `client.Cover(ctx, trackID)`、`client.Lyrics(ctx, trackID)`、`client.LyricsRaw(ctx, trackID)`、`client.Search(ctx, query)`
- **控制指令（`POST /control`）：** `Control`、`Play`、`Pause`、`TogglePlayPause`、`Stop`、`Next`、`Previous`、`Seek`、`SeekRelative`、`SetVolume`、`ToggleShuffle`、`SetShuffle`、`CycleRepeat`、`SetRepeat`、`SetSpeed`、`ToggleStar`、`PlayTrack`、`RaiseWindow`、`ToggleWindow`
- **格式化辅助函数：** `FormatDuration(ms)`、`TruncateRunes(s, max)`
