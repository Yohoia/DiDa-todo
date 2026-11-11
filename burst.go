package main

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/ui"
)

// burst is the little spray of colored dots around a check box as a task
// is checked.
type burst struct {
	id       uint64
	x, y     float32 // its center, in window DIPs
	born     time.Time
	launched bool
	pieces   []burstPiece
}

type burstPiece struct {
	size, radius float32
	color        ui.Color
	to           ui.Pose
}

const burstLife = 700 * time.Millisecond

var burstColors = []ui.Color{
	ui.Hex("#ff7eb6"), ui.Hex("#ffb86b"), ui.Hex("#ffd84d"),
	ui.Hex("#7ee081"), ui.Hex("#6ec6ff"), ui.Hex("#a78bfa"),
}

// spawnBurst sprays dots around the rectangle r.
func (a *app) spawnBurst(r ui.Rect) {
	a.nextBurst++
	b := &burst{id: a.nextBurst, x: r.X + r.W/2, y: r.Y + r.H/2, born: a.now()}
	const n = 12
	for i := range n {
		angle := (float64(i) + rand.Float64()*0.6) / n * 2 * math.Pi
		dist := 15 + rand.Float64()*11
		size := float32(3 + rand.Float64()*2)
		radius := size / 2
		if i%3 == 0 {
			radius = 1 // a few little squares among the dots
		}
		b.pieces = append(b.pieces, burstPiece{
			size:   size,
			radius: radius,
			color:  burstColors[i%len(burstColors)],
			to: ui.Pose{
				X:      float32(math.Cos(angle) * dist),
				Y:      float32(math.Sin(angle) * dist),
				Scale:  0.5,
				Rotate: float32(rand.Float64()*180 - 90),
				Fade:   1,
			},
		})
	}
	a.bursts = append(a.bursts, b)
}

// burstLayer builds the bursts over the whole window, letting the pointer
// through, and drops those that are done.
func (a *app) burstLayer(c *ui.Context) {
	now := a.now()
	alive := a.bursts[:0]
	for _, b := range a.bursts {
		if now.Sub(b.born) < burstLife+200*time.Millisecond {
			alive = append(alive, b)
		}
	}
	clear(a.bursts[len(alive):])
	a.bursts = alive
	if len(a.bursts) == 0 {
		return
	}
	c.After(burstLife + 250*time.Millisecond)
	ui.Box(c.Key("fx")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().ZIndex(10).Children(func() {
		for _, b := range a.bursts {
			b.build(c)
		}
	})
}

// build shows the dots at the center in the first frame, then sends them
// out: a pose starts where the element was first posed.
func (b *burst) build(c *ui.Context) {
	group := ui.Box(c.Key(b.id)).Absolute().Left(b.x).Top(b.y).Size(1, 1).PassThrough()
	if !b.launched && group.Bounds().W > 0 {
		b.launched = true
	}
	if !b.launched {
		c.AnimationFrame()
	}
	group.Children(func() {
		for i, p := range b.pieces {
			e := ui.Box(c.Key(i)).Absolute().Left(-p.size/2).Top(-p.size/2).
				Size(p.size, p.size).Radius(p.radius).Background(p.color).PassThrough()
			pose := ui.Pose{}
			if b.launched {
				pose = p.to
			}
			e.AnimatePose(pose, ui.Animation{Duration: burstLife, Ease: ui.EaseOut})
		}
	})
}
