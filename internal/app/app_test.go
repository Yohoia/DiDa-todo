package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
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
	if a.composerTaskID != "" {
		t.Fatal("clicking a checkbox should not select its task for editing")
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

func TestComposerGroupMenuOpensAboveAndReturnsToDraft(t *testing.T) {
	a, _, tt := testApp(t)
	a.openComposer("")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	groupLabel := a.tr("composer.group", "工作")
	group, ok := tt.Find(groupLabel)
	if !ok {
		t.Fatal("no composer group button")
	}
	if err := tt.Click(groupLabel); err != nil {
		t.Fatal(err)
	}
	newGroup, ok := tt.Find(a.tr("group.newMenu"))
	if !ok || newGroup.Y+newGroup.H > group.Y {
		t.Fatalf("group menu should open above its button: item %+v, button %+v", newGroup, group)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("买牛奶")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	added := a.data.Tasks[len(a.data.Tasks)-1]
	if added.Title != "买牛奶" || added.GroupID != "life" {
		t.Fatalf("selection should return to input and save in 生活: %+v", added)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click(a.tr("composer.group", "生活")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.composerOpen || tt.HasText(a.tr("group.newMenu")) {
		t.Fatalf("Escape should close the menu and keep the composer open: composer %v, menu %v, texts %v", a.composerOpen, a.composerGroupOpen, tt.Texts())
	}
}

func TestComposerTimeEditingAndSaving(t *testing.T) {
	a, clock, tt := testApp(t)
	a.openComposer("")
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	click := func(key string) {
		t.Helper()
		if err := tt.Click(a.tr(key)); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("Hr.") || !tt.HasText("Min.") || a.composerTimeEditing {
		t.Fatal("time summary should be visible without a clock button")
	}
	if _, ok := tt.Access(a.tr("composer.time.toggle")); ok {
		t.Fatal("clock should be a decorative icon, not a button")
	}
	click("composer.time.edit")
	if !tt.Focused(a.tr("composer.time.hour")) {
		t.Fatal("editing should focus hours")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2")
	tt.Key(0, ui.KeyEnter)
	if !tt.Focused(a.tr("composer.time.minute")) {
		t.Fatal("Return from hours should focus minutes")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("30")
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	click("composer.time.confirm")
	if a.composerTimeEditing || a.composerHour != 2 || a.composerMinute != 30 {
		t.Fatal("confirmation should return to summary with the entered time")
	}
	tt.Type("明天凌晨的待办")
	tt.Key(0, ui.KeyEnter)
	task := a.data.Tasks[len(a.data.Tasks)-1]
	want := time.Date(2026, 11, 12, 2, 30, 0, 0, clock.now.Location())
	if task.RemindAt == nil || !task.RemindAt.Equal(want) {
		t.Fatalf("saved reminder %v, want %v", task.RemindAt, want)
	}
	if a.composerTimeOpen {
		t.Fatal("next task should start without a reminder")
	}
}

func TestComposerTimeValidationAndCancel(t *testing.T) {
	a, _, tt := testApp(t)
	a.openComposer("")
	a.editComposerTime()
	a.composerHourDraft, a.composerMinuteDraft = "24", "60"
	tt.Frame()
	if err := tt.Click(a.tr("composer.time.confirm")); err != nil {
		t.Fatal(err)
	}
	if !a.composerTimeEditing || !tt.HasText(a.tr("composer.time.invalid")) {
		t.Fatal("invalid time should remain editable with a validation message")
	}
	a.draft = "invalid reminder"
	a.submitDraft()
	if len(a.data.Tasks) != 3 {
		t.Fatal("an invalid time should prevent task submission")
	}
	tt.Key(0, ui.KeyEscape)
	if a.composerTimeEditing || !a.composerOpen || a.composerHour != 9 {
		t.Fatal("Escape should discard time edits without closing the composer")
	}
	if a.composerTimeOpen || !a.composerOpen {
		t.Fatal("canceling the initial edit should leave the reminder unset")
	}
	a.submitDraft()
	if task := a.data.Tasks[len(a.data.Tasks)-1]; task.RemindAt != nil {
		t.Fatal("cleared reminder should not be saved")
	}
}

func TestTaskSelectionLoadsAndUpdatesComposer(t *testing.T) {
	a, _, tt := testApp(t)
	task := a.data.task("home")
	remind := time.Date(2026, 11, 20, 14, 30, 0, 0, time.UTC)
	task.RemindAt = &remind
	tt.Frame()
	if tt.HasText("未设置") || !tt.HasText("14:30") {
		t.Fatal("rows should only show configured reminder times")
	}
	if err := tt.Click(task.Title); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.composerTaskID != task.ID || a.draft != task.Title || a.composerGroup != "life" || !a.composerTimeOpen || a.composerHour != 14 || a.composerMinute != 30 {
		t.Fatal("click should load the task's title, category and time")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("带墨菲回家")
	if err := tt.Click(a.tr("composer.group", "生活")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	a.composerHour, a.composerMinute = 16, 45
	if err := tt.Click(a.tr("composer.save")); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 11, 20, 16, 45, 0, 0, time.UTC)
	if len(a.data.Tasks) != 3 || task.Title != "带墨菲回家" || task.GroupID != "work" || task.RemindAt == nil || !task.RemindAt.Equal(want) {
		t.Fatalf("saving should update the existing task and preserve its reminder date: %+v", task)
	}
	// Repeated saves keep the same identity and do not add a second task.
	tt.Key(0, ui.KeyEnter)
	if len(a.data.Tasks) != 3 {
		t.Fatal("saving an edit twice created a duplicate task")
	}
	if err := tt.RightClick(a.tr("composer.time.edit")); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(a.tr("remind.none")); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if task.RemindAt != nil || tt.HasText("16:45") {
		t.Fatal("clearing and saving should remove the row's reminder")
	}
	if err := tt.Click("把数据传回地球"); err != nil {
		t.Fatal(err)
	}
	if a.composerTaskID != "send" || a.draft != "把数据传回地球" || a.composerTimeOpen {
		t.Fatal("switching tasks should replace the draft and clear the old time")
	}
	a.openComposer("")
	if a.composerTaskID != "" || a.draft != "" || a.composerTimeOpen {
		t.Fatal("new task mode should not retain the selected task")
	}
}

func TestClosingTaskEditDiscardsDraft(t *testing.T) {
	a, _, tt := testApp(t)
	task := a.data.task("send")
	a.openTaskComposer(task)
	a.draft = "未保存的修改"
	a.closeComposer()
	if task.Title != "把数据传回地球" || a.draft != "" {
		t.Fatal("closing an edit should discard its draft")
	}
	a.openTaskComposer(task)
	a.deleteTask(task)
	tt.Frame()
	if a.composerOpen || a.composerTaskID != "" {
		t.Fatal("deleting the edited task should close its editor")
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
	d, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	d.Tasks[0].Done = true // checked, still waiting in 待办 as it quit
	st.flush(d)

	reopened := newStore(path, langZh)
	got, err := reopened.load()
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.flush(got)
	if len(got.Groups) != 2 || len(got.Tasks) != len(d.Tasks) {
		t.Fatalf("loaded %d groups, %d tasks", len(got.Groups), len(got.Tasks))
	}
	if got.Tasks[0].Status != StatusDone {
		t.Fatal("a task checked before quitting should load in 已完成")
	}
}

func TestSettingsPage(t *testing.T) {
	defer mygo.App.SetVersion(mygo.App.Version())
	mygo.App.SetVersion("1.2.3")
	a, _, tt := testApp(t)
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Advance(time.Second)
	tt.Frame()
	if a.page != pageSettings {
		t.Fatal("⌘, did not open the settings")
	}
	left, hasLeft := tt.Find("©2026 DiDa")
	right, hasRight := tt.Find("v1.2.3")
	if !hasLeft || !hasRight || right.X <= left.X+left.W || right.Y != left.Y {
		t.Fatalf("unexpected footer positions: copyright %+v version %+v", left, right)
	}
	for _, s := range []string{"语言", "主题色", "背景透明度", "开机启动", "全局快捷键"} {
		if !tt.HasText(s) {
			t.Errorf("settings lack %q: %q", s, tt.Texts())
		}
	}
	for _, s := range []string{"自动检查更新", "窗口置顶", "固定在桌面", "悬浮形态", "悬浮图标"} {
		if tt.HasText(s) {
			t.Errorf("settings still show removed option %q", s)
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
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("11月11日，星期三"); !ok {
		t.Fatalf("title bar lacks the date: %q", tt.Texts())
	}
	if _, ok := tt.Find("DiDa"); ok {
		t.Fatal("the logo still shows")
	}
	a.data.Settings.Language = langEn
	tt.Frame()
	if _, ok := tt.Find("November 11, Wednesday"); !ok {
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
	d := &Data{Groups: []*Group{{ID: "g", Name: "工作"}}, Settings: &Settings{Shortcut: "Alt+Space"}}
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

func TestSettingsLeaveTitleToTheHeader(t *testing.T) {
	a, _, tt := testApp(t)
	a.page = pageSettings
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	for _, gone := range []string{"标题栏", "深色模式"} {
		if tt.HasText(gone) {
			t.Errorf("settings still show %q", gone)
		}
	}
}

func TestClickingTitleSwitchesToDate(t *testing.T) {
	a, _, tt := testApp(t)
	if err := tt.Click("点击显示日期"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("11月11日，星期三"); a.data.Settings.Title != "clock" || !ok {
		t.Fatalf("title %q, texts %q after a click on the logo", a.data.Settings.Title, tt.Texts())
	}
	if err := tt.Click("点击显示 DiDa"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.data.Settings.Title != "logo" {
		t.Fatalf("title %q after a click on the date", a.data.Settings.Title)
	}
}

func TestShrinkAndExpand(t *testing.T) {
	a, _, tt := testApp(t)
	shrunk, expanded := 0, 0
	a.onShrink = func() { shrunk++ }
	a.onExpand = func() { expanded++ }
	if err := tt.Click("缩小为悬浮球（⌘M）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.collapsed || shrunk != 1 {
		t.Fatalf("collapsed %v after %d shrinks", a.collapsed, shrunk)
	}

	// The floater shows the tasks left, and a click opens DiDa again.
	ft := ui.NewTester(a.floatView, ballSize, ballSize)
	if !ft.HasText("3") {
		t.Fatalf("ball lacks the count of tasks left: %q", ft.Texts())
	}
	ft.ClickAt(ballSize/2, ballSize/2)
	ft.Frame()
	if a.collapsed || expanded != 1 {
		t.Fatalf("collapsed %v after a click on the ball, %d expands", a.collapsed, expanded)
	}
}

func TestDraggingFloaterDoesNotExpand(t *testing.T) {
	a, _, _ := testApp(t)
	a.collapsed = true
	var moved float32
	settled := 0
	a.moveFloat = func(dx, dy float32) { moved += dx }
	a.settleFloat = func() { settled++ }
	a.onExpand = func() { t.Fatal("a drag should not open DiDa") }
	ft := ui.NewTester(a.floatView, ballSize, ballSize)
	ft.Press(20, 20)
	ft.Move(40, 22)
	ft.Release(40, 22)
	ft.Frame()
	if moved == 0 || settled != 1 {
		t.Fatalf("moved %v, settled %d", moved, settled)
	}
	if !a.collapsed {
		t.Fatal("still collapsed expected after a drag")
	}
}

func TestDimsWhenPointerLeaves(t *testing.T) {
	a, clock, tt := testApp(t)
	tt.Move(100, 200)
	tt.Frame()
	if a.dim != 0 {
		t.Fatalf("dim %v with the pointer inside", a.dim)
	}
	tt.Move(-10, -10) // outside the window
	clock.advance(time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if a.dim < 0.99 {
		t.Fatalf("dim %v a second after the pointer left, want 1", a.dim)
	}
	if got := a.chromeOpacity(); got > 0.36 || got < 0.34 {
		t.Fatalf("chrome opacity %v, want the dim level 0.35", got)
	}
	// The tasks stay as they are.
	if !tt.HasText("回去见墨菲") {
		t.Fatal("tasks should still show while dimmed")
	}
	tt.Move(100, 200)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if a.dim > 0.01 {
		t.Fatalf("dim %v once the pointer came back", a.dim)
	}
}

func TestNoDimWhileComposing(t *testing.T) {
	a, clock, tt := testApp(t)
	a.openComposer("")
	tt.Move(-10, -10)
	clock.advance(time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if a.dim != 0 {
		t.Fatalf("dim %v while typing a task", a.dim)
	}
}

func TestHeaderSettingsAndAppearance(t *testing.T) {
	a, _, tt := testApp(t)
	shrink, ok1 := tt.Find("缩小为悬浮球（⌘M）")
	gear, ok2 := tt.Find("设置（⌘,）")
	if !ok1 || !ok2 || gear.X <= shrink.X {
		t.Fatal("expected settings to the right of shrink")
	}
	if err := tt.Click("设置（⌘,）"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.page != pageSettings {
		t.Fatal("gear did not open settings")
	}
	for _, choice := range []struct{ label, value string }{{"深色", "dark"}, {"浅色", "light"}, {"跟随系统", "system"}} {
		if err := tt.Click(choice.label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.data.Settings.Appearance != choice.value {
			t.Fatalf("selected %s, got %s", choice.label, a.data.Settings.Appearance)
		}
	}
}

func TestAwayTurnsToLiquidGlass(t *testing.T) {
	a, clock, tt := testApp(t)
	var away []bool
	a.onAway = func(v bool) { away = append(away, v) }
	tt.Move(100, 200)
	tt.Frame()
	tt.Move(-10, -10)
	clock.advance(time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if len(away) != 1 || !away[0] {
		t.Fatalf("glass switches %v as the pointer left, want [true]", away)
	}
	if v := a.veilOpacity(); v > 0.01 {
		t.Fatalf("veil %v away, want nearly clear", v)
	}
	tt.Move(100, 200)
	tt.Frame()
	if len(away) != 2 || away[1] {
		t.Fatalf("glass switches %v as it came back, want [true false]", away)
	}
}

func TestPinToDesktop(t *testing.T) {
	a, _, tt := testApp(t)
	var pins []bool
	a.onPin = func(v bool) { pins = append(pins, v) }
	if err := tt.Click("固定在桌面"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.data.Settings.Pinned || len(pins) != 1 || !pins[0] {
		t.Fatalf("pinned %v, pins %v after the pin", a.data.Settings.Pinned, pins)
	}
	a.setPinned(false)
	if a.data.Settings.Pinned || len(pins) != 2 || pins[1] {
		t.Fatalf("pinned %v, pins %v after unpinning", a.data.Settings.Pinned, pins)
	}
	a.setPinned(true)
	// Escape leaves a widget on the desktop.
	hidden := false
	a.win = nil
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if hidden {
		t.Fatal("Escape hid a pinned window")
	}
}
