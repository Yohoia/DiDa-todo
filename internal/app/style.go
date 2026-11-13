package app

import (
	_ "embed"
	"fmt"
	"log"

	"github.com/egoist/mygo/ui"
)

// The fonts DiDa ships, under the SIL Open Font License
// (resources/licenses): Great Vibes, by Robert Leuschke, for the logo, and
// JetBrains Mono for Latin text, numbers and the clock. Chinese falls back
// to the system's PingFang.
var (
	//go:embed assets/fonts/GreatVibes-Regular.ttf
	greatVibes []byte
	//go:embed assets/fonts/JetBrainsMono-Regular.ttf
	monoRegular []byte
	//go:embed assets/fonts/JetBrainsMono-Medium.ttf
	monoMedium []byte
	//go:embed assets/fonts/JetBrainsMono-SemiBold.ttf
	monoSemiBold []byte
)

const (
	titleFamily = "Great Vibes"
	monoFamily  = "JetBrains Mono"
	// textFamily draws Latin letters and digits in JetBrains Mono and
	// Chinese in PingFang.
	textFamily = monoFamily + ", PingFang SC"
)

func registerFonts() {
	for _, f := range []struct {
		data   []byte
		family string
	}{
		{greatVibes, titleFamily},
		{monoRegular, monoFamily},
		{monoMedium, monoFamily},
		{monoSemiBold, monoFamily},
	} {
		if err := ui.RegisterFont(f.data, f.family); err != nil {
			log.Println("font:", err)
		}
	}
}

// accent is a theme color the user can choose.
type accent struct {
	name  string // saved in the settings
	key   string // its name's string
	light ui.Color
	dark  ui.Color
	// swatch is the dot the settings show, when it is not the color
	// itself, as the default's off-white.
	swatch ui.Color
}

// defaultAccent is the neutral frosted off-white, which tints nothing.
const defaultAccent = "default"

// accents are the theme colors, in the order the settings show them.
var accents = []accent{
	{name: "blue", key: "accent.blue", light: ui.Hex("#3b5bdb"), dark: ui.Hex("#6b8afd")},
	{name: "purple", key: "accent.purple", light: ui.Hex("#7c3aed"), dark: ui.Hex("#a78bfa")},
	{name: "teal", key: "accent.teal", light: ui.Hex("#0f766e"), dark: ui.Hex("#2dd4bf")},
	{name: "orange", key: "accent.orange", light: ui.Hex("#c2410c"), dark: ui.Hex("#fb923c")},
	{name: "red", key: "accent.red", light: ui.Hex("#e11d48"), dark: ui.Hex("#fb7185")},
	{name: "pink", key: "accent.pink", light: ui.Hex("#db2777"), dark: ui.Hex("#f472b6")},
	{name: "amber", key: "accent.amber", light: ui.Hex("#b45309"), dark: ui.Hex("#fbbf24")},
	{name: defaultAccent, key: "accent.default", light: ui.Hex("#525866"), dark: ui.Hex("#c4c7cf"), swatch: ui.Hex("#f4f1ea")},
}

func accentByName(name string) *accent {
	if name == "graphite" {
		name = defaultAccent // its name before 0.2
	}
	for i := range accents {
		if accents[i].name == name {
			return &accents[i]
		}
	}
	return nil
}

// metrics are the sizes of the interface, which Settings.Scale chooses.
type metrics struct {
	title, tab, group, task, sub, small float32
	rowPadY, check, gap, subIndent      float32
	headerH                             float32
}

func metricsFor(scale string) metrics {
	switch scale {
	case "default":
		return metrics{title: 34, tab: 13.5, group: 14, task: 14.5, sub: 13.5, small: 12,
			rowPadY: 7, check: 17, gap: 10, subIndent: 27, headerH: 48}
	case "large":
		return metrics{title: 38, tab: 14.5, group: 15, task: 15.5, sub: 14.5, small: 12.5,
			rowPadY: 8, check: 18, gap: 11, subIndent: 29, headerH: 52}
	}
	return metrics{title: 30, tab: 12.5, group: 13, task: 13.5, sub: 12.5, small: 11,
		rowPadY: 5.5, check: 15, gap: 9, subIndent: 24, headerH: 42}
}

// palette is DiDa's colors over the glass, light or dark, in an accent.
type palette struct {
	dark                               bool
	text, muted, faint, title          ui.Color
	accent, accentText                 ui.Color
	track, segSel, segShadow           ui.Color
	checkBorder, checkBg               ui.Color
	rowHover, chip, chipHover          ui.Color
	composerBg, composerBorder         ui.Color
	card, cardBorder, divider          ui.Color
	handle, handleHover                ui.Color
	tint                               ui.Color // the veil over the glass
	amber, red, blue, gray, actionText ui.Color
}

// loginVisual keeps the reference layout's paper, ink and near-square controls
// together, while type size and accent continue to follow DiDa's settings.
type loginVisual struct {
	panel, rim, veil, ink, secondary, field, fieldBorder                  ui.Color
	buttonText, disabled, disabledText, disabledLink, error               ui.Color
	padX, padY, gap, heading, wordmark, body, small, controlH, headingGap float32
}

func (a *app) loginStyle(c *ui.Context) loginVisual {
	p := a.pal
	s := loginVisual{
		panel: ui.Hex("#FAF8F1").Alpha(0.87), rim: ui.Hex("#FFFFFF").Alpha(0.92),
		veil: ui.Hex("#FAF8F1").Alpha(0.08), ink: p.text, secondary: a.accountSecondary(),
		field: ui.Hex("#FFFEF9").Alpha(0.94), fieldBorder: p.text.Alpha(0.72),
		buttonText: ui.Hex("#FFFDF7"), disabled: p.text.Alpha(0.54),
		disabledText: ui.Hex("#FFFDF7"), disabledLink: p.text.Alpha(0.54),
		error: ui.Hex("#A33F35"), padX: 24, padY: 30, gap: 18,
		heading: 27, wordmark: 41, body: a.m.task, small: max(a.m.small, 12), controlH: 46, headingGap: 6,
	}
	if p.dark {
		s.panel, s.rim = ui.Hex("#20252A").Alpha(0.90), p.text.Alpha(0.28)
		s.veil, s.field = ui.Hex("#171C23").Alpha(0.38), ui.Hex("#20262D").Alpha(0.94)
		s.fieldBorder, s.buttonText = p.text.Alpha(0.60), ui.Hex("#20252A")
		s.disabled, s.disabledText, s.disabledLink = ui.Hex("#626973"), ui.Hex("#F3F0E9"), ui.Hex("#A5A9B1")
		s.error = ui.Hex("#FFAAA0")
	}
	_, height := c.Size()
	if height < 480 {
		s.padX, s.padY, s.gap = 20, 16, 10
		s.heading, s.wordmark, s.controlH, s.headingGap = 23, 34, 44, 0
	}
	return s
}

func paletteFor(dark bool, ac *accent, transparency float64) palette {
	p := basePalette(dark, ac, transparency)
	// The theme color tints the whole pane: the veil over the glass, the
	// tabs' track, the chips and the cards take a share of it, as a pale
	// wash in light mode and a deep one in dark mode. The default stays
	// the neutral frosted off-white.
	c := p.accent
	if ac.name == defaultAccent {
		return p
	}
	if dark {
		p.tint = p.tint.MixOklab(ac.light, 0.30)
		p.track = c.Alpha(0.12)
		p.chip = c.Alpha(0.14)
		p.chipHover = c.Alpha(0.22)
		p.rowHover = c.Alpha(0.10)
		p.card = c.Alpha(0.08)
		p.cardBorder = c.Alpha(0.14)
		p.composerBg = c.Alpha(0.10)
		p.composerBorder = c.Alpha(0.18)
		p.divider = c.Alpha(0.12)
		p.title = c.MixOklab(ui.Hex("#ffffff"), 0.35).Alpha(0.9)
	} else {
		p.tint = p.tint.MixOklab(c, 0.14)
		p.track = c.Alpha(0.10)
		p.chip = c.Alpha(0.10)
		p.chipHover = c.Alpha(0.17)
		p.rowHover = c.Alpha(0.07)
		p.card = ui.RGBA(255, 255, 255, 0.40).MixOklab(c, 0.06)
		p.cardBorder = c.Alpha(0.14)
		p.composerBg = ui.RGBA(255, 255, 255, 0.45).MixOklab(c, 0.06)
		p.composerBorder = c.Alpha(0.20)
		p.divider = c.Alpha(0.10)
		p.title = c.MixOklab(ui.Hex("#45464d"), 0.35).Alpha(0.85)
		p.segShadow = c.Alpha(0.12)
	}
	return p
}

// tintCSS is the tint of the system's glass in the theme color, in CSS.
func tintCSS(ac *accent) string {
	if ac == nil || ac.name == defaultAccent {
		return ""
	}
	l, d := ac.light, ac.dark
	return "light-dark(" + rgba(l, 0.22) + ", " + rgba(d, 0.20) + ")"
}

func rgba(c ui.Color, a float64) string {
	return fmt.Sprintf("rgba(%d, %d, %d, %.2f)", c.R, c.G, c.B, a)
}

func basePalette(dark bool, ac *accent, transparency float64) palette {
	// The veil over the glass: thicker as transparency goes down, so the
	// pane goes from barely there to nearly solid.
	veil := float32(0.06 + (1-transparency)*0.86)
	if dark {
		return palette{
			dark:           true,
			text:           ui.Hex("#dcdde2"),
			muted:          ui.Hex("#9a9ca5"),
			faint:          ui.RGBA(220, 222, 232, 0.34),
			title:          ui.RGBA(220, 222, 232, 0.72),
			accent:         ac.dark,
			accentText:     ui.Hex("#1c1c20"),
			track:          ui.RGBA(255, 255, 255, 0.07),
			segSel:         ui.RGBA(255, 255, 255, 0.16),
			segShadow:      ui.RGBA(0, 0, 0, 0.25),
			checkBorder:    ui.RGBA(220, 222, 232, 0.26),
			checkBg:        ui.RGBA(255, 255, 255, 0.04),
			rowHover:       ui.RGBA(255, 255, 255, 0.06),
			chip:           ui.RGBA(255, 255, 255, 0.09),
			chipHover:      ui.RGBA(255, 255, 255, 0.15),
			composerBg:     ui.RGBA(255, 255, 255, 0.08),
			composerBorder: ui.RGBA(255, 255, 255, 0.10),
			card:           ui.RGBA(255, 255, 255, 0.06),
			cardBorder:     ui.RGBA(255, 255, 255, 0.07),
			divider:        ui.RGBA(255, 255, 255, 0.07),
			handle:         ui.RGBA(220, 222, 232, 0.22),
			handleHover:    ui.RGBA(220, 222, 232, 0.45),
			tint:           ui.RGBA(30, 31, 36, veil),
			amber:          ui.Hex("#c98a2e"),
			red:            ui.Hex("#d65a50"),
			blue:           ui.Hex("#4f7fdc"),
			gray:           ui.Hex("#6e6e76"),
			actionText:     ui.Hex("#ffffff"),
		}
	}
	return palette{
		text:           ui.Hex("#45464d"),
		muted:          ui.Hex("#8e9098"),
		faint:          ui.RGBA(60, 62, 72, 0.32),
		title:          ui.RGBA(70, 72, 80, 0.74),
		accent:         ac.light,
		accentText:     ui.Hex("#ffffff"),
		track:          ui.RGBA(118, 120, 132, 0.11),
		segSel:         ui.RGBA(255, 255, 255, 0.82),
		segShadow:      ui.RGBA(0, 0, 0, 0.07),
		checkBorder:    ui.RGBA(60, 62, 72, 0.22),
		checkBg:        ui.RGBA(255, 255, 255, 0.32),
		rowHover:       ui.RGBA(255, 255, 255, 0.26),
		chip:           ui.RGBA(118, 120, 132, 0.11),
		chipHover:      ui.RGBA(118, 120, 132, 0.19),
		composerBg:     ui.RGBA(255, 255, 255, 0.42),
		composerBorder: ui.RGBA(255, 255, 255, 0.55),
		card:           ui.RGBA(255, 255, 255, 0.38),
		cardBorder:     ui.RGBA(255, 255, 255, 0.50),
		divider:        ui.RGBA(60, 62, 72, 0.08),
		handle:         ui.RGBA(60, 62, 72, 0.20),
		handleHover:    ui.RGBA(60, 62, 72, 0.42),
		tint:           ui.RGBA(246, 246, 248, veil),
		amber:          ui.Hex("#e9a23b"),
		red:            ui.Hex("#e8665c"),
		blue:           ui.Hex("#5b8def"),
		gray:           ui.Hex("#9a9aa2"),
		actionText:     ui.Hex("#ffffff"),
	}
}

func svg(body string, width string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="` +
		width + `" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	iconSignOut  = svg(`<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5M21 12H9"/>`, "2")
	iconForward  = svg(`<path d="M5 12h14m-6-6 6 6-6 6"/>`, "1.8")
	iconCheck    = svg(`<path d="M5 12.5l4.5 4.5L19 7.5"/>`, "3")
	iconReturn   = svg(`<path d="M20 5v7a3 3 0 0 1-3 3H4m5-5-5 5 5 5"/>`, "2")
	iconChevron  = svg(`<path d="M6 9l6 6 6-6"/>`, "2.2")
	iconBack     = svg(`<path d="M15 6l-6 6 6 6"/>`, "2.2")
	iconX        = svg(`<path d="M7 7l10 10M17 7L7 17"/>`, "2")
	iconPlus     = svg(`<path d="M12 5v14M5 12h14"/>`, "2")
	iconPin      = svg(`<path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/>`, "1.8")
	iconClock    = svg(`<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>`, "2")
	iconCalendar = svg(`<rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><path d="M16 2v4M8 2v4M3 10h18"/>`, "2")
	iconSearch   = svg(`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>`, "2")
	iconShrink   = svg(`<path d="M4 14h6v6"/><path d="M20 10h-6V4"/><path d="M14 10l7-7"/><path d="M3 21l7-7"/>`, "1.9")
	iconMoon     = svg(`<path d="M20.5 14.2A8.5 8.5 0 0 1 9.8 3.5a8.5 8.5 0 1 0 10.7 10.7z"/>`, "1.9")
	iconSun      = svg(`<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M4.6 4.6l1.4 1.4M18 18l1.4 1.4M2.5 12h2M19.5 12h2M4.6 19.4L6 18M18 6l1.4-1.4"/>`, "1.9")
	iconGear     = svg(`<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`, "1.8")
)
