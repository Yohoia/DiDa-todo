// DiDa is a to-do list on a pane of frosted glass that floats over the
// desktop, written with MyGo's native UI.
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	windowW = 380
	windowH = 560
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running DiDa shows itself
	}
	registerFonts()

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	st := newStore(filepath.Join(dir, "dida.json"), languageFor(mygo.App.PreferredLanguages()))
	data, loadErr := st.load()
	a := newApp(data, st)
	if loadErr != nil {
		log.Println("load:", loadErr)
		a.notice = loadErr.Error()
	}
	// Start in the saved appearance, without a flash of the other one.
	mygo.Theme.SetSource(themeSource(data.Settings.Appearance))
	a.openAtLogin = mygo.App.OpenAtLogin()
	a.onSettings = a.applyToSystem
	a.onShortcut = a.registerNewShortcut
	a.onLogin = func(v bool) {
		if err := mygo.App.SetOpenAtLogin(v); err != nil {
			log.Println("login item:", err)
			a.openAtLogin = mygo.App.OpenAtLogin()
		}
		a.syncTrayMenu()
	}

	mygo.App.OnSecondInstance(func([]string, string) { a.showWindow() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnQuit(func() { st.flush(a.data) })
	// A click on the Dock icon brings the window back.
	mygo.App.OnActivate(func(bool) {
		if a.win != nil && !a.win.IsVisible() {
			a.showWindow()
		}
	})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) ready() {
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "DiDa",
		Width:             windowW,
		Height:            windowH,
		MinWidth:          320,
		MinHeight:         380,
		StateKey:          "main",
		Frameless:         true,
		Transparent:       true,
		Vibrancy:          glassFor(a.data.Settings.Glass),
		VibrancyTint:      tintCSS(accentByName(a.data.Settings.Accent)),
		CornerRadius:      24,
		AlwaysOnTop:       a.data.Settings.AlwaysOnTop,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Content:           ui.View(a.view),
	})
	// Keep the glass frosted the same way whether or not DiDa is in front.
	a.win.SetActiveAppearance(true)
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.win.Hide()
		}
	})

	a.schedule = func(d time.Duration, fn func()) {
		time.AfterFunc(d, func() { a.win.Update(fn) })
	}
	a.promoteDue() // tasks that were waiting when DiDa last quit

	a.setupTray()
	a.registerShortcut(a.data.Settings.Shortcut)
}

func themeSource(appearance string) mygo.ThemeSource {
	switch appearance {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}

func glassFor(glass string) mygo.Vibrancy {
	if glass == "clear" {
		return mygo.VibrancyGlassClear
	}
	return mygo.VibrancyGlass
}

// applyToSystem makes the window and the tray follow the settings.
func (a *app) applyToSystem() {
	s := a.data.Settings
	if mygo.Theme.Source() != themeSource(s.Appearance) {
		mygo.Theme.SetSource(themeSource(s.Appearance))
	}
	if a.win != nil && a.glass != s.Glass {
		a.glass = s.Glass
		a.win.SetVibrancy(glassFor(s.Glass))
	}
	if a.win != nil && a.accent != s.Accent {
		a.accent = s.Accent
		if err := a.win.SetVibrancyTint(tintCSS(accentByName(s.Accent))); err != nil {
			log.Println("tint:", err)
		}
	}
	if a.lang != s.Language {
		a.lang = s.Language
		a.rebuildTrayMenu()
	}
}

func (a *app) openSettings() {
	a.showWindow()
	a.win.Update(func() {
		if a.page != pageSettings {
			a.togglePage()
		}
	})
}

func (a *app) showWindow() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
}

func (a *app) hideWindow() {
	if a.win != nil {
		a.win.Hide()
	}
}

func (a *app) toggleWindow() {
	if a.win == nil {
		return
	}
	if a.win.IsVisible() && a.win.IsFocused() {
		a.win.Hide()
	} else {
		a.showWindow()
	}
}

// ---- tray ----

var shortcutChoices = []struct{ label, acc string }{
	{"⌥ Space", "Alt+Space"},
	{"⌃ Space", "Ctrl+Space"},
	{"⌥⌘ D", "Alt+Cmd+D"},
	{"⇧⌘ D", "Shift+Cmd+D"},
	{"不使用", ""},
}

func (a *app) setupTray() {
	a.glass = a.data.Settings.Glass
	a.accent = a.data.Settings.Accent
	a.lang = a.data.Settings.Language
	a.rebuildTrayMenu()

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "dida",
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "DiDa",
	})
	if err != nil {
		log.Println("tray:", err)
		return
	}
	a.tray = tray
	// A click shows and hides the window; a right click opens the menu,
	// which is set only while it shows so that clicks reach OnClick.
	tray.OnClick(a.toggleWindow)
	tray.OnRightClick(func() {
		tray.SetMenu(a.trayMenu)
		defer tray.SetMenu(nil)
		tray.PopUpMenu()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
}

// rebuildTrayMenu makes the tray's menu in the language of the settings.
func (a *app) rebuildTrayMenu() {
	s := a.data.Settings
	var shortcutItems []*mygo.MenuItem
	for _, ch := range shortcutChoices {
		label := ch.label
		if ch.acc == "" {
			label = a.tr("shortcut.none")
		}
		shortcutItems = append(shortcutItems, &mygo.MenuItem{
			ID:      "sc:" + ch.acc,
			Label:   label,
			Type:    mygo.MenuItemRadio,
			Checked: ch.acc == s.Shortcut,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.win.Update(func() { a.setShortcut(ch.acc) })
			},
		})
	}
	a.trayMenu = mygo.NewMenu([]*mygo.MenuItem{
		{Label: a.tr("tray.toggle"), Click: func(*mygo.MenuItem, *mygo.Window) { a.toggleWindow() }},
		{Label: a.tr("tray.add"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.showWindow()
			a.win.Update(func() {
				a.page = pageList
				a.openComposer("")
			})
		}},
		{Label: a.tr("tray.settings"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		mygo.Separator(),
		{ID: "pin", Label: a.tr("pin"), Type: mygo.MenuItemCheckbox, Checked: s.AlwaysOnTop,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				v := item.Checked
				a.win.Update(func() { a.setAlwaysOnTop(v) })
			}},
		{Label: a.tr("shortcut"), Submenu: shortcutItems},
		{ID: "login", Label: a.tr("login"), Type: mygo.MenuItemCheckbox, Checked: a.openAtLogin,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				v := item.Checked
				a.win.Update(func() { a.setOpenAtLogin(v) })
			}},
		mygo.Separator(),
		{Label: a.tr("tray.quit"), Role: mygo.RoleQuit},
	})
}

// syncTrayMenu checks the tray's items as the settings are.
func (a *app) syncTrayMenu() {
	if a.trayMenu == nil {
		return
	}
	s := a.data.Settings
	if it := a.trayMenu.ItemByID("pin"); it != nil {
		it.SetChecked(s.AlwaysOnTop)
	}
	if it := a.trayMenu.ItemByID("login"); it != nil {
		it.SetChecked(a.openAtLogin)
	}
	for _, ch := range shortcutChoices {
		if it := a.trayMenu.ItemByID("sc:" + ch.acc); it != nil {
			it.SetChecked(ch.acc == s.Shortcut)
		}
	}
}

// ---- global shortcut ----

func (a *app) registerShortcut(acc string) bool {
	if acc == "" {
		return true
	}
	if err := mygo.GlobalShortcut.Register(acc, a.toggleWindow); err != nil {
		log.Println("shortcut:", err)
		a.notice = a.tr("shortcut.taken", acc)
		if a.win != nil {
			a.win.Invalidate()
		}
		return false
	}
	return true
}

func (a *app) registerNewShortcut(acc string) {
	old := a.data.Settings.Shortcut
	if old == acc {
		return
	}
	if old != "" {
		mygo.GlobalShortcut.Unregister(old)
	}
	if !a.registerShortcut(acc) {
		a.registerShortcut(old)
		acc = old
	}
	a.data.Settings.Shortcut = acc
	a.syncTrayMenu()
	a.save()
}

// trayIcon draws a checked box, black on transparent for macOS to tint,
// at 36×36 pixels for an 18-point icon on Retina menu bars.
func trayIcon() []byte {
	const n = 36
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	// Signed distance to a rounded square's outline, and to the check.
	box := func(x, y float64) float64 {
		const c, half, r = 18.0, 13.0, 5.0
		dx := math.Abs(x-c) - (half - r)
		dy := math.Abs(y-c) - (half - r)
		out := math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
		return math.Abs(out) - 1.6
	}
	seg := func(x, y, ax, ay, bx, by float64) float64 {
		px, py := x-ax, y-ay
		vx, vy := bx-ax, by-ay
		t := math.Max(0, math.Min(1, (px*vx+py*vy)/(vx*vx+vy*vy)))
		return math.Hypot(px-vx*t, py-vy*t)
	}
	check := func(x, y float64) float64 {
		return math.Min(seg(x, y, 11.5, 18.5, 16, 23), seg(x, y, 16, 23, 25, 12.5)) - 1.9
	}
	for y := range n {
		for x := range n {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			d := math.Min(box(fx, fy), check(fx, fy))
			alpha := math.Max(0, math.Min(1, 0.5-d))
			if alpha > 0 {
				img.SetNRGBA(x, y, color.NRGBA{A: uint8(alpha * 255)})
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
