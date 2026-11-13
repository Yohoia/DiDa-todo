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
	"account.haveCode":        {"我已有验证码", "I have a code"},
	"account.useCodeFor":      {"输入 %s 收到的验证码。", "Enter the code received at %s."},
	"account.welcome":         {"让我们开始吧", "Let’s get started"},
	"account.emailPrompt":     {"请输入你的邮箱地址", "Enter your email address"},
	"account.trialBadge":      {"🎁 7 天免费试用 · 无需信用卡", "🎁 7-day free trial · No credit card"},
	"account.codeSent":        {"验证码已发送至 %s", "Code sent to %s"},
	"account.codeExpiryShort": {"有效期 5 分钟", "Expires in 5 minutes"},
	"account.loginVerb":       {"登录", "Sign in"},
	"account.inboxHint":       {"没收到邮件？请查看垃圾邮件。验证码 5 分钟内有效。", "Check spam if needed. Valid for 5 minutes."},
	"account.sending":         {"正在发送…", "Sending…"},
	"account.verifying":       {"正在登录…", "Signing in…"},

	"data.openFailed":     {"无法打开待办数据", "Couldn’t open your tasks"},
	"data.openFailedBody": {"请检查此文件夹是否可读写，然后重新打开 DiDa：\n%s", "Check that this folder is readable and writable, then reopen DiDa:\n%s"},

	"account.loading":          {"正在读取账户", "Checking your account"},
	"account.loadingBody":      {"马上就好。", "This should only take a moment."},
	"account.login":            {"登录 DiDa", "Sign in to DiDa"},
	"account.trialIntro":       {"登录后即可开始使用，首次登录会记录 7 天试用期。", "Sign in to use DiDa. A 7-day trial period is recorded from your first sign-in."},
	"account.email":            {"邮箱", "Email address"},
	"account.send":             {"发送验证码", "Send code"},
	"account.checkEmail":       {"查看邮箱", "Check your inbox"},
	"account.sent":             {"验证码已发送至 %s。5 分钟内有效。", "We sent a code to %s. It expires in 5 minutes."},
	"account.code":             {"6 位验证码", "6-digit code"},
	"account.verify":           {"确认登录", "Sign in"},
	"account.resend":           {"重新发送", "Resend code"},
	"account.editEmail":        {"更换邮箱", "Change email"},
	"account.working":          {"正在处理…", "Working…"},
	"account.invalidEmail":     {"请输入有效的邮箱地址。", "Enter a valid email address."},
	"account.invalidCode":      {"验证码错误或已过期。请检查后重试，或重新发送。", "That code is incorrect or expired. Check it or request a new one."},
	"account.rate":             {"请求过于频繁，请稍后重试。", "Too many requests. Wait a moment and try again."},
	"account.emailUnavailable": {"验证码邮件暂时未能发送，请稍后重试。", "We couldn't send the email right now. Try again shortly."},
	"account.network":          {"暂时无法连接，请检查网络后重试。", "Couldn’t connect. Check your connection and try again."},
	"account.keychain":         {"无法保存或读取登录状态。请解锁 macOS 钥匙串后重试。", "Couldn’t access your session. Unlock the macOS Keychain and try again."},
	"account.cacheClear":       {"已退出登录，但账户缓存清理失败。重新打开 DiDa 后重试。", "Signed out, but the account cache couldn't be cleared. Reopen DiDa and try again."},
	"account.configError":      {"账户服务配置有误。请更新 DiDa 后重试。", "The account service is misconfigured. Update DiDa and try again."},
	"account.offline":          {"暂时无法恢复登录状态", "Couldn’t restore your session"},
	"account.offlineBody":      {"连接网络后重试。你的待办仍保存在本机。", "Connect to the internet and try again. Your tasks are saved on this Mac."},
	"account.retry":            {"重新检查", "Check again"},
	"account.section":          {"账户", "Account"},
	"account.freeTag":          {"Free", "Free"},
	"account.cachedSession":    {"已使用本机保存的登录状态；联网后会自动刷新。", "Using your saved session. It will refresh when you're online."},
	"account.signout":          {"退出登录", "Sign out"},
	"account.switch":           {"切换账户", "Switch account"},
	"account.sessionExpired":   {"登录已过期，请重新登录。", "Your session expired. Sign in again."},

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

	"settings":       {"设置", "Settings"},
	"settings.open":  {"设置（⌘,）", "Settings (⌘,)"},
	"back":           {"返回", "Back"},
	"sec.display":    {"显示", "Display"},
	"sec.look":       {"外观", "Appearance"},
	"sec.general":    {"通用", "General"},
	"language":       {"语言", "Language"},
	"accent":         {"主题色", "Accent color"},
	"glass":          {"玻璃质感", "Glass"},
	"glass.frosted":  {"磨砂", "Frosted"},
	"glass.clear":    {"通透", "Clear"},
	"transparency":   {"背景透明度", "Transparency"},
	"scale":          {"界面大小", "Interface size"},
	"scale.compact":  {"紧凑", "Compact"},
	"scale.default":  {"标准", "Default"},
	"scale.large":    {"宽松", "Large"},
	"login":          {"开机启动", "Open at login"},
	"shortcut":       {"全局快捷键", "Global shortcut"},
	"shortcut.none":  {"不使用", "None"},
	"shortcut.taken": {"快捷键 %s 已被占用，请换一个", "%s is taken by another app. Choose another."},
	"data.broken":    {"数据文件已损坏，已备份为 %s", "The data file was damaged and was kept as %s"},
	"accent.blue":    {"蓝", "Blue"},
	"accent.purple":  {"紫", "Purple"},
	"accent.teal":    {"青", "Teal"},
	"accent.orange":  {"橙", "Orange"},
	"accent.red":     {"红", "Red"},
	"accent.pink":    {"粉", "Pink"},
	"accent.amber":   {"琥珀", "Amber"},
	"accent.default": {"默认", "Default"},
	"tray.toggle":    {"显示 / 隐藏 DiDa", "Show / Hide DiDa"},
	"tray.add":       {"添加待办", "Add Task"},
	"tray.settings":  {"设置…", "Settings…"},
	"tray.quit":      {"退出 DiDa", "Quit DiDa"},
	"title.toClock":  {"点击显示日期", "Click to show the date"},
	"title.toLogo":   {"点击显示 DiDa", "Click to show DiDa"},
	"desk":           {"固定在桌面", "Pin to desktop"},
	"desk.on":        {"已固定在桌面，像小组件一样（⇧⌘P）", "Pinned to the desktop, as a widget (⇧⌘P)"},
	"desk.off":       {"固定在桌面（⇧⌘P）", "Pin to the desktop (⇧⌘P)"},
	"desk.hint":      {"像 macOS 桌面小组件：位于所有窗口下方，切换桌面、显示桌面和隐藏应用时都保持在原位", "As a macOS desktop widget: below every window, staying put through Spaces, Show Desktop and Hide"},
	"theme.toDark":   {"切换到深色", "Switch to dark"},
	"theme.toLight":  {"切换到浅色", "Switch to light"},
	"menu.settings":  {"设置…", "Settings…"},
	"menu.about":     {"关于 DiDa", "About DiDa"},
	"menu.hide":      {"隐藏 DiDa", "Hide DiDa"},
	"menu.view":      {"显示", "View"},
	"menu.window":    {"窗口", "Window"},
	"float.shrink":   {"缩小为悬浮球（⌘M）", "Shrink to a floater (⌘M)"},
	"float.open":     {"打开 DiDa", "Open DiDa"},
	"float.tip":      {"点击展开，拖动移动", "Click to open, drag to move"},
	"tray.shrink":    {"缩小为悬浮球", "Shrink to Floater"},
	"dim.away":       {"离开时化为液态玻璃", "Liquid glass when away"},
	"dim.level":      {"内容保留", "Keep showing"},
	"dim.hint":       {"鼠标离开后，背景化为通透的液态玻璃，只留下待办", "When the pointer leaves, the pane turns to clear liquid glass around the tasks"},
	"demo.work":      {"工作", "Work"},
	"demo.life":      {"生活", "Life"},
	"demo.welcome":   {"欢迎使用 DiDa", "Welcome to DiDa"},
	"demo.sub1":      {"子任务全部完成，父任务会自动勾选", "Finish every subtask to check off its task"},
	"demo.sub2":      {"右键任务可以添加子任务", "Right-click a task to add subtasks"},
	"demo.swipe":     {"向左滑动任务，可以暂缓或取消", "Swipe a task left to put it off or cancel it"},
	"demo.handle":    {"点击或上拉底部把手，添加待办", "Click or pull up the handle below to add a task"},
	"demo.settings":  {"右上角齿轮可以换主题色和语言", "The gear at the top right changes colors and language"},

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
