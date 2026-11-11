package main

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// floatMargin is how far from the screen's edge the floater rests.
const floatMargin = 12

// setupFloater makes the floater's window, hidden until DiDa shrinks: a
// small panel over every app and Space, which keeps the app in front out
// of the way, as a click on it does not take the keyboard from it.
func (a *app) setupFloater() {
	size := floatSize(a.data.Settings.Float)
	a.floatWin = mygo.NewWindow(mygo.WindowOptions{
		Title:             "DiDa",
		Width:             size,
		Height:            size,
		Hidden:            true,
		Panel:             true,
		Frameless:         true,
		Transparent:       true,
		DisableShadow:     true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Content:           ui.View(a.floatView),
	})
	a.floatWin.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			a.expand()
		}
	})

	a.onShrink = a.showFloater
	a.onExpand = a.hideFloater
	a.onFloatStyle = func() {
		size := floatSize(a.data.Settings.Float)
		x, y := a.floatWin.Position()
		a.floatWin.SetBounds(mygo.Rectangle{X: x, Y: y, Width: size, Height: size})
		a.floatWin.Invalidate()
	}
	a.onQuit = mygo.App.Quit
	a.moveFloat = func(dx, dy float32) {
		x, y := a.floatWin.Position()
		a.floatWin.SetPosition(x+int(math.Round(float64(dx))), y+int(math.Round(float64(dy))))
	}
	a.settleFloat = a.snapFloater
}

// showFloater hides the window and shows the floater where it was left,
// or at the window's top right corner the first time.
func (a *app) showFloater() {
	s := a.data.Settings
	size := floatSize(s.Float)
	x, y := s.FloatX, s.FloatY
	if x == 0 && y == 0 {
		b := a.win.Bounds()
		x, y = b.X+b.Width-size-8, b.Y+8
	}
	x, y = a.keepOnScreen(x, y, size)
	a.floatWin.SetBounds(mygo.Rectangle{X: x, Y: y, Width: size, Height: size})
	a.win.Hide()
	a.floatWin.ShowInactive()
	a.floatWin.Invalidate()
}

// hideFloater hides the floater and brings the window back.
func (a *app) hideFloater() {
	a.floatWin.Hide()
	a.win.Show()
	if a.data.Settings.Pinned {
		keepPinned(a.win)
		return
	}
	a.win.Focus()
	mygo.App.Focus()
}

// snapFloater moves the floater to the nearer side of its screen once it
// is let go, and keeps where it went.
func (a *app) snapFloater() {
	size := floatSize(a.data.Settings.Float)
	x, y := a.floatWin.Position()
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x + size/2, Y: y + size/2}).WorkArea
	if x+size/2 < area.X+area.Width/2 {
		x = area.X + floatMargin
	} else {
		x = area.X + area.Width - size - floatMargin
	}
	x, y = a.keepOnScreen(x, y, size)
	a.floatWin.SetPosition(x, y)
	a.data.Settings.FloatX, a.data.Settings.FloatY = x, y
	a.save()
}

// keepOnScreen holds a floater of size at x, y within the work area of the
// display nearest it.
func (a *app) keepOnScreen(x, y, size int) (int, int) {
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x + size/2, Y: y + size/2}).WorkArea
	x = max(area.X+floatMargin/2, min(x, area.X+area.Width-size-floatMargin/2))
	y = max(area.Y+floatMargin/2, min(y, area.Y+area.Height-size-floatMargin/2))
	return x, y
}
