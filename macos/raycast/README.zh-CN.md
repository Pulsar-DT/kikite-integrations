[English](README.md) | **简体中文**

# Raycast 集成（macOS）

Raycast 是一款面向 macOS 的 TypeScript/React 扩展启动器。本集成通过 Raycast 的 `ShellScript` API 调用 `kikite-ctl`，用于控制并查看 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 桌面端状态。

## 前置条件

从置顶滚动发布页 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest)（`kikite-ctl-<version>-darwin-{arm64,amd64}.tar.gz`）、独立版本（`kikite-ctl/v*`）或 `make install` 安装 `kikite-ctl` 到你的 `PATH` 中（例如 `/usr/local/bin/kikite-ctl` 或 `/opt/homebrew/bin/kikite-ctl`）。详见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)。

## 配置

创建一个 Raycast 扩展目录（`~/.raycast/extensions/kikite/` 或从源码安装）：

```bash
mkdir -p ~/.raycast/extensions/kikite
cd ~/.raycast/extensions/kikite
npm init -y
npm install @raycast/api @raycast/utils
```

创建 `package.json`：

```json
{
  "name": "kikite",
  "title": "Kikite",
  "description": "Control Kikite music player",
  "icon": "/icon.png",
  "commands": [
    {
      "name": "play-pause",
      "title": "Play/Pause",
      "mode": "background"
    },
    {
      "name": "next",
      "title": "Next Track",
      "mode": "background"
    },
    {
      "name": "status",
      "title": "Now Playing",
      "mode": "view"
    }
  ]
}
```

创建 `play-pause.tsx`：

```tsx
import { ShellScript } from "@raycast/api";

export default async function () {
  await ShellScript.run("kikite-ctl play-pause");
}
```

创建 `status.tsx`：

```tsx
import { ShellScript, List } from "@raycast/api";

export default async function () {
  const output = await ShellScript.run("kikite-ctl status --json");
  const state = JSON.parse(output);
  if (!state.track) {
    return <List.EmptyView title="Kikite 未在播放" />;
  }
  return (
    <List>
      <List.Item
        title={state.track.title}
        subtitle={state.track.artist}
        accessories={[{ text: state.playing ? "▶" : "⏸" }]}
      />
    </List>
  );
}
```

## 控制

可将 Raycast 命令绑定为全局快捷键，或直接通过命令面板调用。所有可用的 `kikite-ctl` 命令请参见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 载荷结构请参见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
