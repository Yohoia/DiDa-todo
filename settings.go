package main

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// settingsView is the settings page, which takes the list's place.
func (a *app) settingsView(c *ui.Context) {
	s := a.data.Settings
	ui.Scroll(c.Key("settings-scroll")).Grow(1).Basis(0).Scrollbars(false).Children(func() {
		ui.Column(c.Key("settings")).FillWidth().Gap(6).Padding(2, 0, 14, 0).Children(func() {
			a.section(c, "sec.display", func() {
				a.segmentRow(c, "language", &s.Language, []string{langZh, langEn}, []string{"中文", "English"})
				a.divider(c)
				a.segmentRow(c, "scale", &s.Scale, []string{"compact", "default", "large"},
					[]string{"scale.compact", "scale.default", "scale.large"})
			})
			a.section(c, "sec.look", func() {
				a.accentRow(c)
				a.divider(c)
				a.segmentRow(c, "glass", &s.Glass, []string{"frosted", "clear"}, []string{"glass.frosted", "glass.clear"})
				a.divider(c)
				a.transparencyRow(c)
			})
			a.section(c, "float", func() {
				a.segmentRow(c, "float", &s.Float, []string{floatBall, floatIcon}, []string{"float.ball", "float.icon"})
				a.divider(c)
				away := s.DimAway
				a.switchRow(c, "dim.away", &away, func() {
					s.DimAway = away
					a.save()
				})
				if s.DimAway {
					a.divider(c)
					a.dimLevelRow(c)
				}
			})
			a.section(c, "sec.general", func() {
				desk := s.Pinned
				a.switchRow(c, "desk", &desk, func() { a.setPinned(desk) })
				a.divider(c)
				pin := s.AlwaysOnTop && !s.Pinned
				a.switchRow(c, "pin", &pin, func() { a.setAlwaysOnTop(pin) })
				a.divider(c)
				login := a.openAtLogin
				a.switchRow(c, "login", &login, func() { a.setOpenAtLogin(login) })
				a.divider(c)
				a.shortcutRow(c)
			})
		})
	})
	a.settingsFooter(c)
}

// repoURL is DiDa's home on GitHub.
const repoURL = "https://github.com/Yohoia/DiDa-todo"

// settingsFooter is © 2026 DiDa at the bottom left, and a link to GitHub
// at the bottom right.
func (a *app) settingsFooter(c *ui.Context) {
	p := a.pal
	ui.Row(c.Key("footer")).FillWidth().Height(30).Padding(0, 2).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "©2026 DiDa").FontSize(a.m.small).TextColor(p.faint).Grow(1)
		gh := ui.ButtonBase(c.Key("github")).Size(24, 24).Radius(7).Center().Label(a.tr("github")).
			Tooltip(a.tr("github")).Cursor(ui.CursorPointer)
		col := p.faint
		if gh.Hovered() {
			gh.Background(p.chip)
			col = p.text
		}
		gh.Children(func() { ui.Icon(c, iconGitHub).FontSize(15).TextColor(col) })
		if gh.Clicked() {
			c.OpenURL(repoURL)
		}
	})
}

// section is a titled card of rows.
func (a *app) section(c *ui.Context, key string, rows func()) {
	p := a.pal
	ui.Column(c.Key(key)).FillWidth().Gap(5).Children(func() {
		ui.Text(c, a.tr(key)).FontSize(a.m.small).FontWeight(600).TextColor(p.muted).Margin(8, 4, 0, 4)
		ui.Column(c.Key("card")).FillWidth().Padding(2, 12).Radius(12).Background(p.card).Border(1, p.cardBorder).
			Children(rows)
	})
}

func (a *app) divider(c *ui.Context) {
	ui.Box(c).FillWidth().Height(1).Background(a.pal.divider)
}

// settingRow is a row with a label on the left and a control on the right.
func (a *app) settingRow(c *ui.Context, key string, control func()) {
	ui.Row(c.Key(key)).FillWidth().MinHeight(40).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, a.tr(key)).FontSize(a.m.task).TextColor(a.pal.text).Grow(1).SingleLine()
		control()
	})
}

// segmentRow chooses one of values with a small segmented control. Labels
// are string keys, or text as they are.
func (a *app) segmentRow(c *ui.Context, key string, value *string, values, labels []string) {
	p := a.pal
	a.settingRow(c, key, func() {
		sel := 0
		for i, v := range values {
			if v == *value {
				sel = i
			}
		}
		seg := ui.SegmentedBase(c.Key("seg"), &sel, len(values))
		seg.Track.Padding(2).Radius(8).Background(p.track).Label(a.tr(key)).Shrink(0).Children(func() {
			for i := range values {
				label := labels[i]
				if _, ok := strs[label]; ok {
					label = a.tr(label)
				}
				s := seg.Segment(i).Padding(3, 9).Radius(6).Label(label)
				if i == sel {
					s.Background(p.segSel).Shadow(0, 1, 2, 0, p.segShadow)
				}
				s.Transition(ui.ElementTransition{Colors: true, Shadows: true, Duration: 150 * time.Millisecond})
				s.Children(func() {
					t := ui.Text(c, label).FontSize(a.m.small).SingleLine()
					if i == sel {
						t.TextColor(p.text).FontWeight(600)
					} else {
						t.TextColor(p.muted)
					}
				})
			}
		})
		if values[sel] != *value {
			*value = values[sel]
			a.settingsChanged()
		}
	})
}

// accentRow picks the theme color among dots in a rounded tray, the chosen
// one in a pale square.
func (a *app) accentRow(c *ui.Context) {
	p := a.pal
	s := a.data.Settings
	ui.Column(c.Key("accent")).FillWidth().Gap(8).Padding(9, 0, 10, 0).Children(func() {
		ui.Text(c, a.tr("accent")).FontSize(a.m.task).TextColor(p.text)
		ui.Row(c.Key("dots")).FillWidth().Padding(4).Radius(12).Background(p.chip).Justify(ui.SpaceBetween).
			Label(a.tr("accent")).Children(func() {
			for _, ac := range accents {
				chosen := ac.name == s.Accent
				dot := ac.light
				if p.dark {
					dot = ac.dark
				}
				var ring ui.Color
				if ac.swatch.A != 0 {
					dot, ring = ac.swatch, ui.RGBA(60, 62, 72, 0.22)
				}
				b := ui.ButtonBase(c.Key(ac.name)).Size(30, 30).Radius(9).Center().Label(a.tr(ac.key)).Tooltip(a.tr(ac.key))
				switch {
				case chosen:
					b.Background(p.segSel).Border(1, p.cardBorder).Shadow(0, 1, 3, 0, p.segShadow)
				case b.Hovered():
					b.Background(p.chipHover)
				}
				b.Transition(ui.ElementTransition{Colors: true, Shadows: true, Duration: 150 * time.Millisecond})
				scale := float32(1)
				if b.Pressed() {
					scale = 0.9
				}
				b.AnimatePose(ui.Pose{Scale: scale}, ui.Snappy)
				b.Children(func() {
					d := ui.Box(c).Size(15, 15).Radius(7.5).Background(dot)
					if ring.A != 0 {
						d.Border(1, ring)
					}
				})
				if b.Clicked() && !chosen {
					s.Accent = ac.name
					a.settingsChanged()
				}
			}
		})
	})
}

// transparencyRow sets how much of the desktop shows through the glass.
func (a *app) transparencyRow(c *ui.Context) {
	p := a.pal
	s := a.data.Settings
	ui.Column(c.Key("transparency")).FillWidth().Gap(4).Padding(9, 0, 8, 0).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.tr("transparency")).FontSize(a.m.task).TextColor(p.text).Grow(1)
			ui.Textf(c, "%d%%", int(math.Round(s.Transparency*100))).FontSize(a.m.small).TextColor(p.muted)
		})
		v := s.Transparency * 100
		a.slider(c, "slider", &v, 10, 100, a.tr("transparency"))
		if nv := math.Round(v) / 100; nv != s.Transparency {
			s.Transparency = nv
			a.settingsChanged()
		}
	})
}

// dimLevelRow sets how far everything but the tasks fades while the
// pointer is away: the opacity it fades to.
func (a *app) dimLevelRow(c *ui.Context) {
	p := a.pal
	s := a.data.Settings
	ui.Column(c.Key("dim-level")).FillWidth().Gap(4).Padding(9, 0, 8, 0).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, a.tr("dim.level")).FontSize(a.m.task).TextColor(p.text).Grow(1)
			ui.Textf(c, "%d%%", int(math.Round(s.DimLevel*100))).FontSize(a.m.small).TextColor(p.muted)
		})
		v := s.DimLevel * 100
		a.slider(c, "slider", &v, 10, 90, a.tr("dim.level"))
		if nv := math.Round(v) / 100; nv != s.DimLevel {
			s.DimLevel = nv
			a.save()
		}
		ui.Text(c, a.tr("dim.hint")).FontSize(a.m.small - 0.5).TextColor(p.faint)
	})
}

// slider is DiDa's slider, in the accent.
func (a *app) slider(c *ui.Context, key string, v *float64, lo, hi float64, label string) {
	p := a.pal
	const thumb = 18
	sl := ui.SliderBase(c.Key(key), v, lo, hi).Step(1).FillWidth().Height(24).PaddingX(thumb / 2).Label(label)
	at := float32((*v - lo) / (hi - lo))
	hover := sl.Hovered() || sl.Pressed()
	sl.Draw(func(pt *ui.Painter, r ui.Rect) {
		x0, w := r.X+thumb/2, r.W-thumb
		cy := r.Y + r.H/2
		pt.Fill(ui.Rect{X: x0, Y: cy - 2, W: w, H: 4}, p.track, 2)
		pt.Fill(ui.Rect{X: x0, Y: cy - 2, W: w * at, H: 4}, p.accent, 2)
		x := x0 + w*at
		ring := p.segShadow
		if hover {
			ring = p.accent.Alpha(0.35)
		}
		pt.Fill(ui.Rect{X: x - thumb/2 - 1, Y: cy - thumb/2 - 1, W: thumb + 2, H: thumb + 2}, ring, thumb/2+1)
		pt.Fill(ui.Rect{X: x - thumb/2, Y: cy - thumb/2, W: thumb, H: thumb}, ui.Hex("#ffffff"), thumb/2)
	})
}

// switchRow is a setting turned on and off, drawn in the accent.
func (a *app) switchRow(c *ui.Context, key string, on *bool, changed func()) {
	p := a.pal
	before := *on
	ui.Row(c.Key(key)).FillWidth().MinHeight(40).Gap(10).AlignItems(ui.Center).Children(func() {
		// A click on the label toggles the switch too.
		label := ui.Text(c, a.tr(key)).FontSize(a.m.task).TextColor(p.text).Grow(1).SingleLine()
		if label.Clicked() {
			*on = !*on
		}
		sw := ui.SwitchBase(c.Key("switch"), on).Size(38, 22).Radius(11).Padding(2).Label(a.tr(key)).Shrink(0)
		bg := p.track
		if *on {
			bg = p.accent
		}
		sw.Background(sw.AnimateColor("bg", bg, ui.Animation{Duration: 160 * time.Millisecond}))
		x := float32(0)
		if *on {
			x = 16
		}
		sw.Children(func() {
			knob := ui.Box(c.Key("knob")).Size(18, 18).Radius(9).Background(ui.Hex("#ffffff")).
				Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.18))
			knob.Translate(knob.AnimateTo("x", x, ui.Snappy), 0)
		})
		if *on != before {
			changed()
		}
	})
}

func (a *app) shortcutRow(c *ui.Context) {
	p := a.pal
	s := a.data.Settings
	a.settingRow(c, "shortcut", func() {
		label := a.tr("shortcut.none")
		for _, ch := range shortcutChoices {
			if ch.acc == s.Shortcut && ch.acc != "" {
				label = ch.label
			}
		}
		b := ui.ButtonBase(c.Key("sc")).Padding(4, 8, 4, 10).Gap(4).Radius(8).AlignItems(ui.Center).
			Label(a.tr("shortcut")).Shrink(0)
		if b.Hovered() {
			b.Background(p.chipHover)
		} else {
			b.Background(p.chip)
		}
		b.Children(func() {
			ui.Text(c, label).FontSize(a.m.small).TextColor(p.text)
			ui.Icon(c, iconChevron).FontSize(10).TextColor(p.muted)
		})
		b.Menu(func(m *ui.Menu) {
			for _, ch := range shortcutChoices {
				l := ch.label
				if ch.acc == "" {
					l = a.tr("shortcut.none")
				}
				if m.Item(l).Radio(ch.acc == s.Shortcut).Chosen() {
					a.setShortcut(ch.acc)
				}
			}
		})
	})
}

// titleClock is the date the title bar can show instead of the logo, on
// one line in JetBrains Mono, as October 29, Thursday, renewed at midnight.
func (a *app) titleClock(c *ui.Context) {
	p := a.pal
	now := a.now()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	c.After(midnight.Sub(now) + time.Second)
	ui.Text(c.Key("clock"), formatDate(a.data.Settings.Language, now)).
		FontSize(a.m.task + 1.5).TextColor(p.title).SingleLine()
}

// settingsChanged applies and saves the settings after one changed.
func (a *app) settingsChanged() {
	a.applySettings()
	a.save()
}
