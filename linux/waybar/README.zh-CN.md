[English](README.md) | **简体中文**

# Waybar 模块（`kikite-waybar`）

面向 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 的原生 Go SSE Waybar 守护进程（`kikite-waybar`）——在切歌、播放/暂停、收藏、音量调整或同听（Listen-Along）状态变化时瞬时更新，零轮询、零 Python 依赖。

- 自动通过 `$XDG_RUNTIME_DIR/kikite/ipc.json`（回退路径 `~/.cache/kikite/ipc.json`）发现 Kikite，优先使用 Unix 域套接字并在不可用时透明回退到本地回环 HTTP，支持跨重启自动重连。
- 自动转义曲目元数据中的 Pango 标记字符（`&`、`<`、`>`），确保包含 `R&B` 或 `<3` 等字符的标题正常渲染。
- 对连续相同的状态帧去重，避免 Waybar 产生不必要的重绘。

## 安装

### 方式一：预编译发布二进制文件（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `kikite-waybar/v*` 与 `kikite-ctl/v*` 标签下载 `kikite-waybar`（以及用于点击/滚轮操作的 `kikite-ctl`）：

- **发布资产：** `kikite-waybar-<version>-linux-{amd64,arm64}.tar.gz`（内含 `kikite-waybar` 和 `config.jsonc`）与 `kikite-ctl-<version>-linux-{amd64,arm64}.tar.gz`

```bash
# 使用 GitHub CLI 从滚动 `latest` 下载最新构建（如需 ARM64 请将 amd64 替换为 arm64）：
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-waybar-*-linux-amd64.tar.gz' -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-waybar-*-linux-amd64.tar.gz
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-waybar-*-linux-amd64/kikite-waybar kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-waybar/${VER}/kikite-waybar-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-waybar-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-waybar-${VER}-linux-amd64/kikite-waybar" ~/.local/bin/
```

### 方式二：`go install` 或从源码构建（Go 1.23+）

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-waybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

或者在仓库根目录执行（默认安装到 `~/.local/bin`，可通过 `PREFIX=/usr/local` 覆盖）：

```bash
make install
```

请确保 `~/.local/bin` 已在你的 `PATH` 环境变量中。

## Waybar 配置

将 [`config.jsonc`](./config.jsonc) 合并到 `~/.config/waybar/config.jsonc`，并在 `modules-left`、`modules-center` 或 `modules-right` 中添加 `"custom/kikite"`：

```jsonc
{
  "custom/kikite": {
    "exec": "kikite-waybar",
    "return-type": "json",
    "restart-interval": 5,
    "on-click": "kikite-ctl play-pause",
    "on-click-right": "kikite-ctl next",
    "on-click-middle": "kikite-ctl star",
    "on-scroll-up": "kikite-ctl volume +5%",
    "on-scroll-down": "kikite-ctl volume -5%"
  }
}
```

如果你希望滚轮用于快进/快退而非调节音量，可将 `on-scroll-up` / `on-scroll-down` 替换为 `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`。

## 命令行参数

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--max-len <n>` | `48` | `Artist — Title` 标签最大字符长度（`0` 表示不截断） |
| `--ascii` | `false` | 使用标准 Unicode 图标（`▶`/`⏸`/`★`）替代 Nerd Font 字形 |
| `--url <url>` | *（自动发现）* | 覆盖 Kikite IPC HTTP 基础 URL |
| `--socket <path>` | *（自动发现）* | 覆盖 Kikite IPC Unix 域套接字路径（与 `--url` 互斥） |
| `--version` | `false` | 打印版本号并退出 |

如果未安装 Nerd Font 字体，请将配置设为 `"exec": "kikite-waybar --ascii"`。

## CSS 类名

- `.playing` / `.paused` / `.stopped`
- `.starred`（当前曲目已收藏时自动添加）

`~/.config/waybar/style.css` 样式示例：

```css
#custom-kikite.stopped {
  opacity: 0;
  padding: 0;
  margin: 0;
}

#custom-kikite.paused {
  opacity: 0.7;
}

#custom-kikite.starred {
  color: #f9e2af;
}
```

完整 `kikite-ctl` 命令请参阅 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 协议规范请参阅 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
