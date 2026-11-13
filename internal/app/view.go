package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	swipeActionW = 60 // the width of each action a swipe reveals
	swipeIdle    = 160 * time.Millisecond
)

var (
	rowMotion = ui.ElementTransition{
		Animation: &ui.Snappy,
		Enter:     &ui.Motion{Collapse: true},
		Exit:      &ui.Motion{Collapse: true},
	}
	composerMotion = ui.ElementTransition{
		Animation: &ui.Snappy,
		Enter:     &ui.Motion{Y: 18},
		Exit:      &ui.Motion{Y: 18},
	}
	composerTimeMotion = ui.ElementTransition{
		Duration: 220 * time.Millisecond,
		Enter:    &ui.Motion{X: 12, Collapse: true},
		Exit:     &ui.Motion{X: 12, Collapse: true},
	}
	pageMotion = ui.ElementTransition{
		Animation:  &ui.Snappy,
		Enter:      &ui.Motion{X: 24},
		Exit:       &ui.Motion{X: -24},
		AfterExits: true,
	}
)

// swipeAction is a button a task's row shows as it is swiped left.
type swipeAction struct {
	label string
	color ui.Color
	run   func(c *ui.Context)
}

func (a *app) view(c *ui.Context) {
	base := c.Theme()
	s := a.data.Settings
	ac := accentByName(s.Accent)
	a.pal = paletteFor(base.Dark, ac, s.Transparency)
	a.m = metricsFor(s.Scale)
	p := a.pal
	t := *base
	t.Accent = p.accent
	t.AccentText = p.accentText
	t.Focus = p.accent.Alpha(0.5)
	t.Selection = p.accent.Alpha(0.25)
	t.Text = p.text
	t.TextMuted = p.muted
	t.FontSize = a.m.task
	t.Font = textFamily
	c.SetTheme(&t)

	// While the pointer stays away, everything but the tasks fades, the
	// veil over the glass with it, so the list floats over the desktop.
	root := c.Root()
	if a.accountLocked() || a.page == pageSettings && a.account != nil {
		a.dim = 0
	} else {
		a.dim = a.awayDim(c, root)
	}
	fade := a.chromeOpacity()

	// The veil over the glass sets how much of the desktop shows through;
	// away, it thins to nothing and the rim lights up, as Liquid Glass.
	if c.Vibrancy() {
		root.Background(p.tint.Alpha(a.veilOpacity())).Radius(24)
		liquidRim(root, p.dark, a.dim)
	} else {
		solid := p.tint
		solid.A = 255
		root.Background(solid)
	}
	if a.notice != "" {
		c.Toast(a.notice)
		a.notice = ""
	}
	if a.accountLocked() {
		a.accountView(c)
		return
	}
	a.shortcuts(c)

	if a.tab != a.lastTab {
		a.lastTab = a.tab
		a.resetSwipes()
		if a.edit.key != "" {
			a.finishEdit(true)
		}
	}

	ui.Column(c.Key("main")).Fill().Padding(8, 14, 3, 14).Children(func() {
		ui.Column(c.Key("chrome-top")).FillWidth().Opacity(fade).Children(func() { a.header(c) })
		ui.Box(c.Key("pages")).FillWidth().Grow(1).Basis(0).Children(func() {
			page := ui.Column(c.Key(a.page)).Absolute().Top(0).Left(0).Right(0).Bottom(0).Transition(pageMotion)
			page.Children(func() {
				if a.page == pageSettings {
					a.settingsView(c)
					return
				}
				ui.Column(c.Key("chrome-tabs")).FillWidth().Opacity(fade).Children(func() { a.tabs(c) })
				a.list(c)
				if a.composerOpen {
					a.composer(c)
				}
				ui.Column(c.Key("chrome-handle")).FillWidth().Opacity(fade).Children(func() { a.handle(c) })
			})
		})
	})

	a.burstLayer(c)

	for len(a.deferred) > 0 {
		fns := a.deferred
		a.deferred = nil
		for _, fn := range fns {
			fn()
		}
		c.Invalidate()
	}
}

// undoToast leaves a brief opportunity to restore a deletion.
func (a *app) undoToast(c *ui.Context, message string, undo func()) {
	c.AddToast(ui.Toast{
		ID: message, Title: message, Timeout: 3 * time.Second,
		Action: a.tr("undo"), OnAction: undo,
	})
}

// shortcuts are the window's keys.
func (a *app) shortcuts(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		a.togglePage()
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) {
		a.setPinned(!a.data.Settings.Pinned)
	}
	if c.Shortcut(ui.Cmd, ui.KeyW) {
		a.hideWindow()
	}
	if c.Shortcut(ui.Cmd, ui.KeyM) {
		a.later(a.shrink)
	}
	if a.page == pageSettings {
		if c.Shortcut(0, ui.KeyEscape) {
			a.page = pageList
		}
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		a.searchOpen = !a.searchOpen
		if a.searchOpen {
			a.focusSearch = true
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyN) {
		a.openComposer("")
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyN) {
		a.later(func() { a.newGroup() })
	}
	for i, k := range []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4} {
		if c.Shortcut(ui.Cmd, k) {
			a.setTab(i)
		}
	}
	c.OnShortcut(0, ui.KeyEscape, func() {
		switch {
		case a.composerGroupOpen:
			a.composerGroupOpen = false
			a.focusDraft = true
		case a.composerTimeEditing:
			a.composerTimeEditing = false
			a.composerTimeError = false
			a.focusDraft = true
		case a.composerTimeOpen:
			a.resetComposerTime()
			a.focusDraft = true
		case a.edit.key != "":
			a.finishEdit(false)
		case a.composerOpen:
			a.closeComposer()
		case a.anySwiped():
			a.resetSwipes()
		case !a.data.Settings.Pinned: // a widget stays on the desktop
			a.hideWindow()
		}
	})
}

// toggleDark switches between light and dark, away from the system's.
func (a *app) toggleDark(dark bool) {
	if dark {
		a.data.Settings.Appearance = "light"
	} else {
		a.data.Settings.Appearance = "dark"
	}
	a.settingsChanged()
}

func (a *app) togglePage() {
	if a.page == pageSettings {
		a.page = pageList
		return
	}
	if a.edit.key != "" {
		a.finishEdit(true)
	}
	a.resetSwipes()
	a.page = pageSettings
}

func (a *app) anySwiped() bool {
	for _, p := range a.swipes {
		if p.X != 0 {
			return true
		}
	}
	return false
}

// ---- header and tabs ----

func (a *app) header(c *ui.Context) {
	p := a.pal
	m := a.m
	header := ui.Row(c.Key("header")).FillWidth().Height(a.m.headerH).AlignItems(ui.Center).Gap(8)
	if !a.data.Settings.Pinned {
		header.DragWindow()
	}
	header.Children(func() {
		// Left: back from the settings, search icon, or the pin.
		ui.Row(c.Key("left")).Absolute().Top(0).Bottom(0).Left(-4).AlignItems(ui.Center).Gap(2).Children(func() {
			if a.page == pageSettings {
				back := a.iconButton(c, "back", iconBack, a.tr("back"), true)
				if back.Clicked() {
					a.page = pageList
				}
				return
			}

			// Pin 按钮（左侧第一个）
			on := a.data.Settings.Pinned
			tip := a.tr("desk.off")
			if on {
				tip = a.tr("desk.on")
			}
			pin := a.iconButton(c, "pin", iconPin, a.tr("desk"), on).Tooltip(tip)
			if on {
				pin.Background(p.accent.Alpha(0.14))
			}
			if pin.Clicked() {
				a.setPinned(!on)
			}

			// 搜索图标（左侧第二个）
			searchBtn := a.iconButton(c, "search-toggle", iconSearch, a.tr("search.label"), a.searchOpen)
			if a.searchOpen {
				searchBtn.Background(p.accent.Alpha(0.14))
			}
			if searchBtn.Clicked() {
				a.searchOpen = !a.searchOpen
				if a.searchOpen {
					a.focusSearch = true
				} else {
					a.searchQuery = ""
				}
			}
		})

		// Center: title or search box
		ui.Row(c.Key("center")).Grow(1).Shrink(1).Center().Children(func() {
			if a.searchOpen && a.page != pageSettings {
				// 搜索框（居中显示，流畅的淡入淡出）
				searchBox := ui.Row(c.Key("search-inline")).Width(220).Padding(6, 10).Gap(6).
					Radius(10).Background(p.composerBg).Border(1, p.composerBorder).AlignItems(ui.Center)
				searchBox.Transition(ui.ElementTransition{
					Duration:  250 * time.Millisecond,
					Animation: &ui.Snappy,
				})
				searchBox.Children(func() {
					in := ui.TextInputBase(c.Key("query"), &a.searchQuery).Bind(&a.searchHandle).Grow(1).
						FontSize(m.task - 1).TextColor(p.text).CaretColor(p.accent).
						Placeholder(a.tr("search.placeholder")).Label(a.tr("search.label"))
					if a.focusSearch {
						a.focusSearch = false
						a.searchHandle.Focus(c)
					}
					if in.Shortcut(0, ui.KeyEscape) {
						a.searchOpen = false
						a.searchQuery = ""
					}
					if a.searchQuery != "" {
						clear := ui.ButtonBase(c.Key("clear")).Size(18, 18).Radius(6).Center().Label(a.tr("search.clear"))
						if clear.Hovered() {
							clear.Background(p.chip)
						}
						clear.Children(func() { ui.Icon(c, iconX).FontSize(11).TextColor(p.muted) })
						if clear.Clicked() {
							a.searchQuery = ""
							a.focusSearch = true
						}
					}
				})
			} else {
				if a.page == pageSettings {
					ui.Text(c, a.tr("settings")).FontSize(a.m.group + 2).FontWeight(600).TextColor(p.text)
				} else {
					a.titleSwitch(c)
				}
			}
		})

		// Right: shrink to the floater, then light or dark. The settings
		// open with ⌘, or from the app's menu.
		ui.Row(c.Key("right")).Absolute().Top(0).Bottom(0).Right(-4).Gap(2).AlignItems(ui.Center).Children(func() {
			shrink := a.iconButton(c, "shrink", iconShrink, a.tr("float.shrink"), false).Tooltip(a.tr("float.shrink"))
			if shrink.Clicked() {
				a.later(a.shrink)
			}
			dark := c.Theme().Dark
			icon, tip := iconMoon, a.tr("theme.toDark")
			if dark {
				icon, tip = iconSun, a.tr("theme.toLight")
			}
			mode := a.iconButton(c, "mode", icon, tip, false).Tooltip(tip)
			if mode.Clicked() {
				a.toggleDark(dark)
			}
		})
	})
}

// titleSwitch is the logo or the date in the title bar; a click turns one
// into the other with a smooth crossfade.
func (a *app) titleSwitch(c *ui.Context) {
	p := a.pal
	s := a.data.Settings
	tip := a.tr("title.toClock")
	if s.Title == "clock" {
		tip = a.tr("title.toLogo")
	}
	b := ui.ButtonBase(c.Key("title")).Padding(2, 10).Radius(10).Center().Label(tip).Tooltip(tip).FocusRing(false)
	if b.Hovered() {
		b.Background(p.chip.Alpha(0.6))
	}
	b.Transition(ui.ElementTransition{Colors: true, Duration: 150 * time.Millisecond})
	b.Children(func() {
		// 纯透明度淡入淡出，无位移和缩放
		swap := ui.ElementTransition{
			Duration: 200 * time.Millisecond,
			Enter:    &ui.Motion{},
			Exit:     &ui.Motion{},
		}
		ui.Box(c.Key(s.Title)).Center().Transition(swap).Children(func() {
			if s.Title == "clock" {
				a.titleClock(c)
			} else {
				ui.Text(c, "DiDa").Font(titleFamily).FontSize(a.m.title).TextColor(p.title).LineHeight(1.1)
			}
		})
	})
	if b.Clicked() {
		if s.Title == "clock" {
			s.Title = "logo"
		} else {
			s.Title = "clock"
		}
		a.save()
	}
}

// iconButton is a small borderless button showing an icon, strong while
// active.
func (a *app) iconButton(c *ui.Context, key string, icon *ui.SVG, label string, active bool) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c.Key(key)).Size(26, 26).Radius(8).Center().Label(label)
	col := p.faint
	if active {
		col = p.muted
	}
	if b.Hovered() {
		b.Background(p.chip)
		col = p.text
	}
	b.Children(func() {
		ic := ui.Icon(c, icon).FontSize(15).TextColor(col)
		if key == "pin" && !active {
			ic.Rotate(45)
		}
	})
	return b
}

func (a *app) tabs(c *ui.Context) {
	p := a.pal
	seg := ui.SegmentedBase(c.Key("tabs"), &a.tab, len(tabKeys))
	track := seg.Track.Margin(2, 0, 8, 0).Padding(3).Radius(10).Background(p.track).Label(a.tr("tabs"))
	w := track.Bounds().W
	track.Children(func() {
		if w > 0 {
			segW := (w - 6) / float32(len(tabKeys))
			x := track.AnimateTo("pill", 3+segW*float32(a.tab), ui.Snappy)
			ui.Box(c.Key("pill")).Absolute().Top(3).Bottom(3).Left(x).Width(segW).Radius(7).
				Background(p.segSel).Shadow(0, 1, 3, 0, p.segShadow).ZIndex(-1).PassThrough()
		}
		for i, key := range tabKeys {
			label := a.tr(key)
			s := seg.Segment(i).Grow(1).Basis(0).Padding(5, 0).Radius(7).Center().Label(label)
			s.Children(func() {
				txt := ui.Text(c, label).FontSize(a.m.tab).SingleLine()
				if i == a.tab {
					txt.FontWeight(600).TextColor(p.text)
				} else {
					txt.TextColor(p.muted)
				}
			})
		}
	})
}

// ---- the list ----

func (a *app) list(c *ui.Context) {
	status := tabStatuses[a.tab]
	scroll := ui.Scroll(c.Key(fmt.Sprint("list", a.tab))).Grow(1).Basis(0).Scrollbars(false)
	scroll.Children(func() {
		ui.Column(c.Key("groups")).FillWidth().Padding(0, 0, 10, 0).Children(func() {
			shown := 0
			for _, g := range a.data.Groups {
				tasks := a.data.tasksIn(g.ID, status)
				if len(tasks) == 0 && status != StatusTodo {
					continue
				}
				shown++
				a.group(c, g, tasks, status)
			}
			if shown == 0 {
				a.emptyState(c, status)
			}
		})
	})
}

func (a *app) emptyState(c *ui.Context, s Status) {
	key := map[Status]string{
		StatusTodo:     "empty.todo",
		StatusPaused:   "empty.paused",
		StatusDone:     "empty.done",
		StatusCanceled: "empty.canceled",
	}[s]
	ui.Box(c.Key("empty")).FillWidth().Padding(44, 0).Center().Children(func() {
		ui.Text(c, a.tr(key)).FontSize(a.m.small).TextColor(a.pal.faint)
	})
}

func (a *app) group(c *ui.Context, g *Group, tasks []*Task, status Status) {
	p := a.pal
	m := a.m
	ui.Column(c.Key(g.ID)).FillWidth().Margin(2, 0, 4, 0).Children(func() {
		head := ui.Row(c.Key("head")).Padding(5, 2).Gap(5).Radius(8).AlignItems(ui.Center).Opacity(a.chromeOpacity())
		hovered := head.Hovered()
		head.ContextMenu(func(menu *ui.Menu) {
			if menu.Item(a.tr("group.add")).Chosen() {
				a.composerGroup = g.ID
				a.openComposer("")
			}
			if menu.Item(a.tr("rename")).Chosen() {
				a.startGroupEdit(g)
			}
			if menu.Item(a.tr("group.new")).Chosen() {
				a.later(func() { a.newGroup() })
			}
			menu.Separator()
			if menu.Item(a.tr("group.delete")).Chosen() {
				a.later(func() {
					undo := a.deleteGroup(g)
					a.undoToast(c, a.tr("group.deleted", g.Name), undo)
				})
			}
		})
		if a.edit.key != "g:"+g.ID {
			if head.Clicked() {
				g.Collapsed = !g.Collapsed
				a.save()
			}
			if head.DoubleClicked() {
				// The two clicks folded it and back: rename it instead.
				a.startGroupEdit(g)
			}
		}
		head.Children(func() {
			chev := ui.Icon(c, iconChevron).FontSize(m.small).TextColor(p.faint)
			target := float32(0)
			if g.Collapsed {
				target = -90
			}
			chev.Rotate(chev.AnimateTo("rot", target, ui.Snappy))

			if a.edit.key == "g:"+g.ID {
				a.editor(c, m.group, 600).Grow(1)
			} else {
				ui.Text(c, g.Name).FontSize(m.group).FontWeight(600).TextColor(p.text).SingleLine()
				if g.Collapsed && len(tasks) > 0 {
					ui.Textf(c, "%d", len(tasks)).FontSize(m.small).TextColor(p.faint)
				}
				ui.Spacer(c)
				add := ui.ButtonBase(c.Key("add")).Size(20, 20).Radius(6).Center().Label(a.tr("group.add"))
				if !hovered {
					add.Opacity(0).IgnoreInput(true)
				} else if add.Hovered() {
					add.Background(p.chip)
				}
				add.Children(func() { ui.Icon(c, iconPlus).FontSize(12).TextColor(p.muted) })
				if add.Clicked() {
					a.composerGroup = g.ID
					a.openComposer("")
				}
			}
		})

		if g.Collapsed {
			return
		}
		ui.Column(c.Key("tasks")).FillWidth().Children(func() {
			// 根据搜索查询过滤任务
			filtered := tasks[:0]
			for _, task := range tasks {
				if a.taskMatchesSearch(task) {
					filtered = append(filtered, task)
				}
			}
			if len(filtered) == 0 {
				ui.Box(c.Key("none")).Padding(3, 0, 3, m.subIndent).Children(func() {
					msg := a.tr("group.none")
					if a.searchQuery != "" {
						msg = a.tr("search.noResults")
					}
					ui.Text(c, msg).FontSize(m.small).TextColor(p.faint)
				})
			}
			for _, task := range filtered {
				a.taskBlock(c, task, status)
			}
		})
	})
}

// ---- a task and its subtasks ----

func (a *app) taskBlock(c *ui.Context, t *Task, status Status) {
	ui.Column(c.Key(t.ID)).FillWidth().Transition(rowMotion).Children(func() {
		a.taskRow(c, t, status)
		if len(t.Subtasks) > 0 && !t.Collapsed {
			ui.Column(c.Key("subs")).FillWidth().Children(func() {
				for _, s := range t.Subtasks {
					a.subtaskRow(c, t, s)
				}
			})
		}
	})
}

func (a *app) swipeActions(t *Task, status Status) []swipeAction {
	p := a.pal
	del := swipeAction{a.tr("delete"), p.red, func(c *ui.Context) {
		undo := a.deleteTask(t)
		a.undoToast(c, a.tr("task.deleted", t.Title), undo)
	}}
	restore := swipeAction{a.tr("task.restore"), p.blue, func(*ui.Context) { a.moveTask(t, StatusTodo) }}
	cancel := swipeAction{a.tr("task.cancel"), p.red, func(*ui.Context) { a.moveTask(t, StatusCanceled) }}
	switch status {
	case StatusPaused:
		return []swipeAction{restore, cancel}
	case StatusDone, StatusCanceled:
		return []swipeAction{restore, del}
	}
	return []swipeAction{{a.tr("task.pause"), p.amber, func(*ui.Context) { a.moveTask(t, StatusPaused) }}, cancel}
}

func (a *app) taskRow(c *ui.Context, t *Task, status Status) {
	p := a.pal
	m := a.m
	actions := a.swipeActions(t, status)
	width := float32(len(actions)) * swipeActionW
	off := a.swipeOffset(t.ID)
	editing := a.edit.key == "t:"+t.ID

	// A trackpad swipe that stopped without a fling settles here.
	if at, ok := a.swipeAt[t.ID]; ok {
		if idle := a.now().Sub(at); idle >= swipeIdle {
			delete(a.swipeAt, t.ID)
			a.snapSwipe(off, width)
		} else {
			c.After(swipeIdle - idle + 10*time.Millisecond)
		}
	}

	ui.Box(c.Key("swipe")).FillWidth().Radius(8).Clip().Children(func() {
		row := ui.Row(c.Key("row")).FillWidth().Padding(m.rowPadY, 6).Gap(m.gap).Radius(8).AlignItems(ui.Center)
		if !editing {
			row.Draggable(off, ui.DraggableOptions{
				Axis:   ui.Horizontal,
				Bounds: &ui.Rect{X: -width, W: width},
				Snap: func(pt ui.Point) ui.Point {
					if pt.X < -width*0.45 {
						return ui.Point{X: -width}
					}
					return ui.Point{}
				},
			})
			row.HandleInput(func(ev ui.InputEvent) bool { return a.swipeScroll(t.ID, off, width, ev) })
		}
		if row.Dragging() {
			a.claimSwipe(t.ID)
		}
		reveal := max(-row.DragOffset().X, 0)
		if (row.Hovered() || a.composerTaskID == t.ID) && reveal == 0 && !editing {
			row.Background(p.rowHover)
		}
		row.Transition(ui.ElementTransition{Colors: true, Duration: 120 * time.Millisecond})
		if row.Clicked() && !editing {
			if off.X != 0 {
				*off = ui.Point{}
			} else {
				a.later(func() { a.openTaskComposer(t) })
			}
		}
		row.ContextMenu(func(menu *ui.Menu) { a.taskMenu(c, menu, t, status) })

		row.Children(func() {
			a.checkbox(c, t.Done, func(r ui.Rect) {
				if !t.Done {
					a.spawnBurst(r)
				}
				a.toggleTask(t)
			})
			if editing {
				a.editor(c, m.task, 400).Grow(1)
			} else {
				title := ui.Text(c, t.Title).FontSize(m.task).Grow(1).Shrink(1)
				switch {
				case t.Done:
					title.TextColor(p.faint).Strikethrough().DecorationColor(p.faint)
				case status == StatusCanceled:
					title.TextColor(p.muted)
				default:
					title.TextColor(p.text)
				}
			}
			if n := len(t.Subtasks); n > 0 {
				prog := ui.ButtonBase(c.Key("prog")).Padding(2, 4).Gap(3).Radius(6).AlignItems(ui.Center).
					Label(a.tr("subs.toggle")).Shrink(0)
				if prog.Hovered() {
					prog.Background(p.chip)
				}
				prog.Children(func() {
					col := p.faint
					if t.doneCount() == n {
						col = p.accent
					}
					ui.Textf(c, "%d/%d", t.doneCount(), n).FontSize(m.small).TextColor(col)
					chev := ui.Icon(c, iconChevron).FontSize(m.small - 1).TextColor(p.faint)
					target := float32(0)
					if t.Collapsed {
						target = -90
					}
					chev.Rotate(chev.AnimateTo("rot", target, ui.Snappy))
				})
				if prog.Clicked() {
					t.Collapsed = !t.Collapsed
					a.save()
				}
			}
			// 将删除按钮替换为日期显示
			a.dueDateButton(c, t)
		})

		// The actions under the row, revealed as it slides left.
		if reveal > 0 {
			ui.Box(c.Key("actions")).Absolute().Top(0).Bottom(0).Right(0).Width(reveal).ZIndex(-1).ClipX().Children(func() {
				ui.Row(c).Absolute().Top(0).Bottom(0).Right(0).Width(width).Children(func() {
					for i, act := range actions {
						b := ui.ButtonBase(c.Key(i)).Width(swipeActionW).FillHeight().Center().
							Background(act.color).Label(act.label)
						b.Children(func() {
							ui.Text(c, act.label).FontSize(m.small + 0.5).FontWeight(600).TextColor(p.actionText)
						})
						if b.Clicked() {
							a.later(func() { act.run(c) })
						}
					}
				})
			})
		}
	})
}

// swipeScroll slides a row as two fingers swipe sideways on a trackpad.
func (a *app) swipeScroll(id string, off *ui.Point, width float32, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputScroll || !ev.Precise {
		return false
	}
	_, active := a.swipeAt[id]
	if ev.Momentum {
		if active {
			// The fingers left the trackpad: settle now, and take the
			// rest of the fling.
			delete(a.swipeAt, id)
			a.snapSwipe(off, width)
			return true
		}
		return false
	}
	if !active && (abs(ev.DX) <= abs(ev.DY) || ev.DX == 0) {
		return false // scrolling the list
	}
	a.claimSwipe(id)
	off.X = clamp(off.X-ev.DX, -width-24, 0)
	a.swipeAt[id] = a.now()
	return true
}

func (a *app) snapSwipe(off *ui.Point, width float32) {
	if off.X < -width*0.4 {
		off.X = -width
	} else {
		off.X = 0
	}
}

// claimSwipe closes the other rows as one starts to slide.
func (a *app) claimSwipe(id string) {
	if a.swipeOwner == id {
		return
	}
	a.swipeOwner = id
	for other, p := range a.swipes {
		if other != id {
			*p = ui.Point{}
			delete(a.swipeAt, other)
		}
	}
}

func (a *app) taskMenu(c *ui.Context, menu *ui.Menu, t *Task, status Status) {
	if menu.Item(a.tr("task.addSub")).Chosen() {
		a.openComposer(t.ID)
	}
	if menu.Item(a.tr("rename")).Chosen() {
		a.startTaskEdit(t)
	}
	if len(a.data.Groups) > 1 {
		menu.Submenu(a.tr("task.moveGroup"), func(sub *ui.Menu) {
			for _, g := range a.data.Groups {
				if sub.Item(g.Name).Radio(g.ID == t.GroupID).Chosen() && g.ID != t.GroupID {
					a.later(func() { a.moveToGroup(t, g) })
				}
			}
		})
	}
	menu.Separator()
	if status != StatusTodo && menu.Item(a.tr("task.backToTodo")).Chosen() {
		a.later(func() { a.moveTask(t, StatusTodo) })
	}
	if status != StatusPaused && status != StatusDone && menu.Item(a.tr("task.pause")).Chosen() {
		a.later(func() { a.moveTask(t, StatusPaused) })
	}
	if status != StatusCanceled && menu.Item(a.tr("task.cancel")).Chosen() {
		a.later(func() { a.moveTask(t, StatusCanceled) })
	}
	menu.Separator()
	if menu.Item(a.tr("delete")).Chosen() {
		a.later(func() {
			undo := a.deleteTask(t)
			a.undoToast(c, a.tr("task.deleted", t.Title), undo)
		})
	}
}

func (a *app) subtaskRow(c *ui.Context, t *Task, s *Subtask) {
	p := a.pal
	m := a.m
	editing := a.edit.key == "s:"+t.ID+":"+s.ID
	row := ui.Row(c.Key(s.ID)).FillWidth().Padding(m.rowPadY-0.5, 6, m.rowPadY-0.5, 6+m.subIndent).Gap(m.gap).Radius(8).
		AlignItems(ui.Center).Transition(rowMotion)
	if row.Hovered() && !editing {
		row.Background(p.rowHover)
	}
	if row.DoubleClicked() && !editing {
		a.startSubtaskEdit(t, s)
	}
	row.ContextMenu(func(menu *ui.Menu) {
		if menu.Item(a.tr("rename")).Chosen() {
			a.startSubtaskEdit(t, s)
		}
		if menu.Item(a.tr("task.addSub")).Chosen() {
			a.openComposer(t.ID)
		}
		menu.Separator()
		if menu.Item(a.tr("delete")).Chosen() {
			a.later(func() {
				undo := a.deleteSubtask(t, s)
				a.undoToast(c, a.tr("task.deleted", s.Title), undo)
			})
		}
	})
	row.Children(func() {
		a.checkbox(c, s.Done, func(r ui.Rect) {
			if !s.Done {
				a.spawnBurst(r)
			}
			a.toggleSubtask(t, s)
		})
		if editing {
			a.editor(c, m.sub, 400).Grow(1)
		} else {
			title := ui.Text(c, s.Title).FontSize(m.sub).Grow(1).Shrink(1)
			if s.Done {
				title.TextColor(p.faint).Strikethrough().DecorationColor(p.faint)
			} else {
				title.TextColor(p.text)
			}
		}
		a.removeButton(c, func() {
			a.later(func() {
				undo := a.deleteSubtask(t, s)
				a.undoToast(c, a.tr("task.deleted", s.Title), undo)
			})
		})
	})
}

// checkbox draws DiDa's round check box, filled with the accent once checked;
// toggle gets its bounds, for the burst.
func (a *app) checkbox(c *ui.Context, done bool, toggle func(r ui.Rect)) {
	p := a.pal
	size := a.m.check
	b := ui.ButtonBase(c.Key("check")).Size(size, size).Radius(size / 2).Center().Label(a.tr("check")).Shrink(0)
	if done {
		b.Background(p.accent).Border(1.5, p.accent)
	} else {
		b.Background(p.checkBg).Border(1, p.checkBorder)
		if b.Hovered() {
			b.Border(1, p.accent.Alpha(0.5))
		}
	}
	b.Transition(ui.ElementTransition{Colors: true, Duration: 140 * time.Millisecond})
	scale := float32(1)
	if b.Pressed() {
		scale = 0.86
	}
	b.AnimatePose(ui.Pose{Scale: scale}, ui.Snappy)
	b.Children(func() {
		if done {
			ui.Icon(c, iconCheck).FontSize(size * 0.68).TextColor(p.accentText).
				Transition(ui.ElementTransition{Animation: &ui.Bouncy, Enter: &ui.Motion{Scale: 0.3}})
		}
	})
	if b.Clicked() {
		toggle(b.Bounds())
	}
}

func (a *app) removeButton(c *ui.Context, remove func()) {
	p := a.pal
	b := ui.ButtonBase(c.Key("remove")).Size(20, 20).Radius(6).Center().Label(a.tr("delete")).Shrink(0)
	col := p.faint.Alpha(0.8)
	if b.Hovered() {
		col = p.text
		b.Background(p.chip)
	}
	b.Children(func() { ui.Icon(c, iconX).FontSize(12).TextColor(col) })
	if b.Clicked() {
		remove()
	}
}

// editor is the text input renaming a task, a subtask or a group in place.
func (a *app) editor(c *ui.Context, size float32, weight int) ui.Element {
	in := ui.TextInputBase(c.Key("edit"), &a.edit.draft).Bind(&a.edit.handle).
		FontSize(size).FontWeight(weight).TextColor(a.pal.text).CaretColor(a.pal.accent).Label(a.tr("name"))
	if !a.edit.requested {
		a.edit.requested = true
		a.edit.handle.Focus(c)
	}
	switch {
	case in.Shortcut(0, ui.KeyEscape):
		a.later(func() { a.finishEdit(false) })
	case in.Submitted():
		a.later(func() { a.finishEdit(true) })
	case a.edit.handle.Focused(c):
		a.edit.focused = true
	case a.edit.focused:
		// The focus went elsewhere: keep what was typed, as Finder does.
		a.later(func() { a.finishEdit(true) })
	}
	return in
}

// ---- the composer and its handle ----

func (a *app) composer(c *ui.Context) {
	p := a.pal
	m := a.m
	parent := a.data.task(a.composerParent)
	box := ui.Column(c.Key("composer")).FillWidth().Margin(6, 0, 2, 0).Padding(8).Gap(4).
		Radius(12).Background(p.composerBg).Border(1, p.composerBorder).AlignItems(ui.Start).Shrink(0).
		Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.05)).Transition(composerMotion)
	box.Children(func() {
		ui.Row(c.Key("composer-tools")).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			var groupMenu ui.MenuParts
			var chip ui.Element
			if parent == nil {
				groupMenu = ui.MenuBase(c.Key("group"), &a.composerGroupOpen)
				chip = groupMenu.Trigger
			} else {
				chip = ui.ButtonBase(c.Key("group"))
			}
			chip.Height(28).MaxWidthPercent(100).
				Padding(4, 7, 4, 9).Gap(4).Radius(8).AlignItems(ui.Center).Shrink(1).MinWidth(48)
			if parent == nil {
				chip.MaxWidth(110)
			}
			if chip.Hovered() {
				chip.Background(p.chipHover)
			} else {
				chip.Background(p.chip)
			}
			if parent != nil {
				chip.Label(a.tr("composer.toTask"))
				chip.Children(func() {
					ui.Text(c, a.tr("composer.sub")).FontSize(m.small).TextColor(p.text)
					ui.Icon(c, iconX).FontSize(m.small - 1).TextColor(p.muted)
				})
				if chip.Clicked() {
					a.composerParent = ""
					a.focusDraft = true
				}
			} else {
				name := a.tr("group.default")
				if g := a.data.group(a.composerGroup); g != nil {
					name = g.Name
				} else if len(a.data.Groups) > 0 {
					name = a.data.Groups[0].Name
				}
				chip.Label(a.tr("composer.group", name))
				chip.Children(func() {
					ui.Text(c, name).FontSize(m.small).TextColor(p.text).SingleLine().MaxWidth(180).Shrink(1)
					ui.Icon(c, iconChevron).Rotate(180).FontSize(m.small - 1).TextColor(p.muted).Shrink(0)
				})
				groupMenu.Popup(func(panel ui.Element) {
					base := p.tint
					base.A = 255
					background := p.composerBg.Over(base).Alpha(0.94)
					panel.AttachTo(chip, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, 6, 0).
						Width(136).MaxHeight(260).Padding(8).Gap(4).Radius(12).Background(background).Border(1, p.composerBorder).
						Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.05)).Scrollbars(false)
					for _, g := range a.data.Groups {
						selected := g.ID == a.composerGroup
						item := groupMenu.RadioItem(selected).FillWidth().MinHeight(28).Padding(5, 8).
							Gap(6).Radius(8).AlignItems(ui.Center).Label(g.Name)
						if item.Highlighted() {
							item.Background(p.chipHover)
						} else if selected {
							item.Background(p.chip)
						}
						item.Children(func() {
							ui.Text(c, g.Name).FontSize(m.small).TextColor(p.text).Grow(1).Shrink(1).SingleLine()
							if selected {
								ui.Icon(c, iconCheck).FontSize(12).TextColor(p.text).Shrink(0)
							}
						})
						if item.Clicked() {
							a.composerGroup = g.ID
							a.focusDraft = true
						}
					}
					ui.Box(c.Key("divider")).FillWidth().Height(1).Margin(3, 4).Background(p.divider)
					add := groupMenu.Item().FillWidth().Height(28).Radius(8).
						Center().Label(a.tr("group.newMenu"))
					if add.Highlighted() {
						add.Background(p.chipHover)
					}
					add.Children(func() {
						ui.Icon(c, iconPlus).FontSize(14).TextColor(p.muted)
					})
					if add.Clicked() {
						a.later(func() {
							g := a.newGroup()
							a.composerGroup = g.ID
						})
					}
				})
			}
			if parent == nil {
				ui.Spacer(c)
				a.composerTime(c)
			}
		})
		if a.composerTimeError {
			ui.Text(c, a.tr("composer.time.invalid")).FontSize(m.small).TextColor(p.red)
		}

		placeholder := a.tr("composer.placeholder")
		if parent != nil {
			placeholder = a.tr("composer.subPlaceholder", parent.Title)
		}
		ui.Row(c.Key("composer-content")).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			in := ui.TextInputBase(c.Key("draft"), &a.draft).Bind(&a.draftHandle).Grow(1).Shrink(1).MinWidth(0).MinHeight(32).Padding(4).
				FontSize(m.task).TextColor(p.text).CaretColor(p.accent).Placeholder(placeholder).Label(a.tr("composer.label"))
			if a.focusDraft {
				a.focusDraft = false
				a.draftHandle.Focus(c)
			}
			if in.Submitted() {
				a.later(a.submitDraft)
			}
			label := a.tr("composer.add")
			if a.composerTaskID != "" {
				label = a.tr("composer.save")
			}
			save := ui.ButtonBase(c.Key("save")).Size(28, 28).Radius(8).Center().Shrink(0).Label(label).Tooltip(label)
			if save.Hovered() {
				save.Background(p.chipHover)
			}
			save.Children(func() { ui.Icon(c, iconReturn).FontSize(16).TextColor(p.text) })
			if save.Clicked() {
				a.later(a.submitDraft)
			}
		})
	})
}

// composerTime keeps the two units in place as the summary becomes editable.
func (a *app) composerTime(c *ui.Context) {
	p, m := a.pal, a.m
	size := m.small
	background := p.text.Alpha(0.045)
	if p.dark {
		background = p.text.Alpha(0.08)
	}
	ui.Row(c.Key("composer-time")).Height(28).Shrink(0).Clip().Transition(composerTimeMotion).Children(func() {
		var row ui.Element
		if a.composerTimeEditing {
			row = ui.Row(c.Key("values"))
		} else {
			row = ui.ButtonBase(c.Key("summary-button")).Label(a.tr("composer.time.edit")).
				Background(background).Radius(8).Padding(0, 8)
			if row.Hovered() {
				row.Background(p.chipHover)
			}
			if row.Clicked() {
				a.later(a.editComposerTime)
			}
		}
		row.FillHeight().Gap(4).AlignItems(ui.Center).Shrink(0)
		row.ContextMenu(func(menu *ui.Menu) {
			if menu.Item(a.tr("remind.none")).Chosen() {
				a.resetComposerTime()
				a.focusDraft = true
			}
		})
		row.Children(func() {
			if a.composerTimeEditing {
				field := func(key, unit, label string, value *string, handle *ui.Handle) {
					ui.Row(c.Key(key)).Shrink(0).Height(28).Padding(0, 6).Gap(6).
						Radius(8).Background(background).AlignItems(ui.Center).Children(func() {
						in := ui.TextInputBase(c.Key("value"), value).Bind(handle).Width(size * 1.3).Shrink(0).
							FontSize(size).FontWeight(600).TextColor(p.text).CaretColor(p.accent).
							MaxLength(2).Label(label).Invalid(a.composerTimeError)
						if key == "hours" && a.focusComposerHour {
							a.focusComposerHour = false
							handle.Focus(c)
						}
						if in.Submitted() {
							if key == "hours" {
								a.composerMinuteHandle.Focus(c)
							} else {
								a.later(func() { a.confirmComposerTime() })
							}
						}
						ui.Text(c, unit).FontSize(size).TextColor(p.muted).Shrink(0)
					})
				}
				field("hours", "Hr.", a.tr("composer.time.hour"), &a.composerHourDraft, &a.composerHourHandle)
				field("minutes", "Min.", a.tr("composer.time.minute"), &a.composerMinuteDraft, &a.composerMinuteHandle)
			} else {
				ui.Row(c.Key("summary")).Gap(6).AlignItems(ui.Center).Children(func() {
					hour, minute := "—", "—"
					if a.composerTimeOpen {
						hour, minute = fmt.Sprint(a.composerHour), fmt.Sprint(a.composerMinute)
					}
					ui.Text(c, hour).FontSize(size).FontWeight(600).TextColor(p.text)
					ui.Text(c, "Hr.").FontSize(size).TextColor(p.muted)
					ui.Text(c, minute).FontSize(size).FontWeight(600).TextColor(p.text)
					ui.Text(c, "Min.").FontSize(size).TextColor(p.muted)
				})
			}
			if a.composerTimeEditing {
				action := ui.ButtonBase(c.Key("action")).Size(28, 28).Radius(8).Center().Shrink(0).
					Background(background).Label(a.tr("composer.time.confirm"))
				if action.Hovered() {
					action.Background(p.chipHover)
				}
				action.Children(func() { ui.Icon(c, iconCheck).FontSize(14).TextColor(p.text) })
				if action.Clicked() {
					a.later(func() { a.confirmComposerTime() })
				}
			}
		})
	})
}

// handle is the grabber at the bottom: a click, or a pull up, opens the
// composer, and a click, or a pull down, closes it.
func (a *app) handle(c *ui.Context) {
	p := a.pal
	label := a.tr("handle.open")
	if a.composerOpen {
		label = a.tr("handle.close")
	}
	h := ui.ButtonBase(c.Key("handle")).FillWidth().Height(16).Center().Cursor(ui.CursorPointer).
		FocusRing(false).Label(label)
	if _, dy, ok := h.Dragged(); ok {
		a.handleDY += dy
	}
	clicked := h.Clicked()
	switch {
	case clicked && abs(a.handleDY) < 6:
		a.handleDY = 0
		if a.composerOpen {
			a.closeComposer()
		} else {
			a.openComposer("")
		}
	case !h.Pressed() && a.handleDY != 0:
		if a.handleDY < -10 {
			a.openComposer("")
		} else if a.handleDY > 10 {
			a.closeComposer()
		}
		a.handleDY = 0
	}
	col := p.handle
	if h.Hovered() || h.Pressed() {
		col = p.handleHover
	}
	pull := float32(0)
	if h.Pressed() {
		pull = clamp(a.handleDY*0.35, -8, 8)
	}
	h.Children(func() {
		bar := ui.Box(c.Key("bar")).Size(36, 4).Radius(2).Background(col)
		bar.Translate(0, bar.AnimateTo("pull", pull, ui.Snappy))
	})
}

// searchBar is the search input below the tabs.
func (a *app) searchBar(c *ui.Context) {
	p := a.pal
	m := a.m
	ui.Row(c.Key("search")).FillWidth().Margin(0, 0, 4, 0).Padding(6, 10).Gap(8).
		Radius(10).Background(p.composerBg).Border(1, p.composerBorder).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, iconSearch).FontSize(14).TextColor(p.muted)
		in := ui.TextInputBase(c.Key("query"), &a.searchQuery).Bind(&a.searchHandle).Grow(1).
			FontSize(m.task).TextColor(p.text).CaretColor(p.accent).
			Placeholder(a.tr("search.placeholder")).Label(a.tr("search.label"))
		if a.focusSearch {
			a.focusSearch = false
			a.searchHandle.Focus(c)
		}
		if in.Shortcut(0, ui.KeyEscape) {
			a.searchOpen = false
			a.searchQuery = ""
		}
		if a.searchQuery != "" {
			clear := ui.ButtonBase(c.Key("clear")).Size(20, 20).Radius(6).Center().Label(a.tr("search.clear"))
			if clear.Hovered() {
				clear.Background(p.chip)
			}
			clear.Children(func() { ui.Icon(c, iconX).FontSize(12).TextColor(p.muted) })
			if clear.Clicked() {
				a.searchQuery = ""
				a.focusSearch = true
			}
		}
	})
}

// taskMatchesSearch reports whether the task matches the search query.
func (a *app) taskMatchesSearch(t *Task) bool {
	if a.searchQuery == "" {
		return true
	}
	query := strings.ToLower(a.searchQuery)
	if strings.Contains(strings.ToLower(t.Title), query) {
		return true
	}
	for _, s := range t.Subtasks {
		if strings.Contains(strings.ToLower(s.Title), query) {
			return true
		}
	}
	return false
}

// dueDateButton shows the task's remind time with clock icon.
func (a *app) dueDateButton(c *ui.Context, t *Task) {
	p := a.pal
	m := a.m

	if t.RemindAt == nil {
		return
	}
	text := t.RemindAt.Format("15:04")
	col := p.muted
	if t.RemindAt.Before(a.now()) && !t.Done {
		col = p.red
	}

	b := ui.ButtonBase(c.Key("time")).Padding(2, 6).Gap(3).Radius(6).AlignItems(ui.Center).
		Label(a.tr("remind.at")).Shrink(0)
	if b.Hovered() {
		b.Background(p.chip)
	}
	b.Children(func() {
		ui.Icon(c, iconClock).FontSize(m.small).TextColor(col)
		ui.Text(c, text).FontSize(m.small).TextColor(col)
	})
	if b.Clicked() {
		a.openTaskComposer(t)
	}
}

// formatDate formats a date as "Jan 2" or "1月2日".
func (a *app) formatDate(t time.Time) string {
	lang := a.data.Settings.Language
	if lang == langZh {
		return t.Format("1月2日")
	}
	return t.Format("Jan 2")
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func clamp(v, lo, hi float32) float32 { return max(lo, min(v, hi)) }
