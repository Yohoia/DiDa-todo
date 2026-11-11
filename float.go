package main

import (
	_ "embed"
	"log"
	"time"

	"github.com/egoist/mygo/ui"
)

// The floating forms DiDa can shrink to.
const (
	floatBall = "ball" // a round glass ball showing how many tasks are left
	floatIcon = "icon" // DiDa's app icon
)

const (
	ballSize = 58
	iconSize = 64
	// dragSlop is how far the pointer moves before a press drags the
	// floater rather than clicks it.
	dragSlop = 4
)

//go:embed assets/app-icon-256.png
var appIconPNG []byte

var appIcon = func() *ui.Bitmap {
	b, err := ui.DecodeBitmap(appIconPNG)
	if err != nil {
		log.Println("icon:", err)
	}
	return b
}()

// floatState is the floater's own: the press that may drag it.
type floatState struct {
	pressX, pressY float32 // where the press began, in the floater
	dragging       bool
}

// floatSize is the floater's size for the style chosen.
func floatSize(style string) int {
	if style == floatIcon {
		return iconSize
	}
	return ballSize
}

// floatView is the floater's window: a click opens DiDa again, a drag
// moves it, a right click offers its menu.
func (a *app) floatView(c *ui.Context) {
	base := c.Theme()
	s := a.data.Settings
	ac := accentByName(s.Accent)
	p := paletteFor(base.Dark, ac, s.Transparency)
	t := *base
	t.Font = textFamily
	c.SetTheme(&t)
	c.Root().Background(ui.Transparent)

	size := float32(floatSize(s.Float))
	body := ui.Box(c.Key("float")).Size(size, size).Center().Cursor(ui.CursorPointer).
		Label(a.tr("float.open")).Tooltip(a.tr("float.tip"))
	body.HandleInput(func(ev ui.InputEvent) bool { return a.floatInput(ev) })
	body.ContextMenu(func(m *ui.Menu) {
		if m.Item(a.tr("float.open")).Chosen() {
			a.later(a.expand)
		}
		if m.Item(a.tr("tray.add")).Chosen() {
			a.later(func() {
				a.expand()
				a.page = pageList
				a.openComposer("")
			})
		}
		m.Separator()
		if m.Item(a.tr("float.ball")).Radio(s.Float == floatBall).Chosen() {
			a.later(func() { a.setFloatStyle(floatBall) })
		}
		if m.Item(a.tr("float.icon")).Radio(s.Float == floatIcon).Chosen() {
			a.later(func() { a.setFloatStyle(floatIcon) })
		}
		m.Separator()
		if m.Item(a.tr("tray.quit")).Chosen() {
			a.later(a.quit)
		}
	})

	hover := body.Hovered()
	scale := float32(1)
	switch {
	case a.float.dragging:
		scale = 1.06
	case hover:
		scale = 1.04
	}
	body.AnimatePose(ui.Pose{Scale: scale}, ui.Snappy)

	left := a.data.leftToDo()
	body.Children(func() {
		if s.Float == floatIcon {
			ui.Image(c, appIcon).Size(size, size).Fit(ui.Contain).PassThrough()
			if left > 0 {
				a.floatBadge(c, p, left)
			}
			return
		}
		a.ball(c, p, size, left, hover)
	})

	for len(a.deferred) > 0 {
		fns := a.deferred
		a.deferred = nil
		for _, fn := range fns {
			fn()
		}
	}
}

// ball draws the glass ball: a frosted disc ringed by the share of today's
// tasks done, with the number left in the middle.
func (a *app) ball(c *ui.Context, p palette, size float32, left int, hover bool) {
	done, total := a.data.progress()
	share := float32(1)
	if total > 0 {
		share = float32(done) / float32(total)
	}
	fill := ui.RGBA(250, 250, 252, 0.78)
	rim := ui.RGBA(255, 255, 255, 0.9)
	track := p.accent.Alpha(0.16)
	if p.dark {
		fill, rim, track = ui.RGBA(40, 41, 48, 0.82), ui.RGBA(255, 255, 255, 0.18), ui.RGBA(255, 255, 255, 0.12)
	}
	if hover {
		fill = fill.Mix(p.accent, 0.08)
	}
	ui.Box(c.Key("disc")).Size(size-6, size-6).Radius(size).Center().Background(fill).
		Border(1, rim).Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, 0.18)).PassThrough().Children(func() {
		// The ring of progress, drawn around the inside of the rim.
		ui.Box(c.Key("ring")).Absolute().Top(3).Left(3).Right(3).Bottom(3).Radius(size).PassThrough().
			Border(3, ui.Color{}).BorderConicGradient(ui.ConicGradient{Stops: []ui.GradientStop{
			{Color: p.accent, At: 0}, {Color: p.accent, At: share}, {Color: track, At: share}, {Color: track, At: 1},
		}})
		if left > 0 {
			ui.Textf(c, "%d", left).FontSize(18).FontWeight(600).TextColor(p.text).PassThrough()
		} else {
			ui.Icon(c, iconCheck).FontSize(20).TextColor(p.accent).PassThrough()
		}
	})
}

// floatBadge is the count of tasks left on the icon's corner.
func (a *app) floatBadge(c *ui.Context, p palette, n int) {
	label := "99+"
	if n < 100 {
		label = itoa(n)
	}
	ui.Box(c.Key("badge")).Absolute().Top(2).Right(2).MinWidth(18).Height(18).Padding(0, 5).Radius(9).
		Center().Background(p.accent).Border(1.5, ui.RGBA(255, 255, 255, 0.9)).PassThrough().Children(func() {
		ui.Text(c, label).FontSize(10.5).FontWeight(600).TextColor(p.accentText).PassThrough()
	})
}

// floatInput moves the floater with the pointer once a press moves past
// the slop, and opens DiDa on a click.
func (a *app) floatInput(ev ui.InputEvent) bool {
	f := &a.float
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		f.pressX, f.pressY, f.dragging = ev.X, ev.Y, false
		return true
	case ui.InputPointerMove:
		if ev.Button != 0 {
			return false
		}
		dx, dy := ev.X-f.pressX, ev.Y-f.pressY
		if !f.dragging && dx*dx+dy*dy < dragSlop*dragSlop {
			return true
		}
		f.dragging = true
		if a.moveFloat != nil {
			a.moveFloat(dx, dy)
		}
		return true
	case ui.InputPointerUp:
		if ev.Button != 0 {
			return false
		}
		wasDrag := f.dragging
		f.dragging = false
		if ev.Canceled {
			return true
		}
		if wasDrag {
			if a.settleFloat != nil {
				a.settleFloat()
			}
			return true
		}
		a.later(a.expand)
		return true
	}
	return false
}

// ---- shrinking and expanding ----

// shrink hides DiDa's window and shows the floater in its place.
func (a *app) shrink() {
	if a.edit.key != "" {
		a.finishEdit(true)
	}
	a.resetSwipes()
	a.collapsed = true
	if a.onShrink != nil {
		a.onShrink()
	}
}

// expand hides the floater and shows DiDa's window again.
func (a *app) expand() {
	a.collapsed = false
	if a.onExpand != nil {
		a.onExpand()
	}
}

func (a *app) setFloatStyle(style string) {
	a.data.Settings.Float = style
	a.save()
	if a.onFloatStyle != nil {
		a.onFloatStyle()
	}
}

func (a *app) quit() {
	if a.onQuit != nil {
		a.onQuit()
	}
}

// ---- liquid glass while the pointer is away ----

// dimDelay is how long the pointer stays away before the window turns to
// liquid glass.
const dimDelay = 600 * time.Millisecond

// awayDim reports how faded everything but the tasks is, from the root's
// hover: 0 while the pointer is over the window or it is being used.
func (a *app) awayDim(c *ui.Context, root ui.Element) float32 {
	s := a.data.Settings
	inside := root.Hovered()
	busy := a.composerOpen || a.edit.key != "" || a.page == pageSettings || !s.DimAway
	now := a.now()
	if inside || busy {
		a.leftAt = time.Time{}
	} else if a.leftAt.IsZero() {
		a.leftAt = now
	}
	target := float32(0)
	if !a.leftAt.IsZero() {
		if away := now.Sub(a.leftAt); away >= dimDelay {
			target = 1
		} else {
			c.After(dimDelay - away)
		}
	}
	dim := root.AnimateTo("dim", target, ui.Animation{Duration: 420 * time.Millisecond, Ease: ui.EaseInOut})
	// The system's glass goes clear while away, as the veil thins.
	if away := target == 1; away != a.awayGlass {
		a.awayGlass = away
		if a.onAway != nil {
			a.onAway(away)
		}
	}
	return dim
}

// liquidRim is the light Liquid Glass catches along its edge, after
// Glasswork's light glass (github.com/kubai087/glasswork): a bright catch
// on the top left, a fainter one on the bottom right, and a soft band just
// inside the top, so the pane reads as a slab of clear glass. It leaves out
// Glasswork's hairline and dark shade, which outline the pane as a box over
// the desktop. k goes from 0 to 1 as the pointer leaves.
func liquidRim(e ui.Element, dark bool, k float32) {
	if k <= 0.01 {
		return
	}
	w := func(a float32) ui.Color { return ui.RGBA(255, 255, 255, a*k) }
	if dark {
		e.InsetShadow(1.5, 1.5, 2, -1, w(0.42)).
			InsetShadow(-1.5, -1.5, 2, -1, w(0.16)).
			InsetShadow(0, 8, 14, -8, w(0.14))
		return
	}
	e.InsetShadow(1.5, 1.5, 2, -1, w(0.9)).
		InsetShadow(-1.5, -1.5, 2, -1, w(0.5)).
		InsetShadow(0, 8, 14, -8, w(0.4)).
		InsetShadow(5, 0, 12, -8, w(0.16))
}

// chromeOpacity is the opacity of what is not a task as the window goes
// clear.
func (a *app) chromeOpacity() float32 {
	return 1 - a.dim*float32(1-a.data.Settings.DimLevel)
}

// veilOpacity is how much of the veil over the glass stays as the window
// goes clear: nearly none, leaving the system's clear glass, its blur and
// its rim, as Liquid Glass over the desktop.
func (a *app) veilOpacity() float32 {
	return 1 - a.dim
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
