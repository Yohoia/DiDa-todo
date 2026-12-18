package app

import (
	"fmt"
	"strings"
	"time"
)

// Languages DiDa is written in.
const (
	langZh = "zh"
	langEn = "en"
)

// strs holds every string DiDa shows, in Chinese and in English.
var strs = map[string][2]string{

	"data.openFailed":     {"无法打开待办数据", "Couldn’t open your tasks"},
	"data.openFailedBody": {"请检查此文件夹是否可读写，然后重新打开 DiDa：\n%s", "Check that this folder is readable and writable, then reopen DiDa:\n%s"},

	"tab.todo":     {"待办", "To-do"},
	"tab.paused":   {"暂缓", "Later"},
	"tab.done":     {"已完成", "Done"},
	"tab.canceled": {"已取消", "Canceled"},
	"tabs":         {"状态", "Status"},

	"empty.todo":     {"还没有待办，点下方把手添加一个", "Nothing to do. Click the handle below to add a task."},
	"empty.paused":   {"没有暂缓的事项", "Nothing put off"},
	"empty.done":     {"完成的事项会出现在这里", "Finished tasks show up here"},
	"empty.canceled": {"没有取消的事项", "Nothing canceled"},
	"group.none":     {"暂无待办", "No tasks"},

	"group.add":       {"在此分组添加待办", "Add a task here"},
	"rename":          {"重命名", "Rename"},
	"group.new":       {"新建分组", "New group"},
	"group.newMenu":   {"新建分组…", "New group…"},
	"group.delete":    {"删除分组", "Delete group"},
	"group.default":   {"新分组", "New group"},
	"group.inbox":     {"收件箱", "Inbox"},
	"group.deleted":   {"已删除分组「%s」", "Deleted group “%s”"},
	"task.deleted":    {"已删除「%s」", "Deleted “%s”"},
	"undo":            {"撤销", "Undo"},
	"task.addSub":     {"添加子任务", "Add subtask"},
	"task.moveGroup":  {"移动到分组", "Move to group"},
	"task.backToTodo": {"移回待办", "Move to To-do"},
	"task.pause":      {"暂缓", "Later"},
	"task.cancel":     {"取消", "Cancel"},
	"task.restore":    {"恢复", "Restore"},
	"delete":          {"删除", "Delete"},
	"check":           {"完成", "Done"},
	"name":            {"名称", "Name"},
	"subs.toggle":     {"展开或收起子任务", "Show or hide subtasks"},

	"composer.placeholder":    {"添加待办，回车保存", "Add a task, press Return"},
	"composer.subPlaceholder": {"为「%s」添加子任务", "Add a subtask to “%s”"},
	"composer.sub":            {"子任务", "Subtask"},
	"composer.toTask":         {"改为添加待办", "Add a task instead"},
	"composer.group":          {"分组：%s", "Group: %s"},
	"composer.add":            {"添加", "Add"},
	"composer.label":          {"新待办", "New task"},
	"handle.open":             {"添加待办", "Add task"},
	"handle.close":            {"收起输入栏", "Hide input"},

	"settings":           {"设置", "Settings"},
	"settings.open":      {"设置（⌘,）", "Settings (⌘,)"},
	"back":               {"返回", "Back"},
	"sec.display":        {"显示", "Display"},
	"sec.look":           {"外观", "Appearance"},
	"sec.general":        {"通用", "General"},
	"language":           {"语言", "Language"},
	"accent":             {"主题色", "Accent color"},
	"glass":              {"玻璃质感", "Glass"},
	"glass.frosted":      {"磨砂", "Frosted"},
	"glass.clear":        {"通透", "Clear"},
	"transparency":       {"背景透明度", "Transparency"},
	"scale":              {"界面大小", "Interface size"},
	"scale.compact":      {"紧凑", "Compact"},
	"scale.default":      {"标准", "Default"},
	"scale.large":        {"宽松", "Large"},
	"login":              {"开机启动", "Open at login"},
	"shortcut":           {"全局快捷键", "Global shortcut"},
	"shortcut.none":      {"不使用", "None"},
	"shortcut.taken":     {"快捷键 %s 已被占用，请换一个", "%s is taken by another app. Choose another."},
	"data.broken":        {"数据文件已损坏，已备份为 %s", "The data file was damaged and was kept as %s"},
	"accent.blue":        {"蓝", "Blue"},
	"accent.purple":      {"紫", "Purple"},
	"accent.teal":        {"青", "Teal"},
	"accent.orange":      {"橙", "Orange"},
	"accent.red":         {"红", "Red"},
	"accent.pink":        {"粉", "Pink"},
	"accent.amber":       {"琥珀", "Amber"},
	"accent.default":     {"默认", "Default"},
	"tray.toggle":        {"显示 / 隐藏 DiDa", "Show / Hide DiDa"},
	"tray.add":           {"添加待办", "Add Task"},
	"tray.settings":      {"设置…", "Settings…"},
	"tray.quit":          {"退出 DiDa", "Quit DiDa"},
	"title.toClock":      {"点击显示日期", "Click to show the date"},
	"title.toLogo":       {"点击显示 DiDa", "Click to show DiDa"},
	"desk":               {"固定在桌面", "Pin to desktop"},
	"desk.on":            {"已固定在桌面，像小组件一样（⇧⌘P）", "Pinned to the desktop, as a widget (⇧⌘P)"},
	"desk.off":           {"固定在桌面（⇧⌘P）", "Pin to the desktop (⇧⌘P)"},
	"desk.hint":          {"像 macOS 桌面小组件：位于所有窗口下方，切换桌面、显示桌面和隐藏应用时都保持在原位", "As a macOS desktop widget: below every window, staying put through Spaces, Show Desktop and Hide"},
	"appearance":         {"模式", "Mode"},
	"appearance.system":  {"跟随系统", "System"},
	"appearance.light":   {"浅色", "Light"},
	"appearance.dark":    {"深色", "Dark"},
	"menu.settings":      {"设置…", "Settings…"},
	"update.check":       {"检查更新…", "Check for Updates…"},
	"update.busy":        {"正在检查或安装更新。", "An update check or installation is in progress."},
	"update.disabled":    {"无法在当前位置更新。请将正式版 DiDa 移到可写的应用程序文件夹后重试。", "Move a release build of DiDa to a writable Applications folder and try again."},
	"update.unavailable": {"当前版本 v%s，最新公开版本 %s。\n该公开版本未提供应用内更新包。", "Installed version v%s. Latest public release %s.\nThis release has no in-app update package."},
	"update.failed":      {"检查更新失败，请稍后重试。", "Could not check for updates. Try again later."},
	"update.latest":      {"DiDa %s 已是最新版本。", "DiDa %s is up to date."},
	"update.offer":       {"DiDa %s 可用（当前版本 %s）", "DiDa %s is available (current version %s)"},
	"update.install":     {"更新并重启", "Install and Restart"},
	"update.later":       {"稍后提醒", "Later"},
	"update.skip":        {"跳过此版本", "Skip This Version"},
	"update.error":       {"更新安装失败，请稍后重试。", "Could not install the update. Try again later."},
	"menu.about":         {"关于 DiDa", "About DiDa"},
	"menu.hide":          {"隐藏 DiDa", "Hide DiDa"},
	"menu.view":          {"显示", "View"},
	"menu.window":        {"窗口", "Window"},
	"float.shrink":       {"缩小为悬浮球（⌘M）", "Shrink to a floater (⌘M)"},
	"float.open":         {"打开 DiDa", "Open DiDa"},
	"float.tip":          {"点击展开，拖动移动", "Click to open, drag to move"},
	"tray.shrink":        {"缩小为悬浮球", "Shrink to Floater"},
	"dim.away":           {"离开时化为液态玻璃", "Liquid glass when away"},
	"dim.level":          {"内容保留", "Keep showing"},
	"dim.hint":           {"鼠标离开后，背景化为通透的液态玻璃，只留下待办", "When the pointer leaves, the pane turns to clear liquid glass around the tasks"},
	"demo.work":          {"工作", "Work"},
	"demo.life":          {"生活", "Life"},
	"demo.welcome":       {"欢迎使用 DiDa", "Welcome to DiDa"},
	"demo.sub1":          {"子任务全部完成，父任务会自动勾选", "Finish every subtask to check off its task"},
	"demo.sub2":          {"右键任务可以添加子任务", "Right-click a task to add subtasks"},
	"demo.swipe":         {"向左滑动任务，可以暂缓或取消", "Swipe a task left to put it off or cancel it"},
	"demo.handle":        {"点击或上拉底部把手，添加待办", "Click or pull up the handle below to add a task"},
	"demo.settings":      {"右上角齿轮可以换主题色和语言", "The gear at the top right changes colors and language"},

	// 阶段 1 新增：搜索和日期相关文案
	"search.placeholder":    {"搜索待办...", "Search tasks..."},
	"search.label":          {"搜索", "Search"},
	"search.clear":          {"清除搜索", "Clear search"},
	"search.noResults":      {"无匹配结果", "No matches"},
	"date.none":             {"无日期", "No date"},
	"date.label":            {"截止日期", "Due date"},
	"date.today":            {"今天", "Today"},
	"date.tomorrow":         {"明天", "Tomorrow"},
	"date.pickDate":         {"选择日期", "Pick a date"},
	"date.clear":            {"清除日期", "Clear date"},
	"date.setReminder":      {"设置提醒", "Set reminder"},
	"remind.at":             {"提醒时间", "Remind at"},
	"remind.none":           {"无提醒", "No reminder"},
	"composer.time.toggle":  {"设置提醒时间", "Set reminder time"},
	"composer.time.edit":    {"编辑提醒时间", "Edit reminder time"},
	"composer.time.confirm": {"确认提醒时间", "Confirm reminder time"},
	"composer.time.hour":    {"小时", "Hours"},
	"composer.time.minute":  {"分钟", "Minutes"},
	"composer.time.invalid": {"小时需为 0–23，分钟需为 0–59", "Hours: 0–23. Minutes: 0–59."},
	"composer.save":         {"保存修改", "Save changes"},
}

// tr returns the string of key in lang, formatted with args when given.
func tr(lang, key string, args ...any) string {
	s, ok := strs[key]
	if !ok {
		return key
	}
	out := s[0]
	if lang == langEn {
		out = s[1]
	}
	if len(args) > 0 {
		out = fmt.Sprintf(out, args...)
	}
	return out
}

func (a *app) tr(key string, args ...any) string {
	return tr(a.data.Settings.Language, key, args...)
}

// languageFor picks DiDa's language from the user's preferred languages.
func languageFor(preferred []string) string {
	for _, l := range preferred {
		switch {
		case strings.HasPrefix(l, "zh"):
			return langZh
		case strings.HasPrefix(l, "en"):
			return langEn
		}
	}
	return langZh
}

var (
	weekdaysZh = [7]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
)

// formatDate is the date the title bar shows, as October 29, Thursday or
// 10月29日，星期四.
func formatDate(lang string, t time.Time) string {
	if lang == langEn {
		return fmt.Sprintf("%s %d, %s", t.Month(), t.Day(), t.Weekday())
	}
	return fmt.Sprintf("%d月%d日，%s", int(t.Month()), t.Day(), weekdaysZh[t.Weekday()])
}
