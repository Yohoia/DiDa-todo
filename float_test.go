package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBallBreathesAndRespectsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "breathing", true: "reduced-motion"}[reduced], func(t *testing.T) {
			a, _, _ := testApp(t)
			a.data.Settings.Accent = "blue"
			tt := ui.NewTester(a.floatView, ballSize, ballSize)
			tt.SetPreferences(ui.Preferences{ReduceMotion: reduced})
			tt.Move(-10, -10)
			tt.Advance(4 * time.Second)
			tt.Frame()
			rest := bytes.Clone(tt.Image().Pix)
			tt.Advance(2 * time.Second)
			tt.Frame()
			unchanged := bytes.Equal(rest, tt.Image().Pix)
			if reduced && !unchanged {
				t.Fatal("reduced motion should keep the ball still")
			}
			if !reduced && unchanged {
				t.Fatal("the breathing shadow should change over its cycle")
			}
			if !tt.HasText("3") {
				t.Fatal("breathing should preserve the remaining-task count")
			}
		})
	}
}

func TestFloaterHoverDoesNotDrawClippedTooltip(t *testing.T) {
	a, _, _ := testApp(t)
	tt := ui.NewTester(a.floatView, ballSize, ballSize)
	tt.Move(ballSize/2, ballSize/2)
	tt.Advance(time.Second)
	tt.Frame()
	if tt.HasText(a.tr("float.tip")) {
		t.Fatal("hover draws a tooltip inside the tiny floater window, where its shadow is clipped into a horizontal line")
	}
}
