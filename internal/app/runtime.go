// DiDa is a to-do list on a pane of frosted glass that floats over the
// desktop, written with MyGo's native UI.
package app

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// trayIcon is DiDa's faceted D for the menu bar, from the Figma icon
// library: black on transparent, 36×36 pixels for 18 points on Retina, a
// template that macOS tints for light and dark menu bars.
//
//go:embed assets/tray-template.png
var trayIcon []byte

const (
	windowW = 380
	windowH = 560
)

// Run starts DiDa and its native event loop.
func Run() {
	mygo.App.SetName("DiDa")
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running DiDa shows itself
	}
	registerFonts()

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	if isolated := os.Getenv("DIDA_DATA_DIR"); isolated != "" {
		if !filepath.IsAbs(isolated) {
			log.Fatal("DIDA_DATA_DIR must be absolute")
		}
		dir = isolated
	}
	lang := languageFor(mygo.App.PreferredLanguages())
	st := newStore(filepath.Join(dir, "dida.json"), lang)
	data, err := st.load()
	if err != nil {
		log.Println("load task data:", err)
		mygo.App.WhenReady(func() {
			mygo.Dialog.Error(tr(lang, "data.openFailed"), tr(lang, "data.openFailedBody", dir))
			mygo.App.Quit()
		})
		if err := mygo.App.Run(); err != nil {
			log.Println(err)
		}
		return
	}
	a := newApp(data, st)
	a.configureAccount()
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
		if a.win != nil {
			a.win.Update(func() {
				a.refreshAccount(false)
				if !a.win.IsVisible() {
					a.showWindow()
				}
			})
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
		DisableMaximize:   true,
		DisableFullScreen: true,
		Content:           ui.View(a.view),
	})
	// Keep the glass frosted the same way whether or not DiDa is in front.
	a.win.SetActiveAppearance(true)
	// DiDa is a small pane, never a maximized window: a double click on
	// the title bar's empty space would zoom it to fill the screen.
	if a.win.IsMaximized() {
		a.win.Unmaximize()
		a.win.SetSize(windowW, windowH)
	}
	a.win.OnMaximize(func() {
		a.win.Unmaximize()
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.win.Hide()
		}
	})

	a.schedule = func(d time.Duration, fn func()) {
		time.AfterFunc(d, func() { a.win.Update(fn) })
	}
	a.setupFloater()
	a.onPin = func(v bool) {
		if v {
			a.unpin = pinToDesktop(a.win)
			return
		}
		if a.unpin != nil {
			a.unpin()
			a.unpin = nil
		}
		a.win.SetAlwaysOnTop(false)
	}
	if a.data.Settings.Pinned && !a.accountLocked() {
		a.unpin = pinToDesktop(a.win)
	}
	// Away, the window turns to the clear Liquid Glass of macOS 26, the
	// desktop bent through its rim, and drops its shadow, which would
	// outline the pane; the veil still covers the glass as it swaps, then
	// thins away. Back, it is the user's glass again.
	a.onAway = func(away bool) {
		v := glassFor(a.data.Settings.Glass)
		if away {
			v = mygo.VibrancyGlassClear
		}
		a.win.SetVibrancy(v)
		a.win.SetVibrancyTint(tintCSS(accentByName(a.data.Settings.Accent)))
		a.win.SetHasShadow(!away && !a.data.Settings.Pinned)
	}
	a.setAppMenu()
	a.promoteDue() // tasks that were waiting when DiDa last quit

	a.setupTray()
	a.registerShortcut(a.data.Settings.Shortcut)
	a.win.OnFocus(func() { a.win.Update(func() { a.refreshAccount(false) }) })
	a.startAccount()
}

// setAppMenu is the menu bar's, in the language of the settings, with
// Settings… on ⌘, in the app's menu.
func (a *app) setAppMenu() {
	open := func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "DiDa", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout, Label: a.tr("menu.about")},
			mygo.Separator(),
			{Label: a.tr("menu.settings"), Accelerator: "CmdOrCtrl+,", Click: open},
			mygo.Separator(),
			{Role: mygo.RoleHide, Label: a.tr("menu.hide")},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: a.tr("tray.quit")},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: a.tr("menu.window"), Submenu: []*mygo.MenuItem{
			{Label: a.tr("tray.shrink"), Accelerator: "CmdOrCtrl+M", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.win.Update(func() {
					if !a.collapsed {
						a.shrink()
					}
				})
			}},
			{Label: a.tr("desk"), Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.win.Update(func() { a.setPinned(!a.data.Settings.Pinned) })
			}},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
	}))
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
		a.setAppMenu()
	}
}

func (a *app) openSettings() {
	a.showWindow()
	a.win.Update(func() {
		if a.page != pageSettings && !a.accountLocked() {
			a.togglePage()
		}
	})
}

func (a *app) showWindow() {
	if a.win == nil {
		return
	}
	if a.collapsed {
		a.expand()
		return
	}
	a.win.Show()
	a.win.Update(func() { a.refreshAccount(false) })
	if a.data.Settings.Pinned && !a.accountLocked() {
		// A widget shows where it is, on the desktop, without taking the
		// keyboard from the app in front.
		keepPinned(a.win)
		return
	}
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
	if a.collapsed {
		a.expand()
		return
	}
	if a.data.Settings.Pinned && !a.accountLocked() {
		// A widget stays on the desktop: the shortcut gives it the
		// keyboard there, to type a task, without raising it over apps.
		a.win.Show()
		keepPinned(a.win)
		a.win.Focus()
		mygo.App.Focus()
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
		Icon:           trayIcon,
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
				if a.accountLocked() {
					return
				}
				a.page = pageList
				a.openComposer("")
			})
		}},
		{Label: a.tr("tray.settings"), Click: func(*mygo.MenuItem, *mygo.Window) { a.openSettings() }},
		{Label: a.tr("tray.shrink"), Click: func(*mygo.MenuItem, *mygo.Window) {
			a.win.Update(func() {
				if !a.collapsed {
					a.shrink()
				}
			})
		}},
		mygo.Separator(),
		{ID: "desk", Label: a.tr("desk"), Type: mygo.MenuItemCheckbox, Checked: s.Pinned,
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				v := item.Checked
				a.win.Update(func() { a.setPinned(v) })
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
	if it := a.trayMenu.ItemByID("desk"); it != nil {
		it.SetChecked(s.Pinned)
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
