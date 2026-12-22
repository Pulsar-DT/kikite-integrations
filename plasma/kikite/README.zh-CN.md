[English](README.md) | **简体中文**

# Kikite Plasma 6 小部件

面向 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop 的 KDE Plasma 6 Plasmoid（`org.kikite.plasmoid`），用于展示当前播放曲目的专辑封面、播放进度条以及贴合 Plasma 主题的媒体控制按钮。

## 功能特性

- **正在播放卡片：** 显示 64×64 曲目专辑封面（当 Kikite 已将 `track.coverPath` 缓存至本地时）、曲目标题、跟随主题的艺术家副标题以及实时进度条。
- **主题化播放控制：** 通过 `POST /control` 发送上一曲、播放/暂停、下一曲 `ToolButton` 控制指令。
- **面板状态集成：** 动态更新小部件图标（`media-playback-start` / `media-playback-pause`），并在播放时切换为 `ActiveStatus`，暂停或空闲时切换为 `PassiveStatus`。

## 安装

### 方式一：预编译 `.plasmoid` 安装包（推荐）

从固定滚动的 [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) 发布页或 [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) 上指定的 `plasma/v*` 标签下载 `kikite-plasma-<version>.plasmoid`：

```bash
# 使用 GitHub CLI 从滚动 `latest` 下载最新构建：
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-plasma-*.plasmoid'
kpackagetool6 --type Plasma/Applet --install kikite-plasma-*.plasmoid

# 或使用 curl 下载精确版本标签：
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/plasma/${VER}/kikite-plasma-${VER}.plasmoid"
kpackagetool6 --type Plasma/Applet --install "kikite-plasma-${VER}.plasmoid"
```

如需升级已有安装，请将 `--install` 替换为 `--upgrade`。

### 方式二：从源码目录安装

在 `plasma/kikite/` 目录中执行：

```bash
kpackagetool6 --type Plasma/Applet --install .
# 或升级：
kpackagetool6 --type Plasma/Applet --upgrade .
```

随后右键点击面板或桌面 → **添加部件（Add Widgets）** → 搜索 **Kikite** 即可添加。

## 卸载

```bash
kpackagetool6 --type Plasma/Applet --remove org.kikite.plasmoid
```

## 运行要求与说明

- 需要正在运行且已启用本地 IPC 服务的 **[Kikite](https://github.com/Pulsar-DT/kikite/blob/main/README.zh-CN.md)** Desktop（默认地址 `http://127.0.0.1:47823`；详见 [`kikite/docs/zh-CN/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/zh-CN/ipc.md)）。
- 需要 KDE Plasma 6（`X-Plasma-API-Minimum-Version: 6.0`）。你可以使用 `plasmoidviewer -a org.kikite.plasmoid` 独立预览该小部件。
- 本小部件每秒轮询一次 `GET /state`，并向 `http://127.0.0.1:47823` 发送 `POST /control` 控制指令（可在 [`contents/ui/main.qml`](./contents/ui/main.qml) 中修改 `ipcUrl` 属性进行自定义）。
