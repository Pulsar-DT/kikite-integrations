[English](README.md) | **简体中文**

# Polybar 模块（`kikite-polybar`）

面向 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 的原生 Go SSE Polybar `tail = true` 守护进程（`kikite-polybar`）——零轮询、零 Python 依赖，自动发现 `ipc.json` / Unix 域套接字，并支持跨重启自动重连。

实时输出单行格式化播放状态（`▶`/`⏸`、`Artist — Title`，收藏曲目附带 ` ★`），在停止或断连时输出空行，并对连续相同的输出行自动去重。

## 安装

### 方式一：预编译发布二进制文件（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `kikite-polybar/v*` 与 `kikite-ctl/v*` 标签下载 `kikite-polybar`（以及用于点击/滚轮操作的 `kikite-ctl`）：

- **发布资产：** `kikite-polybar-<version>-linux-{amd64,arm64}.tar.gz` 与 `kikite-ctl-<version>-linux-{amd64,arm64}.tar.gz`

```bash
# 使用 GitHub CLI 从滚动 `latest` 下载最新构建（如需 ARM64 请将 amd64 替换为 arm64）：
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-polybar-*-linux-amd64.tar.gz' -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-polybar-*-linux-amd64.tar.gz
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-polybar-*-linux-amd64/kikite-polybar kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-polybar/${VER}/kikite-polybar-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-polybar-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-polybar-${VER}-linux-amd64/kikite-polybar" ~/.local/bin/
```

### 方式二：`go install` 或从源码构建（Go 1.23+）

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-polybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

或者在仓库根目录执行（默认安装到 `~/.local/bin`，可通过 `PREFIX=/usr/local` 覆盖）：

```bash
make install
```

请确保 `~/.local/bin` 已在你的 `PATH` 环境变量中。

## Polybar 配置

将以下配置块添加到 `~/.config/polybar/config.ini`，并在 `modules-left`、`modules-center` 或 `modules-right` 中加入 `kikite`：

```ini
[module/kikite]
type = custom/script
exec = kikite-polybar
tail = true
click-left = kikite-ctl play-pause
click-right = kikite-ctl next
click-middle = kikite-ctl star
scroll-up = kikite-ctl volume +5%
scroll-down = kikite-ctl volume -5%
```

如果你希望滚轮用于快进/快退而非调节音量，可将 `scroll-up` / `scroll-down` 替换为 `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`。

## 命令行参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--max-len <n>` | `48` | `Artist — Title` 标签最大字符长度（`0` 表示不截断） |
| `--url <url>` | *（自动发现）* | 覆盖 Kikite IPC HTTP 基础 URL |
| `--socket <path>` | *（自动发现）* | 覆盖 Kikite IPC Unix 域套接字路径（与 `--url` 互斥） |
| `--version` | `false` | 打印版本号并退出 |

完整 `kikite-ctl` 命令请参阅 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
