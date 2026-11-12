package main

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// pendingDelay is how long a task checked (or unchecked) stays in its tab,
// struck through, before it moves to 已完成 (or back to 待办).
const pendingDelay = 3 * time.Second

// Status is the tab a task lives in.
type Status string

const (
	StatusTodo     Status = "todo"
	StatusPaused   Status = "paused"
	StatusDone     Status = "done"
	StatusCanceled Status = "canceled"
)

// The tabs, in the order the segmented control shows them.
var (
	tabStatuses = [4]Status{StatusTodo, StatusPaused, StatusDone, StatusCanceled}
	tabKeys     = [4]string{"tab.todo", "tab.paused", "tab.done", "tab.canceled"}
)

// Data is everything DiDa keeps on disk.
type Data struct {
	Version  int       `json:"version"`
	Groups   []*Group  `json:"groups"`
	Tasks    []*Task   `json:"tasks"`
	Settings *Settings `json:"settings"`
}

// Settings are the user's preferences.
type Settings struct {
	AlwaysOnTop bool `json:"alwaysOnTop"`
	// Pinned keeps the window on the desktop as a widget: under every
	// app, on every Space, where it was left, not moved or resized.
	Pinned bool `json:"pinned,omitempty"`
	// Shortcut is the global shortcut that shows and hides the window, as
	// an accelerator ("Alt+Space"); empty for none.
	Shortcut string `json:"shortcut"`
	// Title is what the title bar shows: "logo" or "clock".
	Title string `json:"title"`
	// Language is "zh" or "en".
	Language string `json:"language"`
	// Appearance is "system", "light" or "dark".
	Appearance string `json:"appearance"`
	// Accent is the name of the theme color (accents).
	Accent string `json:"accent"`
	// Glass is "frosted" or "clear".
	Glass string `json:"glass"`
	// Transparency is how much of what is behind the window shows through
	// the glass, from 0 (a nearly solid pane) to 1.
	Transparency float64 `json:"transparency"`
	// Scale is the size of the interface: "compact", "default" or "large".
	Scale string `json:"scale"`
	// Float is what DiDa shrinks to: "ball" or "icon".
	Float string `json:"float"`
	// FloatX and FloatY are where the floater was left, in screen
	// coordinates; both 0 until it was moved.
	FloatX int `json:"floatX,omitempty"`
	FloatY int `json:"floatY,omitempty"`
	// DimAway fades everything but the tasks while the pointer is away
	// from the window, to DimLevel of its opacity.
	DimAway  bool    `json:"dimAway"`
	DimLevel float64 `json:"dimLevel"`
	// dimSet tells an older file, which lacks DimAway, from one where it
	// was turned off.
	DimSet bool `json:"dimSet,omitempty"`
}

// fill sets what an older file lacks to its default.
func (s *Settings) fill() {
	d := defaultSettings()
	if s.Title == "" {
		s.Title = d.Title
	}
	if s.Language != langZh && s.Language != langEn {
		s.Language = d.Language
	}
	if s.Appearance == "" {
		s.Appearance = d.Appearance
	}
	if ac := accentByName(s.Accent); ac == nil {
		s.Accent = d.Accent
	} else {
		s.Accent = ac.name
	}
	if s.Glass != "clear" {
		s.Glass = "frosted"
	}
	if s.Transparency <= 0 || s.Transparency > 1 {
		s.Transparency = d.Transparency
	}
	if s.Scale == "" {
		s.Scale = d.Scale
	}
	if s.Float != floatIcon {
		s.Float = floatBall
	}
	if !s.DimSet {
		s.DimAway, s.DimSet = d.DimAway, true
	}
	if s.DimLevel < 0.1 || s.DimLevel > 0.9 {
		s.DimLevel = d.DimLevel
	}
}

// Group is a section of tasks, as 工作 or 生活.
type Group struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Collapsed bool   `json:"collapsed,omitempty"`
}

// Task is a to-do, with one level of subtasks.
type Task struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	GroupID   string     `json:"group"`
	Status    Status     `json:"status"`
	Done      bool       `json:"done"`
	ToggledAt time.Time  `json:"toggledAt,omitzero"`
	CreatedAt time.Time  `json:"createdAt"`
	Collapsed bool       `json:"collapsed,omitempty"`
	Subtasks  []*Subtask `json:"subtasks,omitempty"`
	// 阶段 1 新增字段
	DueDate  *time.Time `json:"dueDate,omitempty"`  // 截止日期（只到日期，不含时间）
	RemindAt *time.Time `json:"remindAt,omitempty"` // 提醒时间（日期+时间）
}

// Subtask is a step of a task.
type Subtask struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func newID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func defaultSettings() *Settings {
	return &Settings{
		AlwaysOnTop:  true,
		Shortcut:     "Alt+Space",
		Title:        "logo",
		Language:     langZh,
		Appearance:   "system",
		Accent:       defaultAccent,
		Glass:        "frosted",
		Transparency: 0.6,
		Scale:        "compact",
		Float:        floatBall,
		DimAway:      true,
		DimLevel:     0.35,
		DimSet:       true,
	}
}

// defaultData is what a first launch shows, in lang: two groups and a few
// tasks that explain themselves.
func defaultData(lang string) *Data {
	now := time.Now()
	t := func(key string) string { return tr(lang, key) }
	work := &Group{ID: newID(), Name: t("demo.work")}
	life := &Group{ID: newID(), Name: t("demo.life")}
	settings := defaultSettings()
	settings.Language = lang
	return &Data{
		Version:  1,
		Groups:   []*Group{work, life},
		Settings: settings,
		Tasks: []*Task{
			{ID: newID(), Title: t("demo.welcome"), GroupID: work.ID, Status: StatusTodo, CreatedAt: now, Subtasks: []*Subtask{
				{ID: newID(), Title: t("demo.sub1")},
				{ID: newID(), Title: t("demo.sub2")},
			}},
			{ID: newID(), Title: t("demo.swipe"), GroupID: work.ID, Status: StatusTodo, CreatedAt: now},
			{ID: newID(), Title: t("demo.settings"), GroupID: work.ID, Status: StatusTodo, CreatedAt: now},
			{ID: newID(), Title: t("demo.handle"), GroupID: life.ID, Status: StatusTodo, CreatedAt: now},
		},
	}
}

// normalize fills what an older or hand-edited file may lack, and settles
// tasks that were waiting to move when the app quit.
func (d *Data) normalize() {
	if d.Settings == nil {
		d.Settings = defaultSettings()
	}
	d.Settings.fill()
	if d.Version == 0 {
		d.Version = 1
	}
	groups := map[string]bool{}
	for _, g := range d.Groups {
		groups[g.ID] = true
	}
	tasks := d.Tasks[:0]
	for _, t := range d.Tasks {
		if t == nil || !groups[t.GroupID] {
			continue
		}
		if t.Status == "" {
			t.Status = StatusTodo
		}
		t.settle()
		tasks = append(tasks, t)
	}
	d.Tasks = tasks
}

func (d *Data) group(id string) *Group {
	for _, g := range d.Groups {
		if g.ID == id {
			return g
		}
	}
	return nil
}

func (d *Data) task(id string) *Task {
	for _, t := range d.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// tasksIn returns the tasks of a group shown in the tab of status s.
func (d *Data) tasksIn(groupID string, s Status) []*Task {
	var out []*Task
	for _, t := range d.Tasks {
		if t.GroupID == groupID && t.Status == s {
			out = append(out, t)
		}
	}
	return out
}

// leftToDo is how many tasks are left in 待办, not yet checked.
func (d *Data) leftToDo() int {
	n := 0
	for _, t := range d.Tasks {
		if t.Status == StatusTodo && !t.Done {
			n++
		}
	}
	return n
}

// progress is how many of the tasks in 待办 and 已完成 are done, of all of
// them, for the floater's ring.
func (d *Data) progress() (done, total int) {
	for _, t := range d.Tasks {
		switch {
		case t.Status == StatusDone || (t.Status == StatusTodo && t.Done):
			done++
			total++
		case t.Status == StatusTodo:
			total++
		}
	}
	return done, total
}

// settleDue moves the tasks whose delay ran out to the tab they belong in,
// and reports whether any moved.
func (d *Data) settleDue(now time.Time, delay time.Duration) bool {
	moved := false
	for _, t := range d.Tasks {
		if t.pending() && now.Sub(t.ToggledAt) >= delay {
			t.settle()
			moved = true
		}
	}
	return moved
}

// nextDue is when the next pending task moves, and false when none waits.
func (d *Data) nextDue(delay time.Duration) (time.Time, bool) {
	var next time.Time
	for _, t := range d.Tasks {
		if t.pending() {
			if at := t.ToggledAt.Add(delay); next.IsZero() || at.Before(next) {
				next = at
			}
		}
	}
	return next, !next.IsZero()
}

// pending reports whether the task was checked or unchecked and still
// shows in the tab it is leaving.
func (t *Task) pending() bool {
	return t.Done != (t.Status == StatusDone)
}

// settle moves the task to the tab its check mark says.
func (t *Task) settle() {
	switch {
	case t.Done:
		t.Status = StatusDone
	case t.Status == StatusDone:
		t.Status = StatusTodo
	}
}

func (t *Task) doneCount() int {
	n := 0
	for _, s := range t.Subtasks {
		if s.Done {
			n++
		}
	}
	return n
}

// setDone checks or unchecks the task, and all of its subtasks with it.
func (t *Task) setDone(v bool, now time.Time) {
	t.Done = v
	for _, s := range t.Subtasks {
		s.Done = v
	}
	t.ToggledAt = now
}

// setSubDone checks or unchecks a subtask, and checks the task when every
// subtask is done, or unchecks it when one no longer is.
func (t *Task) setSubDone(s *Subtask, v bool, now time.Time) {
	s.Done = v
	t.syncFromSubtasks(now)
}

func (t *Task) syncFromSubtasks(now time.Time) {
	if len(t.Subtasks) == 0 {
		return
	}
	all := t.doneCount() == len(t.Subtasks)
	if all != t.Done {
		t.Done = all
		t.ToggledAt = now
	}
}

// moveTo puts the task in the tab of s at once, as a swipe action does.
func (t *Task) moveTo(s Status) {
	switch {
	case s == StatusDone:
		t.setDone(true, time.Time{})
	case t.Done:
		// Leaving 已完成 unchecks it, as unchecking it there would.
		t.setDone(false, time.Time{})
	}
	t.Status = s
	t.ToggledAt = time.Time{}
}
