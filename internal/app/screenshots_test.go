package app

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestScreenshots renders the README's pictures into docs/screenshots:
//
//	DIDA_SCREENSHOTS=1 go test ./internal/app -run TestScreenshots
//
// The tester draws no system glass, so each view is laid over a soft
// backdrop standing in for the desktop.
func TestScreenshots(t *testing.T) {
	if os.Getenv("DIDA_SCREENSHOTS") == "" {
		t.Skip("set DIDA_SCREENSHOTS=1 to render the README's screenshots")
	}
	registerFonts()
	dir := filepath.Join("..", "..", "docs", "screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	shots := []struct {
		name string
		set  func(a *app)
	}{
		{"list", func(a *app) {}},
		{"accent-blue", func(a *app) {
			a.data.Settings.Accent = "blue"
			a.data.Settings.Title = "clock"
			a.data.Settings.Language = langEn
			a.data.Groups[0].Name, a.data.Groups[1].Name = "Work", "Life"
			a.data.Tasks[0].Title = "Calibrate the ship"
			a.data.Tasks[0].Subtasks[0].Title = "Check the fuel"
			a.data.Tasks[0].Subtasks[1].Title = "Confirm the docking angle"
			a.data.Tasks[1].Title = "Send the data home"
			a.data.Tasks[2].Title = "Call Murph at 9:30"
		}},
		{"accent-purple", func(a *app) { a.data.Settings.Accent = "purple" }},
		{"settings", func(a *app) {
			a.data.Settings.Accent = "blue"
			a.page = pageSettings
		}},
	}
	for _, s := range shots {
		a, _, tt := testApp(t)
		tt.SetScale(2)
		tt.SetVibrancy(true)
		a.data.Tasks[0].Subtasks[0].Done = true
		a.data.Tasks[1].Done = true
		s.set(a)
		for range 6 {
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
		}
		tt.Frame()
		if err := writeShot(filepath.Join(dir, s.name+".png"), tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

// writeShot lays img over a gradient, rounded as the window is.
func writeShot(path string, img *image.RGBA) error {
	b := img.Bounds()
	out := image.NewRGBA(b)
	from, to := color.RGBA{232, 236, 248, 255}, color.RGBA{246, 236, 242, 255}
	for y := range b.Dy() {
		for x := range b.Dx() {
			t := float64(x+y) / float64(b.Dx()+b.Dy())
			out.Set(x, y, color.RGBA{
				uint8(float64(from.R)*(1-t) + float64(to.R)*t),
				uint8(float64(from.G)*(1-t) + float64(to.G)*t),
				uint8(float64(from.B)*(1-t) + float64(to.B)*t), 255,
			})
		}
	}
	draw.Draw(out, b, img, b.Min, draw.Over)
	// Round the corners as the window's, 24 DIPs at scale 2.
	const r = 48
	for y := range b.Dy() {
		for x := range b.Dx() {
			cx, cy := -1, -1
			switch {
			case x < r && y < r:
				cx, cy = r, r
			case x >= b.Dx()-r && y < r:
				cx, cy = b.Dx()-r, r
			case x < r && y >= b.Dy()-r:
				cx, cy = r, b.Dy()-r
			case x >= b.Dx()-r && y >= b.Dy()-r:
				cx, cy = b.Dx()-r, b.Dy()-r
			}
			if cx >= 0 && (x-cx)*(x-cx)+(y-cy)*(y-cy) > r*r {
				out.Set(x, y, color.Transparent)
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, out)
}
