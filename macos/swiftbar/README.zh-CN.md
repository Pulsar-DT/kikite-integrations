[English](README.md) | **简体中文**

# SwiftBar 集成（macOS）

SwiftBar 是一款可运行 Shell 脚本的 macOS 菜单栏工具。本集成通过 `kikite-ctl` 查询并控制 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 桌面端。

## 前置条件

- 从 [swiftbar.app](https://swiftbar.app) 或通过 `brew install swiftbar` 安装 SwiftBar。
- 安装 `jq`（`brew install jq`）与 `kikite-ctl`（可从置顶滚动发布页 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 下载 `kikite-ctl-<version>-darwin-{arm64,amd64}.tar.gz`、使用固定 `kikite-ctl/v*` 发布版或运行 `make install`；详见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)）。

## 配置

创建插件脚本（`~/Library/Application Support/SwiftBar/kikite.5s.sh`）：

```bash
#!/bin/bash
# <bitbar.title>Kikite</bitbar.title>
# <bitbar.version>v1.0</bitbar.version>
# <bitbar.author>Kikite</bitbar.author>
# <bitbar.desc>Now playing from Kikite</bitbar.desc>

export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/.local/bin:$PATH"

state=$(kikite-ctl status --json 2>/dev/null)
if [ -z "$state" ]; then
  echo "⏸ | color=gray"
  echo "---"
  echo "Kikite not running | color=gray"
  exit 0
fi

if [ "$(echo "$state" | jq -r '.track // empty')" = "" ]; then
  echo "⏸ | color=gray"
  echo "---"
  echo "Nothing playing | color=gray"
  exit 0
fi

playing=$(echo "$state" | jq -r '.playing')
title=$(echo "$state" | jq -r '.track.title // "Unknown"')
artist=$(echo "$state" | jq -r '.track.artist // "Unknown"')

if [ "$playing" = "true" ]; then
  icon="▶"
  color="green"
else
  icon="⏸"
  color="orange"
fi

echo "$icon $title | color=$color"
echo "---"
echo "$artist"
echo "---"
echo "Play/Pause | bash=kikite-ctl param1=play-pause terminal=false refresh=true"
echo "Next | bash=kikite-ctl param1=next terminal=false refresh=true"
echo "Previous | bash=kikite-ctl param1=prev terminal=false refresh=true"
```

赋予可执行权限：

```bash
chmod +x ~/Library/Application\ Support/SwiftBar/kikite.5s.sh
```

SwiftBar 默认每 5 秒运行一次该脚本（修改文件名后缀即可调整刷新间隔）。`|` 分隔符用于定义菜单项，`bash=` 用于在点击时执行命令。

## 控制

SwiftBar 菜单项支持通过 `bash=`、`osascript=` 与 `href=` 触发操作。所有可用的 `kikite-ctl` 命令请参见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 载荷结构请参见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
