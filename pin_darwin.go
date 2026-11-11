//go:build darwin

package main

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

// Pinning DiDa to the desktop follows what macOS does with its own desktop
// widgets: the window sits just above the desktop's icons, under every
// app's windows, on every Space; it stays put through Mission Control,
// Show Desktop, Hide (⌘H) and ⌘`, and cannot be dragged or resized until
// it is unpinned.

// NSWindowCollectionBehavior
const (
	behaviorCanJoinAllSpaces = 1 << 0
	behaviorStationary       = 1 << 4
	behaviorIgnoresCycle     = 1 << 6
	behaviorFullScreenNone   = 1 << 9
)

// kCGDesktopIconWindowLevelKey, for CGWindowLevelForKey.
const desktopIconLevelKey = 18

var (
	cgWindowLevelForKey func(key int32) int32

	selSetLevel              = objc.RegisterName("setLevel:")
	selLevel                 = objc.RegisterName("level")
	selSetCollectionBehavior = objc.RegisterName("setCollectionBehavior:")
	selCollectionBehavior    = objc.RegisterName("collectionBehavior")
	selSetCanHide            = objc.RegisterName("setCanHide:")
	selSetHidesOnDeactivate  = objc.RegisterName("setHidesOnDeactivate:")
	selSetExcludedFromMenu   = objc.RegisterName("setExcludedFromWindowsMenu:")
	selOrderBack             = objc.RegisterName("orderBack:")
	selOrderFront            = objc.RegisterName("orderFrontRegardless")
)

func init() {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err == nil {
		purego.RegisterLibFunc(&cgWindowLevelForKey, cg, "CGWindowLevelForKey")
	}
}

// keepPinned puts a pinned window back at the desktop's level, as showing
// it again orders it front.
func keepPinned(win *mygo.Window) {
	mygo.RunOnMain(func() {
		w := objc.ID(win.NativeHandle())
		if w == 0 {
			return
		}
		level := int32(-2147483623)
		if cgWindowLevelForKey != nil {
			level = cgWindowLevelForKey(desktopIconLevelKey)
		}
		w.Send(selSetLevel, int(level)+1)
		w.Send(selOrderBack, 0)
	})
}

// desktopPin holds what the window was before it was pinned, to put back.
type desktopPin struct {
	level    int
	behavior uint
}

// pinToDesktop makes win a desktop widget, and returns what unpins it.
func pinToDesktop(win *mygo.Window) (unpin func()) {
	var saved desktopPin
	mygo.RunOnMain(func() {
		w := objc.ID(win.NativeHandle())
		if w == 0 {
			return
		}
		saved.level = objc.Send[int](w, selLevel)
		saved.behavior = objc.Send[uint](w, selCollectionBehavior)

		level := int32(-2147483623) // kCGDesktopIconWindowLevel, should the lookup fail
		if cgWindowLevelForKey != nil {
			level = cgWindowLevelForKey(desktopIconLevelKey)
		}
		w.Send(selSetLevel, int(level)+1)
		w.Send(selSetCollectionBehavior, uint(behaviorCanJoinAllSpaces|behaviorStationary|behaviorIgnoresCycle|behaviorFullScreenNone))
		w.Send(selSetCanHide, false)
		w.Send(selSetHidesOnDeactivate, false)
		w.Send(selSetExcludedFromMenu, true)
		w.Send(selOrderBack, 0)
	})
	win.SetMovable(false)
	win.SetResizable(false)
	win.SetHasShadow(false)
	return func() {
		mygo.RunOnMain(func() {
			w := objc.ID(win.NativeHandle())
			if w == 0 {
				return
			}
			w.Send(selSetLevel, saved.level)
			w.Send(selSetCollectionBehavior, saved.behavior)
			w.Send(selSetCanHide, true)
			w.Send(selSetExcludedFromMenu, false)
			w.Send(selOrderFront)
		})
		win.SetMovable(true)
		win.SetResizable(true)
		win.SetHasShadow(true)
	}
}
