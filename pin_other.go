//go:build !darwin

package main

import "github.com/egoist/mygo"

// pinToDesktop keeps the window in place and below the others where the
// system has no level for desktop widgets.
func pinToDesktop(win *mygo.Window) (unpin func()) {
	win.SetAlwaysOnTop(false)
	win.SetMovable(false)
	win.SetResizable(false)
	return func() {
		win.SetMovable(true)
		win.SetResizable(true)
	}
}

func keepPinned(*mygo.Window) {}
