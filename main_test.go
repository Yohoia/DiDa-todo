package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fakeClock drives the app's time and timers in tests.
type fakeClock struct {
	now    time.Time
	timers []fakeTimer
}

type fakeTimer struct {
	at time.Time
	fn func()
}

func (f *fakeClock) advance(d time.Duration) {
	f.now = f.now.Add(d)
	for {
		fired := false
		for i, t := range f.timers {
			if !t.at.After(f.now) {
				f.timers = append(f.timers[:i], f.timers[i+1:]...)
				t.fn()
				fired = true
				break
			}
		}
		if !fired {
			return
		}
	}
}

func testApp(t *testing.T) (*app, *fakeClock, *ui.Tester) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 11, 11, 9, 0, 0, 0, time.UTC)}
	work := &Group{ID: "work", Name: "工作"}
	life := &Group{ID: "life", Name: "生活"}
	d := &Data{
		Version:  1,
		Groups:   []*Group{work, life},
		Settings: defaultSettings(),
		Tasks: []*Task{
			{ID: "ship", Title: "进黑洞前校准飞船", GroupID: "work", Status: StatusTodo, Subtasks: []*Subtask{
				{ID: "fuel", Title: "核对燃料余量"},
				{ID: "dock", Title: "确认对接角度"},
			}},
			{ID: "send", Title: "把数据传回地球", GroupID: "work", Status: StatusTodo},
			{ID: "home", Title: "回去见墨菲", GroupID: "life", Status: StatusTodo},
		},
	}
	a := newApp(d, nil) // nothing on disk

	a.now = func() time.Time { return clock.now }
	a.schedule = func(d time.Duration, fn func()) {
		clock.timers = append(clock.timers, fakeTimer{clock.now.Add(d), fn})
	}
	tt := ui.NewTester(a.view, windowW, windowH)
	return a, clock, tt
}

func TestShowsTasksByGroup(t *testing.T) {
	_, _, tt := testApp(t)
	for _, s := range []string{"DiDa", "待办", "暂缓", "已完成", "已取消", "工作", "生活",
		"进黑洞前校准飞船", "核对燃料余量", "0/2", "把数据传回地球", "回去见墨菲"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
}

func TestSubtasksCheckTheirTask(t *testing.T) {
	a, _, _ := testApp(t)
	ship := a.data.task("ship")
	now := time.Now()

	ship.setSubDone(ship.Subtasks[0], true, now)
	if ship.Done {
		t.Fatal("task checked with one of two subtasks done")
	}
	ship.setSubDone(ship.Subtasks[1], true, now)
	if !ship.Done {
		t.Fatal("task not checked with every subtask done")
	}
	ship.setSubDone(ship.Subtasks[0], false, now)
	if ship.Done {
		t.Fatal("task still checked after a subtask was unchecked")
	}

	ship.setDone(true, now)
	for _, s := range ship.Subtasks {
		if !s.Done {
			t.Fatalf("subtask %q not checked with its task", s.Title)
		}
	}
	ship.setDone(false, now)
	if ship.doneCount() != 0 {
		t.Fatal("subtasks still checked after unchecking the task")
	}
}

func TestCheckedTaskMovesToDoneAfterDelay(t *testing.T) {
	a, clock, tt := testApp(t)
	send := a.data.task("send")

	a.toggleTask(send)
	tt.Frame()
	if send.Status != StatusTodo || !tt.HasText("把数据传回地球") {
		t.Fatal("a checked task should stay in 待办 for a while")
	}

	clock.advance(pendingDelay + 100*time.Millisecond)
	tt.Frame()
	if send.Status != StatusDone {
		t.Fatalf("status %q after the delay, want done", send.Status)
	}

	// Unchecked in 已完成, it goes back to 待办 after the same delay.
	a.setTab(2)
	tt.Frame()
	if !tt.HasText("把数据传回地球") {
		t.Fatalf("已完成 lacks the task: %q", tt.Texts())
	}
	a.toggleTask(send)
	clock.advance(pendingDelay + 100*time.Millisecond)
	if send.Status != StatusTodo {
		t.Fatalf("status %q after unchecking in 已完成, want todo", send.Status)
	}
}

func TestRecheckingCancelsTheMove(t *testing.T) {
	a, clock, _ := testApp(t)
	send := a.data.task("send")
	a.toggleTask(send)
	clock.advance(time.Second)
	a.toggleTask(send) // changed their mind
	clock.advance(pendingDelay * 2)
	if send.Status != StatusTodo || send.Done {
		t.Fatalf("status %q done %v, want it left in todo", send.Status, send.Done)
	}
}

func TestClickingCheckbox(t *testing.T) {
	a, _, tt := testApp(t)
	r, ok := tt.Find("回去见墨菲")
	if !ok {
		t.Fatal("task not shown")
	}
	// The check box is left of the title.
	tt.ClickAt(r.X-18, r.Y+r.H/2)
	tt.Frame()
	if !a.data.task("home").Done {
		t.Fatal("clicking the check box did not check the task")
	}
	if len(a.bursts) == 0 {
		t.Fatal("checking a task should burst")
	}
}

func TestSwipeActionsMoveTask(t *testing.T) {
	a, _, tt := testApp(t)
	home := a.data.task("home")
	// Swiped open, the row shows its actions.
	*a.swipeOffset(home.ID) = ui.Point{X: -2 * swipeActionW}
	tt.Frame()
	tt.Advance(time.Second) // it springs open
	tt.Frame()
	if !tt.HasText("暂缓") || !tt.HasText("取消") {
		t.Fatalf("swipe actions not shown: %q", tt.Texts())
	}
	r, ok := tt.Find("取消")
	if !ok {
		t.Fatal("no 取消 action")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if home.Status != StatusCanceled {
		t.Fatalf("status %q after 取消, want canceled", home.Status)
	}
	if tt.HasText("回去见墨菲") {
		t.Fatal("canceled task still shows in 待办")
	}
}

func TestTrackpadSwipeOpensRow(t *testing.T) {
	a, clock, tt := testApp(t)
	r, _ := tt.Find("回去见墨菲")
	for range 6 {
		tt.Scroll(r.X+20, r.Y+r.H/2, 30, 0)
	}
	tt.Frame()
	clock.advance(time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	if got := a.swipes["home"].X; got != -2*swipeActionW {
		t.Fatalf("offset %v after a long swipe, want %v", got, -2*swipeActionW)
	}
}

func TestComposerAddsTask(t *testing.T) {
	a, _, tt := testApp(t)
	if tt.HasText("添加待办，回车保存") {
		t.Fatal("composer open at start")
	}
	if err := tt.Click("添加待办"); err != nil { // the handle
		t.Fatal(err)
	}
	tt.Frame()
	if !a.composerOpen {
		t.Fatal("clicking the handle did not open the composer")
	}
	a.composerGroup = "life"
	tt.Type("告诉她爸爸回来")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	var added *Task
	for _, task := range a.data.Tasks {
		if task.Title == "告诉她爸爸回来" {
			added = task
		}
	}
	if added == nil || added.GroupID != "life" || added.Status != StatusTodo {
		t.Fatalf("task not added to 生活: %+v", added)
	}
	if a.draft != "" {
		t.Fatal("draft not cleared")
	}
}

func TestComposerAddsSubtask(t *testing.T) {
	a, _, tt := testApp(t)
	send := a.data.task("send")
	a.toggleTask(send) // done tasks take a new step as not done
	a.openComposer(send.ID)
	tt.Frame()
	tt.Type("压缩数据包")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(send.Subtasks) != 1 || send.Subtasks[0].Title != "压缩数据包" {
		t.Fatalf("subtasks %+v", send.Subtasks)
	}
	if send.Done {
		t.Fatal("a task with an unchecked subtask should not stay checked")
	}
}

func TestGroupsCanBeAddedAndRenamed(t *testing.T) {
	a, _, tt := testApp(t)
	if tt.HasText("新建分组") {
		t.Fatal("the to-do list should have no 新建分组 button")
	}
	if err := tt.RightClick("生活"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("新建分组"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if len(a.data.Groups) != 3 {
		t.Fatalf("%d groups, want 3", len(a.data.Groups))
	}
	g := a.data.Groups[2]
	if a.edit.key != "g:"+g.ID {
		t.Fatal("a new group should start renaming")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("学习")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if g.Name != "学习" {
		t.Fatalf("group named %q, want 学习", g.Name)
	}
	if !tt.HasText("学习") {
		t.Fatalf("renamed group not shown: %q", tt.Texts())
	}
}

func TestCollapsingGroupHidesTasks(t *testing.T) {
	_, _, tt := testApp(t)
	if err := tt.Click("生活"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText("回去见墨菲") {
		t.Fatal("collapsed group still shows its tasks")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dida.json")
	st := newStore(path, langZh)
	d := defaultData(langZh)
	d.Tasks[0].Done = true // checked, still waiting in 待办 as it quit
	st.flush(d)

	got, err := newStore(path, langZh).load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Groups) != 2 || len(got.Tasks) != len(d.Tasks) {
		t.Fatalf("loaded %d groups, %d tasks", len(got.Groups), len(got.Tasks))
	}
	if got.Tasks[0].Status != StatusDone {
		t.Fatal("a task checked before quitting should load in 已完成")
	}
}

func TestSettingsPage(t *testing.T) {
	a, _, tt := testApp(t)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.page != pageSettings {
		t.Fatal("the gear did not open the settings")
	}
	for _, s := range []string{"标题栏", "语言", "主题色", "背景透明度", "外观", "开机启动", "全局快捷键"} {
		if !tt.HasText(s) {
			t.Errorf("settings lack %q: %q", s, tt.Texts())
		}
	}
	if tt.HasText("回去见墨菲") {
		t.Fatal("the list still shows behind the settings")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Frame()
	if a.page != pageList || !tt.HasText("回去见墨菲") {
		t.Fatal("Escape did not go back to the list")
	}
}

func TestSwitchingLanguage(t *testing.T) {
	a, _, tt := testApp(t)
	a.page = pageSettings
	tt.Frame()
	tt.Advance(time.Second) // the page slides in
	tt.Frame()
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.data.Settings.Language != langEn {
		t.Fatalf("language %q, want en", a.data.Settings.Language)
	}
	if !tt.HasText("Settings") || !tt.HasText("Accent color") {
		t.Fatalf("settings not in English: %q", tt.Texts())
	}
	a.page = pageList
	tt.Frame()
	tt.Advance(time.Second) // the settings slide out
	tt.Frame()
	tt.Advance(time.Second) // then the list slides in
	tt.Frame()
	for _, s := range []string{"To-do", "Later", "Done", "Canceled"} {
		if !tt.HasText(s) {
			t.Errorf("tabs lack %q: %q", s, tt.Texts())
		}
	}
}

func TestChoosingAccent(t *testing.T) {
	a, _, tt := testApp(t)
	a.page = pageSettings
	tt.Frame()
	tt.Advance(time.Second) // the page slides in
	tt.Frame()
	if err := tt.Click("紫"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.data.Settings.Accent != "purple" {
		t.Fatalf("accent %q, want purple", a.data.Settings.Accent)
	}
	if a.pal.accent != accentByName("purple").light {
		t.Fatal("the palette did not take the accent")
	}
}

func TestTitleShowsClock(t *testing.T) {
	a, _, tt := testApp(t)
	a.data.Settings.Title = "clock"
	tt.Frame()
	if !tt.HasText("11月11日，星期三") {
		t.Fatalf("title bar lacks the date: %q", tt.Texts())
	}
	if tt.HasText("DiDa") {
		t.Fatal("the logo still shows")
	}
	a.data.Settings.Language = langEn
	tt.Frame()
	if !tt.HasText("November 11, Wednesday") {
		t.Fatalf("English date missing: %q", tt.Texts())
	}
}

func TestTransparencySlider(t *testing.T) {
	a, _, tt := testApp(t)
	a.page = pageSettings
	tt.Frame()
	tt.Advance(time.Second) // the page slides in
	tt.Frame()
	if _, ok := tt.Find("背景透明度"); !ok {
		t.Fatal("no transparency setting")
	}
	before := a.pal.tint.A
	a.data.Settings.Transparency = 0.2
	tt.Frame()
	if a.pal.tint.A <= before {
		t.Fatalf("less transparency should thicken the veil: %d -> %d", before, a.pal.tint.A)
	}
}

func TestOldSettingsGetDefaults(t *testing.T) {
	d := &Data{Groups: []*Group{{ID: "g", Name: "工作"}}, Settings: &Settings{AlwaysOnTop: true, Shortcut: "Alt+Space"}}
	d.normalize()
	s := d.Settings
	if s.Title != "logo" || s.Language != langZh || s.Accent != defaultAccent || s.Transparency != 0.6 || s.Scale != "compact" {
		t.Fatalf("defaults not filled: %+v", s)
	}
}

func TestDefaultAccent(t *testing.T) {
	a, _, tt := testApp(t)
	a.data.Settings.Accent = "purple"
	a.page = pageSettings
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("默认"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.data.Settings.Accent != defaultAccent {
		t.Fatalf("accent %q, want the default back", a.data.Settings.Accent)
	}
	if tintCSS(accentByName(defaultAccent)) != "" {
		t.Fatal("the default should not tint the glass")
	}
	// Settings saved before the default had its name keep working.
	s := &Settings{Accent: "graphite"}
	s.fill()
	if s.Accent != defaultAccent {
		t.Fatalf("graphite became %q, want default", s.Accent)
	}
}
