[English](README.md) | **简体中文**

# OBS Studio 正在播放同步工具（`kikite-obs`）

使用 Go 编写的原生单文件、跨平台（**Linux、macOS、Windows**）、零运行时依赖 SSE 监听程序，专为 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 打造。它能够将当前曲目元数据与 `/cover` 专辑封面以原子写入方式输出到磁盘，供 OBS Studio 的文本源和图像源直接读取。

> **Windows OBS 用户提示：** 下载 `kikite-obs.exe` 后即可直接运行——**无需安装 Python、Node.js 或任何其他运行时**。

## 安装

### 方式一：预编译发布二进制文件（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `kikite-obs/v*` 标签下载对应归档包：

- **Linux：** `kikite-obs-<version>-linux-amd64.tar.gz`、`kikite-obs-<version>-linux-arm64.tar.gz`
- **macOS：** `kikite-obs-<version>-darwin-arm64.tar.gz`、`kikite-obs-<version>-darwin-amd64.tar.gz`
- **Windows：** `kikite-obs-<version>-windows-amd64.zip`、`kikite-obs-<version>-windows-arm64.zip`

```bash
# Linux / macOS — 使用 GitHub CLI 从滚动 `latest` 下载最新构建：
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-obs-*-linux-amd64.tar.gz'
tar -xzf kikite-obs-*-linux-amd64.tar.gz
install -m 755 kikite-obs-*-linux-amd64/kikite-obs ~/.local/bin/

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-obs/${VER}/kikite-obs-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-obs-${VER}-linux-amd64.tar.gz"
```

```powershell
# Windows（PowerShell）— 下载精确版本标签：
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-obs/$ver/kikite-obs-$ver-windows-amd64.zip" -OutFile "kikite-obs.zip"
Expand-Archive kikite-obs.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-obs" -Force
```

### 方式二：`go install` 或从源码构建（Go 1.23+）

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-obs@latest
```

或者在仓库源码目录中构建：

```bash
make build
# 或手动指定目标文件：
# Linux / macOS: go build -o kikite-obs ./cmd/kikite-obs
# Windows:       go build -o kikite-obs.exe ./cmd/kikite-obs
```

## 用法

### Linux / macOS

```bash
kikite-obs --out-dir ~/obs-now-playing
```

### Windows（PowerShell）

```powershell
.\kikite-obs.exe --out-dir "$env:USERPROFILE\obs-now-playing"
```

### 命令行参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--out-dir` | `./kikite-obs` | 文本文件与专辑封面的输出目录 |
| `--clear-when-paused` | `false` | 暂停播放时清空元数据文本文件（`now-playing.txt`、`title.txt`、`artist.txt`、`album.txt`）并移除封面图片（`status.txt` 保持为 `paused`） |
| `--cover-name` | `cover.jpg` | 输出目录中下载封面的文件名（仅限文件名，不可包含路径分隔符） |
| `--format` | `{artist} — {title}` | `now-playing.txt` 的输出模板，支持 `{artist}`、`{title}` 和 `{album}` 占位符 |
| `--url` | *（自动发现）* | 使用显式 HTTP 基础 URL（如 `http://127.0.0.1:47823`）覆盖 `ipc.json` 自动发现 |
| `--socket` | *（自动发现）* | 使用显式 Unix 域套接字路径覆盖自动发现（仅 Linux/macOS；与 `--url` 互斥） |
| `--version` | `false` | 打印版本号并退出 |

自定义格式模板并启用暂停清空的示例：

```bash
kikite-obs --out-dir ~/obs-now-playing --format "♫ {title} — {artist} ({album})" --clear-when-paused
```

## 生成的文件

所有文件均采用原子写入方式（先写入 `--out-dir` 下的 `.tmp` 临时文件再重命名替换；在 Windows 上若 OBS 短暂持有读锁会自动重试），且仅在内容实际发生变化时才会写入——从而避免冗余磁盘写入以及 OBS 源的不必要刷新。

| 文件 | 内容 |
| --- | --- |
| `now-playing.txt` | 格式化后的曲目字符串（由 `--format` 控制，默认为 `<Artist> — <Title>`） |
| `title.txt` | 曲目标题 |
| `artist.txt` | 艺术家名称 |
| `album.txt` | 专辑名称 |
| `status.txt` | 播放状态：`playing`、`paused` 或 `stopped` |
| `cover.jpg` *（或 `--cover-name`）* | 当前曲目封面（仅在切歌时通过 `GET /cover` 拉取；在停止、断连或开启 `--clear-when-paused` 且暂停时自动删除；OBS Studio 会根据文件头魔数自动识别 JPEG/PNG/WebP/GIF 格式，不受扩展名限制） |

## OBS Studio 配置步骤

1. 添加一个 **文本（GDI+）**（Windows）或 **文本（FreeType 2）**（Linux/macOS）源，勾选 **从文件读取**，并将其指向 `now-playing.txt`（也可以分别为 `title.txt`、`artist.txt`、`album.txt` 或 `status.txt` 添加独立文本源）。
2. 添加一个 **图像** 源并指向 `cover.jpg`。每当封面文件被原子替换时，OBS 会自动重新加载图像。
3. 将 `kikite-obs` 与 Kikite Desktop 一起启动。它会订阅 `GET /events`（SSE），在 Kikite 重启时自动重连，并在收到 `Ctrl+C`（`SIGINT`/`SIGTERM`）时优雅退出。

底层 IPC v1 协议详情请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
