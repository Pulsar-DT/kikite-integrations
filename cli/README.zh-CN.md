[English](README.md) | **简体中文**

# `kikite-ctl` 命令行工具

零外部依赖的原生 Go 命令行工具，用于在 **Linux、macOS 和 Windows** 上通过 IPC 协议 `v1` 查询与控制 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop。

源码位于 [`cmd/kikite-ctl/`](../cmd/kikite-ctl/)。完整协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。

## 安装

### 方式一：预编译发布二进制文件（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `kikite-ctl/v*` 标签下载对应归档包：

- **Linux：** `kikite-ctl-<version>-linux-amd64.tar.gz`、`kikite-ctl-<version>-linux-arm64.tar.gz`
- **macOS：** `kikite-ctl-<version>-darwin-arm64.tar.gz`、`kikite-ctl-<version>-darwin-amd64.tar.gz`
- **Windows：** `kikite-ctl-<version>-windows-amd64.zip`、`kikite-ctl-<version>-windows-arm64.zip`

```bash
# Linux / macOS — 使用 GitHub CLI 从滚动 `latest` 下载最新构建：
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/${VER}/kikite-ctl-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-ctl-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-ctl-${VER}-linux-amd64/kikite-ctl" ~/.local/bin/
```

```powershell
# Windows（PowerShell）— 下载精确版本标签：
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/$ver/kikite-ctl-$ver-windows-amd64.zip" -OutFile "kikite-ctl.zip"
Expand-Archive kikite-ctl.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-ctl" -Force
```

将解压目录加入你的 `PATH` 环境变量（例如 Linux/macOS 上的 `~/.local/bin`）。

### 方式二：`go install`

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

### 方式三：使用 `make` 从源码构建

在仓库根目录执行（需要 Go 1.23+）：

```bash
make build
# 或直接安装到 ~/.local/bin（可通过 PREFIX=/usr/local 覆盖）：
make install
```

## 端点发现

`kikite-ctl` 按以下优先级自动发现正在运行的 Kikite Desktop 实例：

1. `--url <url>` 或 `--socket <path>` 命令行参数（两者互斥）
2. `KIKITE_IPC_URL` 或 `KIKITE_IPC_SOCKET` 环境变量
3. Kikite 的 `ipc.json` 发现文件（在 Linux/macOS 上存在时优先使用 Unix 域套接字；若残留套接字无法连接，则透明回退至本地回环 HTTP `url`）
4. 默认本地回环 URL：`http://127.0.0.1:47823`

可随时查看当前解析到的端点信息：

```bash
kikite-ctl endpoint
kikite-ctl endpoint --json
```

## 用法

```bash
kikite-ctl [global flags] <command> [args]
```

全局参数（可放在子命令之前或之后；使用 `--` 结束参数解析）：

- `--url <url>` — 覆盖 IPC HTTP 基础 URL
- `--socket <path>` — 覆盖 IPC Unix 域套接字路径（Linux/macOS）
- `--json` — 在支持的命令中输出原始 JSON（控制类命令返回 `{"ok":true}`）
- `--version` — 打印版本号并退出
- `-h`、`--help` — 显示帮助信息（也可使用 `kikite-ctl help`）

## 示例

```bash
# 查看服务健康状态、播放状态与解析到的端点
kikite-ctl health
kikite-ctl health --json
kikite-ctl status
kikite-ctl status --json
kikite-ctl endpoint

# 通过 SSE 实时订阅状态变更（按 Ctrl+C 退出）
kikite-ctl watch
kikite-ctl watch --json

# 播放与窗口控制
kikite-ctl play
kikite-ctl pause
kikite-ctl play-pause
kikite-ctl stop
kikite-ctl next
kikite-ctl prev          # 别名：previous
kikite-ctl seek 30000
kikite-ctl seek-by +10000
kikite-ctl seek-by -5000
kikite-ctl volume 75%
kikite-ctl volume +5%
kikite-ctl volume -10%
kikite-ctl volume 0.5
kikite-ctl shuffle       # 切换随机播放，或显式指定：shuffle on | shuffle off
kikite-ctl repeat        # 循环切换重复模式，或显式指定：repeat off | all | one
kikite-ctl speed 1.25
kikite-ctl star
kikite-ctl raise
kikite-ctl toggle-window

# 专辑封面（通过 -o/--output 原子写入文件，或输出原始字节到标准输出）与歌词
kikite-ctl cover -o /tmp/cover.jpg
kikite-ctl cover --track-id <id> --output /tmp/cover.jpg
kikite-ctl lyrics
kikite-ctl lyrics --plain
kikite-ctl lyrics --track-id <id>
```

## 退出码

- `0` — 执行成功（或 `watch` 在收到 `SIGINT`/`SIGTERM`/EOF 后正常退出）
- `1` — IPC 或运行时错误
- `2` — 命令行用法或参数无效
