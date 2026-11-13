package app

import (
	_ "embed"
	"strings"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/login-landscape.png
var loginLandscapeData []byte

var loginLandscape = func() ui.ImageSource {
	image, err := ui.DecodeImage(loginLandscapeData)
	if err != nil {
		panic(err)
	}
	return image
}()

func (a *app) accountView(c *ui.Context) {
	w, h := c.Size()
	s := a.loginStyle(c)
	inset, top, bottom := float32(24), float32(36), float32(24)
	if w < 360 {
		inset = 16
	}
	if h < 480 {
		top, bottom = 28, 12
	}
	ui.Box(c.Key("account-gate")).Fill().Radius(24).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
		p.Image(loginLandscape, r, ui.Cover)
		p.Fill(r, s.veil, 0)
	}).Children(func() {
		ui.Scroll(c.Key("account-scroll")).Fill().Scrollbars(false).Children(func() {
			ui.Column(c.Key("account-body")).FillWidth().MinHeight(h).Padding(top, inset, bottom, inset).
				Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				ui.Column(c.Key("account-panel")).FillWidth().MaxWidth(460).Shrink(0).
					Padding(s.padY, s.padX).Gap(s.gap).Radius(2).
					Background(s.panel).Border(1, s.rim).Children(func() {
					a.loginHeading(c)
					switch a.account.mode {
					case gateLoading:
						ui.Text(c, a.tr("account.loading")).FillWidth().FontSize(s.body).TextColor(s.ink)
						ui.Text(c, a.tr("account.loadingBody")).FillWidth().FontSize(s.small).TextColor(s.secondary)
					case gateLogin:
						a.loginForm(c)
					case gateOffline:
						ui.Text(c, a.tr("account.offline")).FillWidth().FontSize(s.body).TextColor(s.ink)
						ui.Text(c, a.tr("account.offlineBody")).FillWidth().FontSize(s.small).TextColor(s.secondary)
						if a.account.configErr == nil {
							a.loginButton(c, "account.retry", a.tr("account.retry"), a.account.busy, a.retryAccount)
						}
						if a.account.token != "" {
							a.loginLink(c, "account.switch", a.tr("account.switch"), a.account.busy, func() { a.signOut(false) })
						}
						a.loginNotice(c)
					}
				})
			})
		})
		// A small top strip keeps the frameless window draggable without covering the form.
		ui.Box(c.Key("account-drag")).Absolute().Top(0).Left(0).Right(0).Height(28).DragWindow()
	})
}

func (a *app) loginHeading(c *ui.Context) {
	s := a.loginStyle(c)
	ui.Row(c.Key("login-heading")).FillWidth().AlignItems(ui.Baseline).Gap(10).Margin(0, 0, s.headingGap, 0).Children(func() {
		ui.Text(c, a.tr("account.loginVerb")).Font(textFamily).FontSize(s.heading).TextColor(s.ink)
		ui.Text(c, "DiDa").Font(titleFamily).FontSize(s.wordmark).TextColor(s.ink).LineHeight(1.15)
	})
}

func (a *app) loginForm(c *ui.Context) {
	u := a.account
	s := a.loginStyle(c)
	if u.sentTo == "" {
		a.loginInput(c, false)
		label := a.tr("account.send")
		if u.busy {
			label = a.tr("account.sending")
		}
		if !u.busy && a.now().Before(u.resendAt) {
			label = a.resendLabel()
		}
		a.loginButton(c, "account.send", label, u.busy || a.now().Before(u.resendAt), a.sendCode)
		a.loginLink(c, "account.haveCode", a.tr("account.haveCode"), u.busy, a.useExistingCode)
	} else {
		ui.Column(c.Key("code-delivery")).FillWidth().Gap(8).Children(func() {
			key := "account.codeSent"
			if !u.codeRequested {
				key = "account.useCodeFor"
			}
			ui.Text(c, a.tr(key, u.sentTo)).FillWidth().FontSize(s.body).TextColor(s.ink)
			ui.Text(c, a.tr("account.inboxHint")).FillWidth().FontSize(s.small).TextColor(s.secondary)
		})
		a.loginInput(c, true)
		label := a.tr("account.verify")
		if u.busy {
			label = a.tr("account.verifying")
		}
		a.loginButton(c, "account.verify", label, u.busy || len(u.code) != 6, a.verifyCode)
		ui.Row(c.Key("code-actions")).FillWidth().Wrap().GapX(20).GapY(8).Children(func() {
			a.loginLink(c, "account.resend", a.resendLabel(), u.busy || a.now().Before(u.resendAt), a.sendCode)
			a.loginLink(c, "account.editEmail", a.tr("account.editEmail"), u.busy, func() {
				u.sentTo, u.code, u.notice = "", "", ""
				u.codeRequested = false
				u.focus = true
			})
		})
	}
	a.loginNotice(c)
}

func (a *app) loginInput(c *ui.Context, code bool) {
	u := a.account
	s := a.loginStyle(c)
	key, label, value := "email-input", a.tr("account.email"), &u.email
	submit := a.sendCode
	if code {
		key, label, value, submit = "code-input", a.tr("account.code"), &u.code, a.verifyCode
	}
	ui.Column(c.Key("login-field")).FillWidth().Gap(8).Children(func() {
		ui.Text(c, label).FontSize(s.small).TextColor(s.secondary)
		input := ui.TextInputBase(c.Key(key), value).Bind(&u.input).
			FillWidth().Height(s.controlH).Padding(0, 12).Radius(2).
			Background(s.field).Border(1, s.fieldBorder).
			FontSize(s.body).TextColor(s.ink).CaretColor(a.pal.accent).
			Label(label).Disabled(u.busy).OnSubmit(submit)
		if u.input.Focused(c) {
			input.Border(2, s.ink)
		}
		if u.notice == "account.invalidEmail" && !code || u.notice == "account.invalidCode" && code {
			input.Border(2, s.error)
		}
		if code {
			input.OnChange(func() {
				var next strings.Builder
				for _, ch := range u.code {
					if ch >= '0' && ch <= '9' && next.Len() < 6 {
						next.WriteRune(ch)
					}
				}
				u.code = next.String()
				if u.notice == "account.invalidCode" {
					u.notice = ""
				}
			})
		} else {
			input.OnChange(func() {
				if u.notice == "account.invalidEmail" {
					u.notice = ""
				}
			})
		}
		if u.focus {
			u.focus = false
			u.input.Focus(c)
		}
	})
}

func (a *app) loginButton(c *ui.Context, key, label string, disabled bool, fn func()) {
	s := a.loginStyle(c)
	bg, fg := s.ink, s.buttonText
	if disabled {
		bg, fg = s.disabled, s.disabledText
	}
	b := ui.ButtonBase(c.Key(key)).Label(label).FillWidth().Height(s.controlH).Padding(0, 16).
		Radius(2).Background(bg).Disabled(disabled).DimDisabled(false).OnClick(fn)
	if !disabled {
		b.Cursor(ui.CursorPointer)
		if b.Hovered() {
			b.Background(bg.MixOklab(s.panel, 0.13))
		}
	}
	b.Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, label).FontSize(s.body).TextColor(fg)
			ui.Icon(c, iconForward).Size(18, 18).TextColor(fg)
		})
	})
}

func (a *app) loginLink(c *ui.Context, key, label string, disabled bool, fn func()) {
	s := a.loginStyle(c)
	color := s.secondary
	if disabled {
		color = s.disabledLink
	}
	b := ui.ButtonBase(c.Key(key)).Label(label).MinHeight(32).Padding(2, 0).
		Disabled(disabled).DimDisabled(false).OnClick(fn)
	if !disabled {
		b.Cursor(ui.CursorPointer)
	}
	b.Children(func() {
		text := ui.Text(c, label).FontSize(s.small).TextColor(color).Underline()
		if b.Hovered() && !disabled {
			text.TextColor(s.ink)
		}
	})
}

func (a *app) loginNotice(c *ui.Context) {
	if key := a.account.notice; key != "" {
		s := a.loginStyle(c)
		ui.Text(c, a.tr(key)).FillWidth().FontSize(s.small).TextColor(s.error)
	}
}

func (a *app) accountSecondary() ui.Color {
	if a.pal.dark {
		return ui.Hex("#CFD3E4")
	}
	return ui.Hex("#454953")
}

func (a *app) accountSettings(c *ui.Context) {
	u := a.account
	if u == nil || u.mode != gateOpen {
		return
	}
	ui.Column(c.Key("account.section")).FillWidth().Gap(5).Children(func() {
		ui.Text(c, a.tr("account.section")).FontSize(a.m.small).FontWeight(600).
			TextColor(a.pal.muted).Margin(8, 4, 0, 4)
		ui.Column(c.Key("card")).FillWidth().Padding(12).Gap(8).Radius(12).
			Background(a.pal.card).Border(1, a.pal.cardBorder).Children(func() {
			ui.Row(c.Key("account-identity")).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Row(c.Key("account-email")).Grow(1).Basis(0).Gap(8).AlignItems(ui.Start).Children(func() {
					ui.Text(c, u.license.Email).Grow(1).Basis(0).FontSize(a.m.task + 2).FontWeight(600).
						TextColor(a.pal.text)
					a.accountTag(c, "account.free-tag", a.tr("account.freeTag"))
				})
				a.iconButton(c, "account.signout", iconSignOut, a.tr("account.signout"), true).
					Size(32, 32).Shrink(0).Tooltip(a.tr("account.signout")).Disabled(u.busy).
					OnClick(func() { a.signOut(false) })
			})
			if key := u.notice; key != "" {
				color := a.pal.red
				if key == "account.cachedSession" {
					color = a.accountSecondary()
				}
				ui.Text(c, a.tr(key)).FillWidth().FontSize(a.m.small).TextColor(color)
			}
		})
	})
}

func (a *app) accountTag(c *ui.Context, key, label string) {
	ui.Box(c.Key(key)).Padding(3, 7).Radius(7).Background(a.pal.chip).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(a.m.small).FontWeight(600).TextColor(a.pal.text)
	})
}
