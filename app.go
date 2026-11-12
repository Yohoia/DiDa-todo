package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app is DiDa's state. The view reads and changes it on the main thread.
type app struct {
	data  *Data
	store *store

	win      *mygo.Window
	floatWin *mygo.Window
	tray     *mygo.Tray
	trayMenu *mygo.Menu
	quitting bool

	// now and schedule are the clock and timers, which tests replace.
	now      func() time.Time
	schedule func(d time.Duration, fn func())

	pal         palette
	m           metrics
	page        string
	tab         int
	lastTab     int
	openAtLogin bool

	// Swipes: the offset of each task's row, the time of the last trackpad
	// scroll that moved it, and the row last swiped, which closes the others.
	swipes     map[string]*ui.Point
	swipeAt    map[string]time.Time
	swipeOwner string

	composerOpen         bool
	composerGroup        string // the group new tasks go to
	composerParent       string // the task new subtasks go to, when adding one
	composerTaskID       string // the existing task being edited; empty adds a task
	composerGroupOpen    bool
	draft                string
	draftHandle          ui.Handle
	focusDraft           bool
	composerTimeOpen     bool
	composerTimeEditing  bool
	composerHour         int
	composerMinute       int
	composerHourDraft    string
	composerMinuteDraft  string
	composerTimeError    bool
	focusComposerHour    bool
	composerHourHandle   ui.Handle
	composerMinuteHandle ui.Handle

	// 搜索状态
	searchOpen   bool
	searchQuery  string
	searchHandle ui.Handle
	focusSearch  bool

	// 时间编辑器状态
	timeEditTaskID       string // 正在编辑时间的任务 ID
	timeEditHour         string // 编辑中的小时
	timeEditMinute       string // 编辑中的分钟
	timeEditOpen         bool   // 时间编辑面板是否打开
	timeEditHourHandle   ui.Handle
	timeEditMinuteHandle ui.Handle

	handleDY    float32
	handleMoved bool

	edit editState

	bursts    []*burst
	nextBurst uint64

	notice   string
	deferred []func()

	// onSettings applies the settings to the window, the tray and the
	// system, and onLogin opens DiDa at login or not; main sets them.
	onSettings func()
	onLogin    func(bool)
	onShortcut func(string)
	onPin      func(bool) // main pins the window to the desktop
	unpin      func()     // what frees the pinned window

	// The floater, and the hooks main gives it to show and move windows.
	collapsed    bool
	float        floatState
	onShrink     func()
	onExpand     func()
	onFloatStyle func()
	onQuit       func()
	moveFloat    func(dx, dy float32)
	settleFloat  func()

	// dim is how faded the window is as the pointer stays away, from 0 to
	// 1, and leftAt when the pointer left.
	dim       float32
	leftAt    time.Time
	awayGlass bool       // the window's glass is clear for the pointer away
	onAway    func(bool) // main switches the system's glass
	glass     string     // the glass the window has
	accent    string     // the theme color the window's glass is tinted with
	lang      string     // the language of the tray's menu
}

// editState is the title or group name being renamed in place.
type editState struct {
	key       string
	draft     string
	handle    ui.Handle
	requested bool
	focused   bool
	commit    func(string)
}

// The pages of the window.
const (
	pageList     = "list"
	pageSettings = "settings"
)

func newApp(d *Data, st *store) *app {
	a := &app{
		page:     pageList,
		data:     d,
		store:    st,
		now:      time.Now,
		schedule: func(time.Duration, func()) {},
		swipes:   map[string]*ui.Point{},
		swipeAt:  map[string]time.Time{},
	}
	if len(d.Groups) > 0 {
		a.composerGroup = d.Groups[0].ID
	}
	return a
}

func (a *app) save() {
	if a.store != nil {
		a.store.save(a.data)
	}
}

// later runs fn once the view is built, for changes to what it builds.
func (a *app) later(fn func()) { a.deferred = append(a.deferred, fn) }

// ---- tasks ----

func (a *app) toggleTask(t *Task) {
	t.setDone(!t.Done, a.now())
	a.afterToggle()
}

func (a *app) toggleSubtask(t *Task, s *Subtask) {
	t.setSubDone(s, !s.Done, a.now())
	a.afterToggle()
}

func (a *app) afterToggle() {
	a.save()
	if next, ok := a.data.nextDue(pendingDelay); ok {
		a.schedule(max(next.Sub(a.now()), 0)+20*time.Millisecond, a.promoteDue)
	}
}

// promoteDue moves the checked and unchecked tasks whose delay ran out.
func (a *app) promoteDue() {
	if a.data.settleDue(a.now(), pendingDelay) {
		a.save()
	}
	if next, ok := a.data.nextDue(pendingDelay); ok {
		a.schedule(max(next.Sub(a.now()), 0)+20*time.Millisecond, a.promoteDue)
	}
}

func (a *app) moveTask(t *Task, s Status) {
	t.moveTo(s)
	delete(a.swipes, t.ID)
	a.save()
}

func (a *app) moveToGroup(t *Task, g *Group) {
	t.GroupID = g.ID
	g.Collapsed = false
	a.save()
}

func (a *app) renameTask(t *Task, title string) {
	t.Title = title
	a.save()
}

func (a *app) renameSubtask(s *Subtask, title string) {
	s.Title = title
	a.save()
}

// deleteTask removes t, and returns what puts it back where it was.
func (a *app) deleteTask(t *Task) (undo func()) {
	i := slices.Index(a.data.Tasks, t)
	if i < 0 {
		return func() {}
	}
	a.data.Tasks = slices.Delete(a.data.Tasks, i, i+1)
	if a.composerTaskID == t.ID {
		a.closeComposer()
	}
	delete(a.swipes, t.ID)
	a.save()
	return func() {
		a.data.Tasks = slices.Insert(a.data.Tasks, min(i, len(a.data.Tasks)), t)
		a.save()
	}
}

func (a *app) deleteSubtask(t *Task, s *Subtask) (undo func()) {
	i := slices.Index(t.Subtasks, s)
	if i < 0 {
		return func() {}
	}
	t.Subtasks = slices.Delete(t.Subtasks, i, i+1)
	t.syncFromSubtasks(a.now())
	a.afterToggle()
	return func() {
		t.Subtasks = slices.Insert(t.Subtasks, min(i, len(t.Subtasks)), s)
		t.syncFromSubtasks(a.now())
		a.afterToggle()
	}
}

// ---- groups ----

// newGroup adds a group and starts renaming it.
func (a *app) newGroup() *Group {
	a.page = pageList
	g := &Group{ID: newID(), Name: a.tr("group.default")}
	a.data.Groups = append(a.data.Groups, g)
	a.setTab(0)
	a.save()
	a.startGroupEdit(g)
	return g
}

func (a *app) renameGroup(g *Group, name string) {
	g.Name = name
	a.save()
}

// deleteGroup removes g and its tasks, and returns what puts them back.
func (a *app) deleteGroup(g *Group) (undo func()) {
	gi := slices.Index(a.data.Groups, g)
	if gi < 0 {
		return func() {}
	}
	var removed []*Task
	a.data.Tasks = slices.DeleteFunc(a.data.Tasks, func(t *Task) bool {
		if t.GroupID == g.ID {
			removed = append(removed, t)
			return true
		}
		return false
	})
	a.data.Groups = slices.Delete(a.data.Groups, gi, gi+1)
	if a.composerTaskID != "" && a.data.task(a.composerTaskID) == nil {
		a.closeComposer()
	}
	if a.composerGroup == g.ID {
		a.composerGroup = ""
	}
	a.save()
	return func() {
		a.data.Groups = slices.Insert(a.data.Groups, min(gi, len(a.data.Groups)), g)
		a.data.Tasks = append(a.data.Tasks, removed...)
		a.save()
	}
}

// ---- composer ----

func (a *app) openComposer(parentID string) {
	if a.composerTaskID != "" {
		a.draft = ""
		a.resetComposerTime()
	}
	a.composerTaskID = ""
	a.composerGroupOpen = false
	if parentID != a.composerParent {
		a.resetComposerTime()
	}
	a.composerOpen = true
	a.composerParent = parentID
	a.focusDraft = true
}

func (a *app) openTaskComposer(t *Task) {
	if a.composerTaskID == t.ID && a.composerOpen {
		a.focusDraft = true
		return
	}
	if a.edit.key != "" {
		a.finishEdit(true)
	}
	a.resetComposerTime()
	a.composerOpen = true
	a.composerParent = ""
	a.composerTaskID = t.ID
	a.composerGroup = t.GroupID
	a.composerGroupOpen = false
	a.draft = t.Title
	if t.RemindAt != nil {
		a.composerTimeOpen = true
		a.composerHour, a.composerMinute = t.RemindAt.Hour(), t.RemindAt.Minute()
	}
	a.focusDraft = true
}

func (a *app) closeComposer() {
	if a.composerTaskID != "" {
		a.draft = ""
	}
	a.composerTaskID = ""
	a.composerGroupOpen = false
	a.composerOpen = false
	a.composerParent = ""
	a.resetComposerTime()
}

func (a *app) resetComposerTime() {
	a.composerTimeOpen = false
	a.composerTimeEditing = false
	a.composerTimeError = false
	a.focusComposerHour = false
}

func (a *app) editComposerTime() {
	if !a.composerTimeOpen {
		now := a.now()
		a.composerHour, a.composerMinute = now.Hour(), now.Minute()
	}
	a.composerHourDraft = strconv.Itoa(a.composerHour)
	a.composerMinuteDraft = strconv.Itoa(a.composerMinute)
	a.composerTimeEditing = true
	a.composerTimeError = false
	a.focusComposerHour = true
}

func (a *app) confirmComposerTime() bool {
	hour, errH := strconv.Atoi(a.composerHourDraft)
	minute, errM := strconv.Atoi(a.composerMinuteDraft)
	if errH != nil || errM != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		a.composerTimeError = true
		return false
	}
	a.composerHour, a.composerMinute = hour, minute
	a.composerTimeOpen = true
	a.composerTimeEditing = false
	a.composerTimeError = false
	a.focusDraft = true
	return true
}

// composerReminder preserves an existing reminder's date while its time is edited.
func (a *app) composerReminder(existing *time.Time) *time.Time {
	if !a.composerTimeOpen {
		return nil
	}
	base := a.now()
	if existing != nil {
		base = *existing
		if base.Hour() == a.composerHour && base.Minute() == a.composerMinute {
			remind := base
			return &remind
		}
	}
	remind := time.Date(base.Year(), base.Month(), base.Day(), a.composerHour, a.composerMinute, 0, 0, base.Location())
	if existing == nil && !remind.After(a.now()) {
		remind = remind.AddDate(0, 0, 1)
	}
	return &remind
}

// targetGroup is the group new tasks go to, made when there is none.
func (a *app) targetGroup() *Group {
	if g := a.data.group(a.composerGroup); g != nil {
		return g
	}
	if len(a.data.Groups) == 0 {
		g := &Group{ID: newID(), Name: a.tr("group.inbox")}
		a.data.Groups = append(a.data.Groups, g)
	}
	a.composerGroup = a.data.Groups[0].ID
	return a.data.Groups[0]
}

// submitDraft adds what was typed as a task, or as a subtask of the task
// being added to.
func (a *app) submitDraft() {
	title := strings.TrimSpace(a.draft)
	if title == "" {
		return
	}
	if a.composerTimeEditing && !a.confirmComposerTime() {
		return
	}
	if a.composerTaskID != "" {
		task := a.data.task(a.composerTaskID)
		if task == nil {
			a.closeComposer()
			return
		}
		task.Title = title
		task.GroupID = a.targetGroup().ID
		task.RemindAt = a.composerReminder(task.RemindAt)
		a.draft = title
		a.save()
		a.scheduleReminder(task)
		a.focusDraft = true
		return
	}
	now := a.now()
	if parent := a.data.task(a.composerParent); parent != nil {
		parent.Subtasks = append(parent.Subtasks, &Subtask{ID: newID(), Title: title})
		parent.Collapsed = false
		parent.syncFromSubtasks(now)
		a.draft = ""
		a.afterToggle()
		return
	}
	g := a.targetGroup()
	g.Collapsed = false
	task := &Task{
		ID: newID(), Title: title, GroupID: g.ID, Status: StatusTodo, CreatedAt: now,
	}
	task.RemindAt = a.composerReminder(nil)
	a.scheduleReminder(task)
	a.data.Tasks = append(a.data.Tasks, task)
	a.draft = ""
	a.resetComposerTime()
	a.setTab(0)
	a.save()
}

// ---- tabs, swipes, editing ----

func (a *app) setTab(i int) {
	a.tab = i
}

func (a *app) resetSwipes() {
	clear(a.swipes)
	clear(a.swipeAt)
	a.swipeOwner = ""
}

func (a *app) swipeOffset(id string) *ui.Point {
	p := a.swipes[id]
	if p == nil {
		p = &ui.Point{}
		a.swipes[id] = p
	}
	return p
}

func (a *app) startEdit(key, initial string, commit func(string)) {
	if a.edit.key != "" {
		a.finishEdit(true)
	}
	a.edit = editState{key: key, draft: initial, commit: commit}
}

func (a *app) finishEdit(keep bool) {
	e := a.edit
	a.edit = editState{}
	if keep && e.commit != nil {
		if v := strings.TrimSpace(e.draft); v != "" {
			e.commit(v)
		}
	}
}

func (a *app) startGroupEdit(g *Group) {
	a.startEdit("g:"+g.ID, g.Name, func(v string) { a.renameGroup(g, v) })
}

func (a *app) startTaskEdit(t *Task) {
	a.openTaskComposer(t)
}

func (a *app) startSubtaskEdit(t *Task, s *Subtask) {
	a.startEdit("s:"+t.ID+":"+s.ID, s.Title, func(v string) { a.renameSubtask(s, v) })
}

// ---- settings ----

// setPinned pins the window to the desktop as a widget, or frees it.
func (a *app) setPinned(v bool) {
	s := a.data.Settings
	if s.Pinned == v {
		return
	}
	s.Pinned = v
	if a.onPin != nil {
		a.onPin(v)
	}
	if a.onSettings != nil {
		a.syncTrayMenu()
	}
	a.save()
}

// applySettings makes the window and the tray follow the settings. The
// view follows them by itself.
func (a *app) applySettings() {
	if a.onSettings != nil {
		a.onSettings()
	}
}

func (a *app) setOpenAtLogin(v bool) {
	a.openAtLogin = v
	if a.onLogin != nil {
		a.onLogin(v)
	}
}

// setShortcut is the window's global shortcut; tests have no system to
// register it with.
func (a *app) setShortcut(acc string) {
	if a.onShortcut != nil {
		a.onShortcut(acc)
		return
	}
	a.data.Settings.Shortcut = acc
	a.save()
}

func (a *app) setAlwaysOnTop(v bool) {
	if v && a.data.Settings.Pinned {
		a.setPinned(false) // above the others is not on the desktop
	}
	a.data.Settings.AlwaysOnTop = v
	if a.win != nil {
		a.win.SetAlwaysOnTop(v)
	}
	if a.onSettings != nil {
		a.syncTrayMenu()
	}
	a.save()
}

// ---- 日期和提醒相关 ----

// setTaskDueDate 设置任务的截止日期
func (a *app) setTaskDueDate(t *Task, date *time.Time) {
	t.DueDate = date
	a.save()
	// 如果设置了截止日期但没有提醒，自动设置为当天9:00提醒
	if date != nil && t.RemindAt == nil {
		remind := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, date.Location())
		t.RemindAt = &remind
		a.scheduleReminder(t)
	}
}

// setTaskReminder 设置任务的提醒时间
func (a *app) setTaskReminder(t *Task, remindAt *time.Time) {
	t.RemindAt = remindAt
	a.save()
	if remindAt != nil {
		a.scheduleReminder(t)
	}
}

// scheduleReminder 安排任务的提醒通知
func (a *app) scheduleReminder(t *Task) {
	if t.RemindAt == nil || t.Done {
		return
	}
	now := a.now()
	if t.RemindAt.Before(now) {
		return // 提醒时间已过
	}
	delay := t.RemindAt.Sub(now)
	a.schedule(delay, func() {
		a.sendNotification(t)
	})
}

// sendNotification 发送系统通知
func (a *app) sendNotification(t *Task) {
	// TODO: 实现 macOS 原生通知
	// 这需要在 main.go 中通过 mygo 的通知 API 实现
}

// openTimeEditor opens the time editor for a task
func (a *app) openTimeEditor(taskID string) {
	a.timeEditTaskID = taskID
	a.timeEditOpen = true

	// Load current time if exists
	if t := a.data.task(taskID); t != nil && t.RemindAt != nil {
		a.timeEditHour = fmt.Sprintf("%d", t.RemindAt.Hour())
		a.timeEditMinute = fmt.Sprintf("%d", t.RemindAt.Minute())
	} else {
		now := a.now()
		a.timeEditHour = fmt.Sprintf("%d", now.Hour())
		a.timeEditMinute = fmt.Sprintf("%d", now.Minute())
	}
}

// closeTimeEditor closes the time editor
func (a *app) closeTimeEditor() {
	a.timeEditOpen = false
	a.timeEditTaskID = ""
}

// confirmTimeEdit saves the edited time
func (a *app) confirmTimeEdit() {
	if t := a.data.task(a.timeEditTaskID); t != nil {
		hour, errH := strconv.Atoi(a.timeEditHour)
		minute, errM := strconv.Atoi(a.timeEditMinute)

		// Validate
		if errH != nil || errM != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
			return
		}

		now := a.now()
		remind := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		a.setTaskReminder(t, &remind)
	}
	a.closeTimeEditor()
}
