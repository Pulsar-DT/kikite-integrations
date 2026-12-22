[English](README.md) | **简体中文**

# Kikite Integrations

**[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)**（**[Onzoku](https://github.com/Pulsar-DT/onzoku/blob/main/README.zh-CN.md)** 的配套客户端）的官方桌面集成组件与 **Go SDK**，基于跨平台的 **Kikite Desktop IPC 协议（`v1`）** 构建。

本仓库中的所有二进制程序与集成组件均采用**零依赖原生代码**实现（Go 标准库、PowerShell、AutoHotkey v2、Plasma QML、Denial Dart/Flutter、窗口管理器配置）——无需 Python 运行时，快捷键触发延迟仅约 1–2 ms，实时 SSE 状态栏监听进程内存占用仅约 3–5 MB，并在 **Linux、macOS 和 Windows** 上自动发现 Unix 域套接字与本地回环 HTTP 端点。

完整协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

---

## 官方 Go 客户端库（`pkg/ipc`）

如果你希望构建自己的 Go 工具、桌面小部件、硬件控制器或插件，可以直接导入 `pkg/ipc`（需要 Go 1.23+，零外部依赖）：

```bash
go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func main() {
	client := ipc.NewClient() // 自动发现 ipc.json（Unix 域套接字或本地回环 HTTP）
	ctx := context.Background()

	state, err := client.State(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if state.Track != nil {
		fmt.Printf("%s — %s\n", state.Track.DisplayArtist(), state.Track.Title)
	}

	// 强类型播放控制接口
	_ = client.TogglePlayPause(ctx)
}
```

完整 SDK 使用指南请参阅 [`pkg/ipc/README.zh-CN.md`](./pkg/ipc/README.zh-CN.md)（包含 `WatchLoop`、`LivePositionMs`、`Cover`、`Lyrics`、`Search`、`PlayTrack` 及全部强类型控制方法）。

---

## 包含的二进制程序与集成组件

| 组件 | Linux | macOS | Windows | 说明 |
| --- | --- | --- | --- | --- |
| **`pkg/ipc`** | [✓](./pkg/ipc/README.zh-CN.md) | [✓](./pkg/ipc/README.zh-CN.md) | [✓](./pkg/ipc/README.zh-CN.md) | 官方零依赖 Go 客户端库，支持 Kikite IPC v1（HTTP + Unix 域套接字 + SSE） |
| **`kikite-ctl`** | [✓](./cli/README.zh-CN.md) | [✓](./cli/README.zh-CN.md) | [✓](./cli/README.zh-CN.md) | 瞬时响应的原生命令行工具（`status`、`watch`、`cover`、`lyrics`、`volume +5%`、`star` 等） |
| **`kikite-waybar`** | [✓](./linux/waybar/README.zh-CN.md) | — | — | 零轮询实时 SSE Waybar JSON 模块，内置 Pango 标记转义 |
| **`kikite-polybar`** | [✓](./linux/polybar/README.zh-CN.md) | — | — | 实时 SSE Polybar `tail = true` 模块 |
| **窗口管理器快捷键** | [hyprland/](./linux/hyprland/) · [sway/](./linux/sway/) · [niri/](./linux/niri/) | — | — | 开箱即用的快捷键配置，直接调用 `kikite-ctl` |
| **Quickshell** | [✓](./linux/quickshell/README.zh-CN.md) | — | — | 通过 `kikite-waybar` 或 `kikite-ctl watch --json` 子进程接入 QML Shell |
| **AGS** | [✓](./linux/ags/README.zh-CN.md) | — | — | 通过 `Subprocess` API 实现的 TypeScript/GJS Shell 集成 |
| **Eww** | [✓](./linux/eww/README.zh-CN.md) | — | — | 通过 `deflisten` 或 `defpoll` 接入 Yuck 小部件系统 |
| **Plasma 小部件** | [✓](./plasma/kikite/README.zh-CN.md) | — | — | KDE Plasma 6 Plasmoid：带专辑封面、进度条与主题化播放控制的正在播放卡片 |
| **`denial_kikite`** | [✓](./denial/README.zh-CN.md) | — | — | Denial 合成器插件：正在播放卡片与控制、快捷磁贴与操作、封面可视化、SSE 同步歌词浮层、启动器搜索、状态栏标识与窗口规则 |
| **`kikite-sketchybar`** | — | [✓](./macos/sketchybar/README.zh-CN.md) | — | 实时 SSE SketchyBar 辅助守护进程，支持可选 `/cover` 封面缓存及 LaunchAgent plist |
| **Raycast** | — | [✓](./macos/raycast/README.zh-CN.md) | — | 基于 `ShellScript` API 调用 `kikite-ctl` 的 TypeScript 扩展 |
| **SwiftBar** | — | [✓](./macos/swiftbar/README.zh-CN.md) | — | 基于 `kikite-ctl` 的 Shell 菜单栏插件 |
| **PowerShell** | — | — | [✓](./windows/powershell/README.zh-CN.md) | 原生 `KikiteIpc.psm1` 模块（含 `Watch-KikiteState`、`Get-KikiteLivePosition` 与 Pester 单元测试） |
| **AutoHotkey v2** | — | — | [✓](./windows/autohotkey/README.zh-CN.md) | 零依赖全局媒体、音量、进度跳转、随机/循环与收藏快捷键 |
| **`kikite-obs`** | [✓](./obs/README.zh-CN.md) | [✓](./obs/README.zh-CN.md) | [✓](./obs/README.zh-CN.md) | 面向 OBS Studio 的原子写入式正在播放文本与 `/cover` 封面导出工具 |

---

## 发布版本与安装

### 预编译发布包

- **固定滚动 [`latest`](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页：** 自动汇总每个集成组件的最新预编译归档包，并提供实时版本对照表与合并的 `SHA256SUMS.txt` 校验文件。
- **按组件独立的不可变版本发布：** 每个集成组件均在 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上使用 `<integration>/v<semver>` 标签独立进行版本管理与发布。

| 集成组件 | 发布标签 | 预编译资产（`<ver>` 如 `v0.0.1`） |
| --- | --- | --- |
| **`kikite-ctl`** | `kikite-ctl/v*` | `kikite-ctl-<ver>-{linux,darwin}-{amd64,arm64}.tar.gz`<br>`kikite-ctl-<ver>-windows-{amd64,arm64}.zip` |
| **`kikite-obs`** | `kikite-obs/v*` | `kikite-obs-<ver>-{linux,darwin}-{amd64,arm64}.tar.gz`<br>`kikite-obs-<ver>-windows-{amd64,arm64}.zip` |
| **`kikite-waybar`** | `kikite-waybar/v*` | `kikite-waybar-<ver>-linux-{amd64,arm64}.tar.gz` |
| **`kikite-polybar`** | `kikite-polybar/v*` | `kikite-polybar-<ver>-linux-{amd64,arm64}.tar.gz` |
| **`kikite-sketchybar`** | `kikite-sketchybar/v*` | `kikite-sketchybar-<ver>-darwin-{amd64,arm64}.tar.gz` |
| **KDE Plasma 6** | `plasma/v*` | `kikite-plasma-<ver>.plasmoid` |
| **Windows 脚本包** | `windows-scripts/v*` | `kikite-windows-scripts-<ver>.zip` |

#### 快速下载示例

使用 GitHub CLI（`gh`）从滚动 [`latest`](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页下载最新构建：

```bash
# 示例：下载 Linux amd64 CLI 与校验文件
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-ctl-*-linux-amd64.tar.gz' -p 'SHA256SUMS.txt'
sha256sum --ignore-missing -c SHA256SUMS.txt
```

或者使用 `curl` 指定精确的组件版本号下载：

```bash
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/${VER}/kikite-ctl-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-ctl-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-ctl-${VER}-linux-amd64/kikite-ctl" ~/.local/bin/
```

### 从源码构建（Go 1.23+）

```bash
# 为当前操作系统编译所有适用的二进制文件到 ./bin/
make build

# 安装到 ~/.local/bin（可通过 PREFIX=/usr/local 覆盖）
make install

# 或者直接安装单个 Go 二进制工具：
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

---

## 端点发现与 IPC v1 工作原理

当 Kikite Desktop（`v0.0.84+`）运行时，会提供统一的 HTTP/1.1 + JSON + Server-Sent Events（SSE）本地服务：

- **本地回环 HTTP（Linux、macOS、Windows）：** 默认监听 `http://127.0.0.1:47823`；如果 `47823` 端口已被占用，则自动回退到临时回环端口。
- **Unix 域套接字（Linux 与 macOS，可选别名）：** 通过权限为 `0600` 的每用户套接字提供完全一致的 HTTP/JSON + SSE 协议：
  - **Linux：** `$XDG_RUNTIME_DIR/kikite/ipc.sock`（回退路径 `~/.cache/kikite/ipc.sock`）
  - **macOS：** `~/Library/Application Support/kikite/ipc.sock`
- **端点发现文件（`ipc.json`）：** 启动时原子写入，正常退出时自动清理：
  - **Linux：** `$XDG_RUNTIME_DIR/kikite/ipc.json`（回退路径 `~/.cache/kikite/ipc.json`）
  - **macOS：** `~/Library/Application Support/kikite/ipc.json`
  - **Windows：** `%LOCALAPPDATA%\kikite\ipc.json`（回退路径 `%APPDATA%\kikite\ipc.json`）

**接口端点：** `GET /health`、`GET /state`、`GET /events`（SSE）、`GET /cover[?trackId=]`、`GET /lyrics[?trackId=]`、`GET /search?q=` 与 `POST /control`（涵盖播放控制、音量、进度跳转、随机、循环、倍速、`toggleStar`、`playTrack` 及窗口控制）。

所有 Go 二进制工具与 `pkg/ipc` 均会自动解析 `ipc.json`（在 Linux/macOS 上优先使用 Unix 域套接字，若遇到残留无效套接字无法连接则透明回退至本地回环 HTTP URL，且回环流量自动绕过系统/VPN 代理），支持 `KIKITE_IPC_URL` / `KIKITE_IPC_SOCKET` 环境变量覆盖，并最终回退至 `http://127.0.0.1:47823`。

---

## 运行测试

```bash
make test
# 实际执行：go vet ./... && go test -race ./...
```

---

## 生态项目与参与贡献

- **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** — 跨平台桌面与移动端音乐客户端（[IPC v1 协议规范](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)）
- **[Onzoku](https://github.com/Pulsar-DT/onzoku/blob/main/README.zh-CN.md)** — 自托管 OpenSubsonic 音乐服务器

想为你使用的窗口管理器、状态栏、启动器或操作系统（如 Rainmeter、YASB、Stream Deck、Alfred、GNOME Shell 等）添加集成？请参阅 [CONTRIBUTING.md](./CONTRIBUTING.md)。
