[English](README.md) | **简体中文**

# Quickshell 集成

Quickshell 是一款基于 QML 的 Wayland 桌面 Shell。本集成通过子进程调用 `kikite-waybar`（Waybar 格式的 SSE JSON 流）或 `kikite-ctl watch --json`（原始 IPC v1 状态 JSON），实时接收来自 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 桌面端的播放状态。

## 前置条件

从置顶滚动发布页 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest)、独立组件发布页（`kikite-ctl/v*`、`kikite-waybar/v*`）或 `make install` 安装 `kikite-ctl`（若使用预格式化流还需安装 `kikite-waybar`）到你的 `PATH` 中。详见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md) 与 [`linux/waybar/README.zh-CN.md`](../waybar/README.zh-CN.md)。

## 配置

将以下内容添加到你的 Quickshell 配置中（如 `~/.config/quickshell/shell.qml`）：

```qml
import QtQuick
import qs.services

Process {
    id: kikite
    command: ["kikite-waybar"]  // 或 ["kikite-ctl", "watch", "--json"]
    onStdoutChanged: {
        // 按行解析 stdout 输出的 JSON
        const lines = stdout.toString().trim().split("\n")
        for (const line of lines) {
            if (!line) continue
            const state = JSON.parse(line)
            // 使用 state.text、state.tooltip、state.class 更新界面
        }
    }
}
```

或使用 `kikite-ctl watch --json` 获取原始 IPC v1 状态 JSON：

```qml
Process {
    id: kikite
    command: ["kikite-ctl", "watch", "--json"]
    onStdoutChanged: {
        const state = JSON.parse(stdout.toString().trim())
        // state.playing, state.track.title, state.track.artist 等
    }
}
```

## 控制

将快捷键或点击事件绑定到 `kikite-ctl` 命令：

```qml
MouseArea {
    onClicked: Process.start(["kikite-ctl", "play-pause"])
}
```

所有可用的 `kikite-ctl` 命令请参见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 载荷结构请参见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
