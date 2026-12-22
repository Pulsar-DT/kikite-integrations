[English](README.md) | **简体中文**

# SketchyBar 集成（macOS）

面向 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 的原生 Go 零轮询 SSE 辅助守护进程（`kikite-sketchybar`），可在播放状态变化时实时更新 SketchyBar 条目，并支持从 `GET /cover` 可选导出专辑封面。

## 安装

### 方式一：预编译发布二进制文件（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `kikite-sketchybar/v*` 与 `kikite-ctl/v*` 标签下载 `kikite-sketchybar`（以及用于点击操作的 `kikite-ctl`）：

- **发布资产：**
  - `kikite-sketchybar-<version>-darwin-arm64.tar.gz`（Apple Silicon）或 `kikite-sketchybar-<version>-darwin-amd64.tar.gz`（Intel）——内含 `kikite-sketchybar` 与 `com.kikite.sketchybar.plist`
  - `kikite-ctl-<version>-darwin-arm64.tar.gz` 或 `kikite-ctl-<version>-darwin-amd64.tar.gz`

```bash
# 使用 GitHub CLI 从滚动 `latest` 下载最新构建（Intel Mac 请改用 darwin-amd64）：
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-sketchybar-*-darwin-arm64.tar.gz' -p 'kikite-ctl-*-darwin-arm64.tar.gz'
tar -xzf kikite-sketchybar-*-darwin-arm64.tar.gz
tar -xzf kikite-ctl-*-darwin-arm64.tar.gz
sudo install -m 755 kikite-sketchybar-*-darwin-arm64/kikite-sketchybar kikite-ctl-*-darwin-arm64/kikite-ctl /usr/local/bin/

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-sketchybar/${VER}/kikite-sketchybar-${VER}-darwin-arm64.tar.gz"
tar -xzf "kikite-sketchybar-${VER}-darwin-arm64.tar.gz"
sudo install -m 755 "kikite-sketchybar-${VER}-darwin-arm64/kikite-sketchybar" /usr/local/bin/
```

### 方式二：`go install` 或从源码构建（Go 1.23+）

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-sketchybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

或者在仓库源码目录中构建：

```bash
make build
make install PREFIX=/usr/local   # 或省略 PREFIX 以安装到 ~/.local/bin
```

## SketchyBar 配置

在 `~/.config/sketchybar/sketchybarrc` 中添加 `kikite` 条目，并将 `kikite-ctl` 绑定到点击事件：

```bash
sketchybar --add item kikite right \
           --set kikite \
                 drawing=off \
                 icon.font="SF Pro:Regular:14.0" \
                 label.max_chars=44 \
                 click_script="kikite-ctl play-pause" \
                 script=""
```

### 专辑封面（`--cover`）

启用 `--cover` 后，`kikite-sketchybar` 仅在曲目 ID 变化时将 `GET /cover?trackId=<id>` 原子下载至 `<cover-dir>/cover.<ext>`（默认为 `$TMPDIR/kikite-sketchybar/cover.<ext>`，根据响应头 `Content-Type` 或图像文件头魔数自动选用 `.jpg`、`.png`、`.webp` 或 `.gif`），在图片格式变化或停止播放时自动清理旧封面，并设置 `background.image=<path>` 与 `background.image.drawing=on`（封面不可用时设为 `background.image.drawing=off`）。

你可以在 `sketchybarrc` 中使用 `background.image.scale`、`background.image.corner_radius` 和 `background.image.padding_right` 自定义缩略图样式。

## 运行辅助守护进程

### 方式一：LaunchAgent（推荐）

将随附的 LaunchAgent 模板 [`com.kikite.sketchybar.plist`](./com.kikite.sketchybar.plist)（同时也打包在 `kikite-sketchybar` 发布压缩包中）复制到 `~/Library/LaunchAgents/`：

```bash
mkdir -p ~/Library/LaunchAgents
cp com.kikite.sketchybar.plist ~/Library/LaunchAgents/
```

如果你将 `kikite-sketchybar` 安装在了 `/usr/local/bin/kikite-sketchybar` 以外的路径（例如 `~/.local/bin/kikite-sketchybar`），或者希望启用 `--cover`，请编辑 `~/Library/LaunchAgents/com.kikite.sketchybar.plist` 中的 `ProgramArguments`（例如添加 `<string>--cover</string>`）。

加载并启动 LaunchAgent：

```bash
launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.kikite.sketchybar.plist
```

后续如需重启或卸载：

```bash
launchctl kickstart -k "gui/$(id -u)/com.kikite.sketchybar"
# 或卸载：
launchctl bootout "gui/$(id -u)" ~/Library/LaunchAgents/com.kikite.sketchybar.plist
```

### 方式二：从 `sketchybarrc` 启动

也可以直接在 `~/.config/sketchybar/sketchybarrc` 末尾启动守护进程：

```bash
pkill -x kikite-sketchybar 2>/dev/null || true
kikite-sketchybar --item kikite --cover &
```

## 命令行参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--item` | `kikite` | 要更新的 SketchyBar 条目名称 |
| `--max-len` | `44` | 标签最大长度，按 Unicode 字符（rune）计数（必须 `> 0`） |
| `--cover` | `false` | 下载 `/cover` 并将其设为 `background.image` |
| `--cover-dir` | `$TMPDIR/kikite-sketchybar` | 缓存 `cover.<ext>` 的目录 |
| `--sketchybar` | `sketchybar` | `sketchybar` 可执行文件路径 |
| `--url` | *（自动发现）* | 覆盖 Kikite IPC HTTP 基础 URL |
| `--socket` | *（自动发现）* | 覆盖 Kikite IPC Unix 域套接字路径（与 `--url` 互斥） |
| `--version` | `false` | 打印版本号并退出 |

完整 `kikite-ctl` 命令请参阅 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
