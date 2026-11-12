<div align="center">

<img src="docs/app-icon.png" width="128" alt="DiDa's icon: a faceted D on a pane of frosted glass">

# DiDa

**A light to-do list on a pane of frosted glass that floats over your desktop.**

Built with Go and the native UI of [MyGo](https://github.com/egoist/mygo): no web view and no JavaScript. It ships as a single app of a few megabytes and opens instantly.

[中文说明](#中文说明) · [Features](#features) · [Install](#install) · [Build](#build-from-source) · [Shortcuts](#keyboard-shortcuts)

</div>

---

## Screenshots

| To-do | Blue, with the date | Purple | Settings |
|:---:|:---:|:---:|:---:|
| <img src="docs/screenshots/list.png" width="200" alt="The to-do list"> | <img src="docs/screenshots/accent-blue.png" width="200" alt="The blue theme, with the date in the title bar"> | <img src="docs/screenshots/accent-purple.png" width="200" alt="The purple theme"> | <img src="docs/screenshots/settings.png" width="200" alt="The settings page"> |

> These pictures come from DiDa's view tests, over a stand-in backdrop. In the app, macOS draws the window's glass with whatever is on your desktop behind it.

## Features

- **Frosted glass window:** a frameless window with rounded corners, drawn in the Liquid Glass of macOS 26 and later. You can choose frosted or clear glass and set how transparent it is.
- **Four tabs:** To-do, Later, Done and Canceled.
- **Delayed move to Done:** a checked task stays in To-do, struck through, for 3 seconds before it moves to Done. Click it again in that time to keep it.
- **Swipe to sort:** swipe a task left with the mouse or two fingers on the trackpad to put it off or cancel it. Tasks in the other tabs can be restored or deleted the same way.
- **Subtasks that stay in sync:** checking every subtask checks the task, and checking the task checks every subtask. Click the `1/2 ⌄` count to show or hide the subtasks.
- **Groups:** create, rename, collapse and delete groups such as Work or Life, and move tasks between them.
- **Check-off animation:** a small spray of colored dots appears when you check a task.
- **Input bar from a handle:** click or pull up the handle at the bottom to show the input bar, then press Return to add a task. A drop-down chooses its group.
- **Menu bar and Dock:** DiDa has a menu bar icon as well as its Dock icon. Click the menu bar icon to show or hide the window, or right-click it for its menu. Closing the window hides it, and DiDa keeps running.
- **Global shortcut:** <kbd>⌥ Space</kbd> shows and hides DiDa from any app by default. You can change it or turn it off.
- **Pin to desktop:** keep the window on the desktop beneath other apps. The pin button, the tray menu and <kbd>⇧⌘P</kbd> each turn this on or off.
- **Settings page:**
  - Title bar shows the DiDa logo or today's date (`October 29, Thursday`)
  - 中文 / English
  - Light, dark, or follow the system
  - Eight theme colors, which tint the whole pane, or the default frosted off-white
  - Glass: frosted or clear, and its transparency
  - Interface size: compact, default or large
  - Open at login
- **Typography:** the logo is set in Great Vibes. Latin text, numbers and dates use JetBrains Mono, and Chinese text uses the system's PingFang.
- **Undo:** deleting a task or a group offers an undo.
- **No scroll bars:** lists scroll with the wheel or trackpad and show no scroll bars.

## Install

Download the latest `.dmg` from [Releases](https://github.com/Yohoia/DiDa-todo/releases), open it, and drag **DiDa** into Applications.

DiDa needs macOS. The glass looks best on macOS 26 or later; earlier versions draw the system's popover material instead.

> Builds that are not signed and notarized need a right-click → **Open** the first time.

## Build from source

You need [Go](https://go.dev/dl/) 1.27 or later. Native UI needs nothing else: no Node, no Bun, no cgo.

```sh
git clone https://github.com/Yohoia/DiDa-todo.git
cd DiDa-todo

go tool mygo dev     # run with live reload while you edit
go test ./...        # the view's tests, which run without a window
go tool mygo build   # package DiDa.app and a .dmg into build/
```

`go tool mygo` runs the MyGo CLI at the version `go.mod` pins.

The README's screenshots are rendered by a test:

```sh
DIDA_SCREENSHOTS=1 go test -run TestScreenshots
```

## Keyboard shortcuts

| Keys | Action |
|---|---|
| <kbd>⌥ Space</kbd> | Show or hide DiDa from anywhere (configurable) |
| <kbd>⌘ N</kbd> | Add a task |
| <kbd>⇧⌘ N</kbd> | New group |
| <kbd>⌘ 1</kbd> – <kbd>⌘ 4</kbd> | To-do, Later, Done, Canceled |
| <kbd>⌘ ,</kbd> | Settings |
| <kbd>⇧⌘ P</kbd> | Pin to the desktop, or unpin |
| <kbd>Return</kbd> | Save the task or the name being edited |
| <kbd>Esc</kbd> | Cancel an edit, close the input bar, close swiped rows, leave the settings, hide the window |
| <kbd>⌘ W</kbd> | Hide the window |

Mouse and trackpad:

- Double-click a task, a subtask or a group to rename it.
- Right-click a task to add subtasks, move it to another group, put it off, cancel it or delete it.
- Right-click a group's title to add a task to it, rename it, create a group or delete it.

## Where your data lives

Everything is kept in a single JSON file:

```
~/Library/Application Support/DiDa/dida.json
```

DiDa writes it in the background as you make changes, atomically, through a temporary file. If the file cannot be read, DiDa keeps it as `dida.json.broken` and starts fresh. While developing, `mygo dev` runs **DiDa Dev**, which keeps its own data apart from the installed app.

## Project layout

| File | What it holds |
|---|---|
| `main.go` | The app: its window, the tray, the global shortcut, and applying the settings to the system |
| `app.go` | The state, and what tasks, groups and the input bar do |
| `model.go` | Tasks, subtasks, groups, settings, and moving checked tasks after their delay |
| `view.go` | The list: header, tabs, groups, task rows, swipes, the input bar and the handle |
| `settings.go` | The settings page |
| `style.go` | Fonts, theme colors, palettes, sizes and icons |
| `burst.go` | The spray of dots as a task is checked |
| `i18n.go` | Every string in Chinese and English, and the title bar's date |
| `store.go` | Saving to and loading from the JSON file |
| `*_test.go` | View tests run without a window, and the screenshots |

## Icons

DiDa's icons come from its [Figma icon library](https://www.figma.com/design/bdjihXi7NZpCgdDWDiWtIq):

| File | Use |
|---|---|
| `resources/icon.png` | The app icon, 1024×1024, from which `mygo build` makes the `.icns` |
| `assets/tray-template.png` | The menu bar icon: a 36×36 black template that macOS tints |
| `assets/logo-mark.svg` | The faceted D as a single-color vector |
| `design/icons/` | The sources: the Dock icon's vector master, the menu bar SVG and an `.icns` |

## Credits

- [MyGo](https://github.com/egoist/mygo) by EGOIST: desktop apps in Go
- [Great Vibes](https://github.com/googlefonts/great-vibes) by Robert Leuschke, under the SIL Open Font License 1.1
- [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) by JetBrains, under the SIL Open Font License 1.1
- Icons drawn after [Lucide](https://lucide.dev) (ISC)

The fonts' licenses are in [`resources/licenses`](resources/licenses) and ship inside the app.

---

## 中文说明

**DiDa** 是一款浮在桌面上的磨砂玻璃待办清单，用 Go 和 [MyGo](https://github.com/egoist/mygo) 的原生 UI 编写，没有 WebView，也没有 JavaScript。整个应用只有几 MB，点开就能用。

### 功能

- **磨砂玻璃窗口**：无边框、大圆角，macOS 26 及以上使用系统原生的 Liquid Glass。玻璃可以选磨砂或通透，透明度也可以调。
- **四种状态**：待办、暂缓、已完成、已取消。
- **勾选后延迟移动**：勾选的任务先在「待办」里显示删除线，3 秒后才移到「已完成」。3 秒内再点一次就会留下。
- **左滑操作**：用鼠标拖动或触控板双指左滑，可以把任务暂缓或取消；在其他状态页里左滑可以恢复或删除。
- **父子任务联动**：子任务全部完成时父任务自动勾上，勾选父任务时所有子任务一起勾上。
- **分组**：可以新建、重命名、折叠、删除分组，也可以把任务移到别的分组。
- **勾选动效**：勾选时复选框周围会散开一圈彩色小点。
- **底部输入栏**：点一下底部把手或往上拉就会弹出，回车保存，下拉菜单选择分组。
- **菜单栏和 Dock**：左键点菜单栏图标显示或隐藏窗口，右键打开菜单。关闭窗口只是隐藏，不会退出。
- **全局快捷键**：默认 <kbd>⌥ Space</kbd>，在任何应用里都能呼出 DiDa，可以更换或关闭。
- **固定桌面**：将窗口固定在桌面，位于其他应用下方，图钉按钮、托盘菜单或 <kbd>⇧⌘P</kbd> 都能切换。
- **设置页**：
  - 标题栏显示 DiDa Logo 或当天日期
  - 中文 / English
  - 浅色 / 深色 / 跟随系统
  - 8 个主题色（包括默认的米白色），选中后整个窗口都会带上这个色调
  - 玻璃质感（磨砂 / 通透）和背景透明度
  - 界面大小（紧凑 / 标准 / 宽松）
  - 开机启动
- **字体**：Logo 用 Great Vibes；英文、数字和日期用 JetBrains Mono；中文用系统的苹方。

### 运行和打包

需要 Go 1.27 及以上：

```sh
git clone https://github.com/Yohoia/DiDa-todo.git
cd DiDa-todo
go tool mygo dev     # 开发模式，改代码会自动重启
go test ./...        # 运行测试
go tool mygo build   # 打包成 .app 和 .dmg
```

### 数据存在哪里

所有数据保存在 `~/Library/Application Support/DiDa/dida.json`。

### 常用快捷键

<kbd>⌘N</kbd> 添加待办 · <kbd>⇧⌘N</kbd> 新建分组 · <kbd>⌘1–4</kbd> 切换状态 · <kbd>⌘,</kbd> 设置 · <kbd>⇧⌘P</kbd> 固定桌面 · <kbd>Esc</kbd> 取消、收起或隐藏

---

<div align="center">

©2026 DiDa

</div>
