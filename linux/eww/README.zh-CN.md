[English](README.md) | **简体中文**

# Eww 集成

Eww（ElKowars wacky widgets）是一款基于 Yuck 的 Wayland/X11 桌面小部件系统。本集成可通过 `deflisten` 搭配 `kikite-waybar` 实时零轮询接收 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** 桌面端更新，或使用 `kikite-ctl status --json` 按需查询快照。

## 前置条件

从置顶滚动发布页 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest)、独立组件发布页（`kikite-ctl/v*`、`kikite-waybar/v*`）或 `make install` 安装 `kikite-ctl` 与 `kikite-waybar` 到你的 `PATH` 中。详见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md) 与 [`linux/waybar/README.zh-CN.md`](../waybar/README.zh-CN.md)。

## 配置

将以下内容添加到你的 Eww 配置（`~/.config/eww/eww.yuck`）：

### 推荐：使用 `deflisten` 零轮询实时流式更新

```yuck
(deflisten kikite-line
  :initial '{"text":"","tooltip":"Kikite is not playing","class":["stopped"],"alt":"stopped"}'
  "kikite-waybar --ascii")

(defwidget kikite []
  (eventbox
    :onclick "kikite-ctl play-pause"
    :onrightclick "kikite-ctl next"
    :onmiddleclick "kikite-ctl star"
    (label :text {kikite-line.text}
           :tooltip {kikite-line.tooltip})))
```

### 备选：使用 `defpoll` 定时轮询

```yuck
(defpoll kikite-state :interval "1s"
  :initial "{}"
  "kikite-ctl status --json")

(defwidget kikite []
  (eventbox :onclick "kikite-ctl play-pause"
    (label :text {kikite-state.track != "null" ? "${kikite-state.track.artist} — ${kikite-state.track.title}" : ""}
           :tooltip "点击播放/暂停")))
```

## 控制

Eww 的 `eventbox` 小部件在 Yuck 中原生支持 `:onclick`、`:onrightclick`、`:onmiddleclick` 与 `:onscroll`。

所有可用的 `kikite-ctl` 命令请参见 [`cli/README.zh-CN.md`](../../cli/README.zh-CN.md)，IPC v1 载荷结构请参见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)。
