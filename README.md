<div align="center">

<img src="docs/app-icon.png" width="128" alt="DiDa's icon: a faceted D on a pane of frosted glass">

# DiDa

**A light to-do list on a pane of frosted glass that floats over your desktop.**

Built with Go and the native UI of [MyGo](https://github.com/egoist/mygo): no web view and no JavaScript. Task data is stored locally in SQLite.

[中文说明](#中文说明) · [Features](#features) · [Install](#install) · [Build](#build-from-source) · [Shortcuts](#keyboard-shortcuts)

</div>

---

## Screenshots

| To-do | Blue, with the date | Purple | Settings |
|:---:|:---:|:---:|:---:|
| <img src="docs/screenshots/list.png" width="200" alt="The to-do list"> | <img src="docs/screenshots/accent-blue.png" width="200" alt="The blue theme, with the date in the title bar"> | <img src="docs/screenshots/accent-purple.png" width="200" alt="The purple theme"> | <img src="docs/screenshots/settings.png" width="200" alt="The settings page"> |

> These pictures come from DiDa's view tests, over a stand-in backdrop. In the app, macOS draws the window's glass with whatever is on your desktop behind it.

## Features

- **Native glass:** a frameless window with rounded corners. On macOS 26 and later, DiDa uses Liquid Glass; choose frosted or clear material and adjust the background transparency separately.
- **Four states:** To-do, Later, Done and Canceled. Swipe a row left to access the actions available in its current state.
- **Round checkboxes:** subtle circular outlines, a theme-colored fill when checked, and a small completion animation. A checked task stays in To-do for 3 seconds before moving to Done; uncheck it during that time to keep it there.
- **Linked subtasks:** checking every subtask checks its parent, and checking the parent checks all its subtasks. The progress count expands or collapses the subtask list.
- **Groups:** create, rename, collapse and delete groups, and move tasks between them.
- **One place to add and edit:** open the bottom input bar with its handle or <kbd>⌘N</kbd>. Click a task to load its text, group and time into that same bar. Press Return or click the return icon to save.
- **Compact group and time controls:** the group picker opens upward on the left, with an icon to add a group. The time sits on the right; click it to edit hours and minutes inline. Task rows show a time only when one has been saved.
- **Search:** use the search icon or <kbd>⌘F</kbd> to filter the list.
- **Floating ball:** <kbd>⌘M</kbd> shrinks DiDa into a soft, diffuse ball showing the remaining task count in Great Vibes. Its shadow breathes, its contour appears on hover, and dragging moves it to either side of the screen. Click to reopen the list. Breathing respects the system's Reduce Motion preference.
- **Pin to desktop:** the pin button, tray menu and <kbd>⇧⌘P</kbd> keep the main window beneath other apps as a desktop widget.
- **Glass when away:** optionally fade the window's background and controls when the pointer leaves, keeping the tasks visible. The amount of remaining control opacity is adjustable.
- **Menu bar and Dock:** click the tray icon to show or hide DiDa, or right-click for its menu. Closing the window hides the app; it keeps running.
- **Global shortcut and login:** <kbd>⌥ Space</kbd> shows or hides DiDa by default. Change or disable the shortcut and choose whether to open at login in General settings.
- **Three-second undo:** deleting a task, subtask or group offers Undo for 3 seconds. The timer pauses while the pointer or keyboard focus is on the notification.

Click the gear in the top right to open Settings. Options are organized into **Display** (language and interface size), **Appearance** (system, light or dark mode, theme color, glass material, background transparency and glass when away), and **General** (open at login and global shortcut). Eight color choices include the default off-white. Click the title to switch between the DiDa logo and today's date.

The logo and floating-ball count use **Great Vibes**. Other Latin text, numbers and dates use **JetBrains Mono**; Chinese uses the system's PingFang.

> Saved task times currently appear in the list and can be edited in the input bar. Native reminder notifications are not implemented yet.

## Install

Download the latest `.dmg` from [Releases](https://github.com/Yohoia/DiDa-todo/releases), open it, and drag **DiDa** into Applications.

DiDa needs macOS. The glass looks best on macOS 26 or later; earlier versions draw the system's popover material instead.

> Builds that are not signed and notarized need a right-click → **Open** the first time.

## Build from source

You need [Go](https://go.dev/dl/) 1.27.3 or later. Native UI needs nothing else: no Node, no Bun, no cgo.

```sh
git clone https://github.com/Yohoia/DiDa-todo.git
cd DiDa-todo

go tool mygo dev     # run with live reload while you edit
CGO_ENABLED=0 go test ./...  # tests without a native window
go tool mygo vet .          # Go and MyGo UI checks
go tool mygo build   # package DiDa.app and a .dmg into build/
```

`go tool mygo` runs the MyGo CLI at the version `go.mod` pins (currently v0.8.3).

For a local executable without packaging:

```sh
go build -o build/bin/DiDa .
./build/bin/DiDa
```

The packaged app is written to `build/darwin-arm64/DiDa.app` on Apple Silicon
(or `build/darwin-amd64/DiDa.app` on Intel). Use `go tool mygo build -skip-dmg`
to build the app without a disk image.

The README's screenshots are rendered by a test:

```sh
DIDA_SCREENSHOTS=1 CGO_ENABLED=0 go test ./internal/app -run TestScreenshots -count=1
```

## Keyboard shortcuts

| Keys | Action |
|---|---|
| <kbd>⌥ Space</kbd> | Show or hide DiDa from anywhere (configurable) |
| <kbd>⌘ N</kbd> | Open the input bar to add a task |
| <kbd>⌘ F</kbd> | Show or hide search |
| <kbd>⌘ M</kbd> | Shrink to the floating ball |
| <kbd>⇧⌘ N</kbd> | New group |
| <kbd>⌘ 1</kbd> – <kbd>⌘ 4</kbd> | To-do, Later, Done, Canceled |
| <kbd>⌘ ,</kbd> | Settings |
| <kbd>⇧⌘ P</kbd> | Pin to the desktop, or unpin |
| <kbd>Return</kbd> | Save the task or the name being edited |
| <kbd>Esc</kbd> | Cancel an edit, close the input bar, close swiped rows, leave the settings, hide the window |
| <kbd>⌘ W</kbd> | Hide the window |

Mouse and trackpad:

- Click a task to edit its text, group and time in the bottom input bar.
- Double-click a subtask or group title to rename it.
- Click the title to switch between the logo and date; click the floating ball to reopen the list.
- Right-click a task to add subtasks, move it to another group, put it off, cancel it or delete it.
- Right-click a group's title to add a task to it, rename it, create a group or delete it.

## Where your data lives

Tasks and preferences are kept on this Mac:

```
~/Library/Application Support/DiDa/dida.db
```

DiDa saves changes in the background. On the first launch after upgrading, it imports `dida.json` in one transaction and preserves both the original and a `dida.json.backup` copy. If import fails, the original stays available for another attempt. Set `DIDA_DATA_DIR` to an absolute path to use a separate development database.

DiDa works entirely offline. No account, cloud backend, email service or subscription is required. Upgrading removes the old account cache while preserving your tasks and preferences.

## Project layout

| Location | What it holds |
|---|---|
| `main.go` | The executable entry point; starts the application |
| `internal/app/runtime.go` | Native windows, tray menu, global shortcuts and system settings |
| `internal/app/app.go` | Application state and task, group and input actions |
| `internal/app/model.go`, `internal/app/store.go` | Domain data, settings and migration from JSON |
| `internal/db/` | Local SQLite storage |
| `internal/app/view.go`, `internal/app/settings.go` | Task list, composer and settings UI |
| `internal/app/style.go`, `internal/app/i18n.go` | Fonts, palette, sizing, icons and translations |
| `internal/app/float*.go`, `internal/app/burst.go`, `internal/app/pin_*.go` | Floating ball, completion animation and desktop integration |
| `internal/app/*_test.go` | Behavior tests and screenshot generation, beside the code they exercise |
| `internal/app/assets/` | Embedded runtime assets: fonts and the tray icon |
| `resources/` | App packaging icon and bundled font licenses |
| `design/` | Editable icon masters and exported design assets |
| `docs/` | README images and screenshots |
| `build/` | Local executables in `bin/` and packaged releases; ignored by Git |

Build and run a local executable with `go build -o build/bin/DiDa .` and
`./build/bin/DiDa`. Run `go test ./...` and `go tool mygo vet .` from the project root.

## Icons

DiDa's icons come from its [Figma icon library](https://www.figma.com/design/bdjihXi7NZpCgdDWDiWtIq):

| File | Use |
|---|---|
| `resources/icon.png` | The app icon, 1024×1024, from which `mygo build` makes the `.icns` |
| `internal/app/assets/tray-template.png` | The menu bar icon: a 36×36 black template that macOS tints |
| `design/icons/logo-mark.svg` | The faceted D as a single-color vector |
| `design/icons/` | The sources: the Dock icon's vector master, the menu bar SVG and an `.icns` |

## Credits

- [MyGo](https://github.com/egoist/mygo) by EGOIST: desktop apps in Go
- [Great Vibes](https://github.com/googlefonts/great-vibes) by Robert Leuschke, under the SIL Open Font License 1.1
- [JetBrains Mono](https://github.com/JetBrains/JetBrainsMono) by JetBrains, under the SIL Open Font License 1.1
- Icons drawn after [Lucide](https://lucide.dev) (ISC)

The fonts' licenses are in [`resources/licenses`](resources/licenses) and ship inside the app.

---

## 中文说明

**DiDa** 是一款浮在桌面上的磨砂玻璃待办清单，用 Go 和 [MyGo](https://github.com/egoist/mygo) 的原生 UI 编写，没有 WebView，也没有 JavaScript。待办与设置保存在本机 SQLite 数据库中。

### 功能

- **原生玻璃窗口**：无边框、大圆角。macOS 26 及以上使用 Liquid Glass，可分别调整磨砂／通透材质和背景透明度。
- **四种状态**：待办、暂缓、已完成、已取消；左滑任务显示当前状态对应的操作。
- **圆形勾选框**：默认使用轻薄边框，选中后填充主题色，并播放彩色小点动效。勾选后先显示删除线，3 秒后移到「已完成」，期间可再次点击取消勾选。
- **父子任务联动**：子任务全部完成时父任务自动勾选，勾选父任务时所有子任务一起勾选；点击进度可展开或收起子任务。
- **分组**：新建、重命名、折叠、删除分组，也可以移动任务所属分组。
- **底部统一编辑**：点击底部把手或按 <kbd>⌘N</kbd> 添加待办；点击已有任务，其内容、分组和时间会载入同一输入栏，按回车或点击回车图标保存。
- **紧凑的分组和时间选择**：左侧分组列表向上展开，列表中的加号可新建分组；右侧时间点击后直接编辑小时与分钟。任务未设置时间时，列表右侧不显示时间。
- **搜索**：点击搜索图标或按 <kbd>⌘F</kbd> 筛选列表。
- **弥散悬浮球**：按 <kbd>⌘M</kbd> 收起清单，显示剩余待办数量。数字使用标题同款艺术字体，阴影呈呼吸效果，悬停时显现轮廓；可拖动并吸附屏幕两侧，点击展开。开启系统「减少动态效果」时停止呼吸动画。
- **固定桌面**：通过顶部图钉、托盘菜单或 <kbd>⇧⌘P</kbd>，将主窗口固定在其他应用下方的桌面上。
- **离开时化为液态玻璃**：鼠标移开后淡化背景与控件，保留任务内容，可调整控件的保留程度。
- **菜单栏与 Dock**：点击托盘图标显示或隐藏 DiDa，右键打开菜单；关闭窗口只会隐藏应用。
- **全局快捷键与开机启动**：默认 <kbd>⌥ Space</kbd> 呼出或隐藏应用，可更换或关闭快捷键，也可设置开机启动。
- **3 秒撤销**：删除待办、子任务或分组后提供 3 秒撤销机会，鼠标悬停或键盘焦点进入提示时暂停计时。

点击右上角齿轮打开设置。设置页分为 **显示**（语言、界面大小）、**外观**（跟随系统、浅色或深色模式，主题色、玻璃质感、背景透明度、离开时化为液态玻璃）和 **通用**（开机启动、全局快捷键）。共 8 个配色选项，包含默认米白色。点击标题可切换 Logo 和日期。

**玻璃质感**决定系统材质的磨砂／通透效果，**背景透明度**决定背景色的遮盖程度，两者独立调整。Logo 与悬浮球数字使用 **Great Vibes**，其他英文、数字和日期使用 **JetBrains Mono**，中文使用系统苹方。

> 当前支持保存、显示和编辑任务时间，系统提醒通知尚未实现。

### 运行和打包

需要 Go 1.27.3 及以上，无需 Node、Bun 或 cgo：

```sh
git clone https://github.com/Yohoia/DiDa-todo.git
cd DiDa-todo
go tool mygo dev     # 开发模式，改代码会自动重启
CGO_ENABLED=0 go test ./...  # 运行测试
go tool mygo vet .          # 静态检查
go tool mygo build   # 打包成 .app 和 .dmg
```

本地直接运行：

```sh
go build -o build/bin/DiDa .
./build/bin/DiDa
```

源码及测试位于 `internal/app/`，内嵌字体与托盘图标位于 `internal/app/assets/`，设计素材位于 `design/`，文档图片位于 `docs/`，打包资源与许可证位于 `resources/`，编译产物集中在 `build/`。完整目录说明见 [Project layout](#project-layout)。

### 数据存在哪里

待办与设置保存在 `~/Library/Application Support/DiDa/dida.db`。首次升级会自动导入旧的 `dida.json`，并保留原文件与 `dida.json.backup`。本地开发可用 `DIDA_DATA_DIR` 指定单独的数据目录。应用完全离线运行，无需账号、云端后端、邮件服务或订阅。升级时会清理旧账户缓存，保留待办与设置。

### 常用快捷键

<kbd>⌘N</kbd> 添加待办 · <kbd>⌘F</kbd> 搜索 · <kbd>⌘M</kbd> 收起为悬浮球 · <kbd>⇧⌘N</kbd> 新建分组 · <kbd>⌘1–4</kbd> 切换状态 · <kbd>⌘,</kbd> 设置 · <kbd>⇧⌘P</kbd> 固定桌面 · <kbd>Esc</kbd> 取消、收起或隐藏

---

<div align="center">

©2026 DiDa

</div>

### 远程更新

参见[更新与发布说明](docs/updates.md)，包括签名、GitHub Release 草稿和国内镜像同步。
