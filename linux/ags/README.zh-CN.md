[English](README.md) | **简体中文**

# AGS 集成

AGS（Aylur's GTK Shell）是一款基于 TypeScript/GJS 的 Wayland 桌面 Shell。本集成通过 `Subprocess` 调用 `kikite-waybar` 或 `kikite-ctl watch --json`，实时接收来自 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 桌面端的播放状态。

## 前置条件

从置顶滚动发布页 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest)、独立组件发布页（`kikite-ctl/v*`、`kikite-waybar/v*`）或 `make install` 安装 `kikite-ctl`（若使用预格式化流还需安装 `kikite-waybar`）到你的 `PATH` 中。详见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md) 与 [`linux/waybar/README.zh-CN.md`](../waybar/README.zh-CN.md)。

## 配置

将以下内容添加到你的 AGS 配置中（如 `~/.config/ags/app.js`）：

```javascript
import { Subprocess } from 'resource:///com/github/Aylur/ags/service/subprocess.js'

const kikite = new Subprocess({
    cmd: ['kikite-waybar'],  // 或 ['kikite-ctl', 'watch', '--json']
    stdout: CHALK  // 逐行流式读取
})

kikite.connect('stdout', (_, line) => {
    if (!line.trim()) return
    const state = JSON.parse(line)
    // 使用 state.text、state.tooltip、state.class 更新组件
})

kikite.start()
```

或使用 `kikite-ctl watch --json` 获取原始 IPC v1 状态：

```javascript
const kikite = new Subprocess({
    cmd: ['kikite-ctl', 'watch', '--json'],
    stdout: CHALK
})

kikite.connect('stdout', (_, line) => {
    const state = JSON.parse(line)
    // state.playing, state.track.title, state.track.artist 等
})
```

## 控制

绑定快捷键或点击事件：

```javascript
widget.onPrimaryClick = () => Utils.execAsync(['kikite-ctl', 'play-pause'])
```

所有可用的 `kikite-ctl` 命令请参见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 载荷结构请参见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
