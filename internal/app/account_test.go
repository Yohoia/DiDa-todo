package app

import (
	"context"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Yohoia/DiDa-todo/internal/api"
	"github.com/egoist/mygo/ui"
)

type memoryKeychain struct{ value string }

func (k *memoryKeychain) read() (string, error)    { return k.value, nil }
func (k *memoryKeychain) write(value string) error { k.value = value; return nil }
func (k *memoryKeychain) clear() error             { k.value = ""; return nil }

type accountStub struct {
	license           api.License
	sendErr, checkErr error
	sends             int
}

func (s *accountStub) SendCode(_ context.Context, email string) error { s.sends++; return s.sendErr }
func (s *accountStub) VerifyCode(_ context.Context, email, code string) (api.Login, error) {
	if code != "123456" || email != s.license.Email {
		return api.Login{}, &api.Error{Status: 401}
	}
	return api.Login{Token: "test-session", User: s.license}, nil
}
func (s *accountStub) CheckLicense(context.Context, string) (api.License, error) {
	return s.license, s.checkErr
}
func TestAccountSignInExpiryRestoreAndSignOut(t *testing.T) {
	a, clock, tt := testApp(t)
	registerFonts()
	st := newStore(filepath.Join(t.TempDir(), "dida.json"), langZh)
	data, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	defer st.flush(data)
	now := time.Now()
	clock.now = now
	backend := &accountStub{license: api.License{Email: "dida@example.com", ServerTime: now, TrialEnd: now.Add(7 * 24 * time.Hour)}}
	keys := new(memoryKeychain)
	results := make(chan func(), 2)
	a.account = &account{api: backend, keys: keys, db: st.db, mode: gateLoading, update: func(f func()) { results <- f }}
	drain := func() {
		t.Helper()
		select {
		case f := <-results:
			f()
			tt.Frame()
		case <-time.After(2 * time.Second):
			t.Fatal("account request did not complete")
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	a.restoreAccount()
	drain()
	if !tt.HasText("登录") || !tt.HasText("DiDa") || tt.HasText("进黑洞前校准飞船") {
		t.Fatalf("login gate: %v", tt.Texts())
	}
	tt.Type("dida@example.com")
	click("发送验证码")
	drain()
	if !tt.HasText("验证码已发送至 dida@example.com") {
		t.Fatalf("missing code form: %v", tt.Texts())
	}
	tt.Type("123456")
	click("确认登录")
	drain()
	if !tt.HasText("进黑洞前校准飞船") || keys.value == "" {
		t.Fatal("sign-in didn't open the task list")
	}
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("Free") || !tt.HasText("dida@example.com") {
		t.Fatalf("missing account summary: %v", tt.Texts())
	}

	clock.now = now.Add(8 * 24 * time.Hour)
	backend.license.ServerTime = clock.now
	a.refreshAccount(false)
	drain()
	tt.Advance(time.Second)
	tt.Frame()
	if a.account.mode != gateOpen || !tt.HasText("进黑洞前校准飞船") {
		t.Fatalf("expired trial should remain usable during login-only testing: %v", tt.Texts())
	}

	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Advance(time.Second)
	tt.Frame()
	if !tt.HasText("Free") || !tt.HasText("dida@example.com") {
		t.Fatalf("missing account summary: %v", tt.Texts())
	}
	// Simulate reopening the app with only the persisted token and cache.
	a.account = &account{api: backend, keys: keys, db: st.db, mode: gateLoading, update: func(f func()) { results <- f }}
	a.restoreAccount()
	drain()
	drain()
	if a.account.mode != gateOpen || a.account.license.Email != backend.license.Email {
		t.Fatal("persisted session did not restore")
	}
	backend.checkErr = errors.New("offline")
	a.refreshAccount(true)
	drain()
	if a.account.mode != gateOpen || a.account.notice != "account.cachedSession" {
		t.Fatal("network error discarded valid cached session")
	}
	backend.checkErr = nil
	click("退出登录")
	drain()
	if !tt.HasText("登录") || !tt.HasText("DiDa") || keys.value != "" || len(a.data.Tasks) != 3 {
		t.Fatal("sign-out did not clear only the account")
	}
	v, err := st.db.User(t.Context())
	if err != nil || v != nil {
		t.Fatalf("sign-out left a cached account: %v", err)
	}
}

func TestLoginSendCooldownAndDeliveryError(t *testing.T) {
	a, clock, tt := testApp(t)
	backend := &accountStub{sendErr: &api.Error{Status: 429}}
	results := make(chan func(), 2)
	a.account = &account{api: backend, mode: gateLogin, email: "person@example.com", update: func(f func()) { results <- f }}
	drain := func() {
		t.Helper()
		select {
		case f := <-results:
			f()
			tt.Frame()
		case <-time.After(2 * time.Second):
			t.Fatal("request timed out")
		}
	}
	a.sendCode()
	a.sendCode()
	drain()
	if backend.sends != 1 || !a.account.resendAt.After(clock.now) || a.account.notice != "account.rate" {
		t.Fatal("rate limit did not start cooldown")
	}
	a.sendCode()
	if a.account.busy {
		t.Fatal("cooldown permitted another request")
	}
	clock.now = clock.now.Add(time.Minute)
	backend.sendErr = &api.Error{Status: 503, Code: "email_unavailable"}
	a.sendCode()
	drain()
	if a.account.notice != "account.emailUnavailable" || a.account.sentTo != "" {
		t.Fatal("delivery failure looked like a sent code")
	}
	backend.sendErr = nil
	a.sendCode()
	drain()
	if a.account.sentTo != "person@example.com" {
		t.Fatal("send did not recover")
	}
	a.account.code = "999999"
	a.verifyCode()
	drain()
	if a.account.notice != "account.invalidCode" || a.account.code != "999999" {
		t.Fatal("invalid code did not preserve the form")
	}
}

func TestExpiredSessionReturnsToLoginAndKeepsTasks(t *testing.T) {
	a, clock, tt := testApp(t)
	st := newStore(filepath.Join(t.TempDir(), "dida.json"), langZh)
	data, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	defer st.flush(data)
	keys := &memoryKeychain{value: "expired-token"}
	license := api.License{Email: "person@example.com", TrialEnd: clock.now.Add(time.Hour), ServerTime: clock.now}
	if err := saveLicense(t.Context(), st.db, keys.value, license, clock.now); err != nil {
		t.Fatal(err)
	}
	backend := &accountStub{checkErr: &api.Error{Status: 401}}
	results := make(chan func(), 2)
	a.account = &account{api: backend, keys: keys, db: st.db, token: keys.value, license: license, synced: clock.now, mode: gateOpen, update: func(f func()) { results <- f }}
	a.refreshAccount(true)
	for range 2 {
		select {
		case f := <-results:
			f()
			tt.Frame()
		case <-time.After(2 * time.Second):
			t.Fatal("session expiration did not complete")
		}
	}
	if a.account.mode != gateLogin || keys.value != "" || a.account.notice != "account.sessionExpired" || len(a.data.Tasks) != 3 {
		t.Fatal("session expiration did not preserve local tasks and clear login")
	}
	cached, err := st.db.User(t.Context())
	if err != nil || cached != nil {
		t.Fatalf("expired session cache remained: %v", err)
	}
}

func TestCachedSessionRejectsRollbackAndTampering(t *testing.T) {
	st := newStore(filepath.Join(t.TempDir(), "dida.json"), langEn)
	data, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	defer st.flush(data)
	now := time.Now().Truncate(time.Second)
	l := api.License{Email: "dida@example.com", ServerTime: now, TrialEnd: now.Add(7 * 24 * time.Hour)}
	if err := saveLicense(t.Context(), st.db, "keychain token", l, now); err != nil {
		t.Fatal(err)
	}
	got, synced := readLicense(t.Context(), st.db, "keychain token")
	a := account{token: "keychain token", license: got, synced: synced}
	if a.cachedGate(now) != gateOpen || a.cachedGate(now.Add(-time.Second)) != gateOffline ||
		a.cachedGate(now.Add(24*time.Hour)) != gateOffline {
		t.Fatal("unexpected offline trial decision")
	}
	a.license.TrialEnd = now.Add(-time.Hour)
	if a.cachedGate(now) != gateOpen {
		t.Fatal("trial expiry locked a cached session")
	}
	tampered, err := st.db.User(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	tampered.Email = "attacker@example.com"
	if err := st.db.SaveUser(t.Context(), *tampered); err != nil {
		t.Fatal(err)
	}
	got, _ = readLicense(t.Context(), st.db, "keychain token")
	if got.Email != "" {
		t.Fatal("tampered license was accepted")
	}
}

func TestLoginCompactCodeRecovery(t *testing.T) {
	a, _, tt := testApp(t)
	registerFonts()
	a.data.Settings.Language = langEn
	a.account = &account{mode: gateLogin, sentTo: "someone-with-a-long-email-address@example.com", codeRequested: true, focus: true}
	tt.SetSize(320, 380)
	tt.Frame()
	for _, label := range []string{"6-digit code", "Change email"} {
		bounds, ok := tt.Find(label)
		if !ok || bounds.Y < 0 || bounds.Y+bounds.H > 380 {
			t.Fatalf("%q is outside the compact viewport: %+v, found=%v", label, bounds, ok)
		}
	}
	tt.Type("12x34567")
	if a.account.code != "123456" {
		t.Fatalf("code input failed to filter pasted characters: %q", a.account.code)
	}
	if err := tt.Click("Change email"); err != nil {
		t.Fatal(err)
	}
	if a.account.sentTo != "" || a.account.code != "" || !tt.HasText("Send code") {
		t.Fatal("changing email failed to restore the email form")
	}
	tt.Type("replacement@example.com")
	if a.account.email != "replacement@example.com" {
		t.Fatal("changing email failed to focus the email input")
	}
}

func TestAccountScreens(t *testing.T) {
	out := os.Getenv("DIDA_ACCOUNT_SCREENSHOTS")
	if out == "" {
		t.Skip("set DIDA_ACCOUNT_SCREENSHOTS to export the account views")
	}
	registerFonts()
	for _, tc := range []struct {
		name, lang    string
		mode          gate
		dark          bool
		width, height int
		code          bool
	}{
		{"login-zh", langZh, gateLogin, false, 380, 560, false},
		{"code-zh", langZh, gateLogin, false, 380, 560, true},
		{"login-dark", langZh, gateLogin, true, 380, 560, false},
		{"login-zh-wide", langZh, gateLogin, false, 620, 640, false},
		{"code-en-min", langEn, gateLogin, false, 320, 380, true},
		{"offline-en-min", langEn, gateOffline, true, 320, 380, false},
		{"trial-settings", langZh, gateOpen, false, 380, 560, false},
		{"account-settings-dark", langZh, gateOpen, true, 380, 560, false},
		{"account-settings-en-min", langEn, gateOpen, false, 320, 480, false},
		{"account-settings-busy", langZh, gateOpen, false, 380, 560, false},
		{"account-settings-alt", langZh, gateOpen, false, 380, 560, false},
	} {
		a, clock, tt := testApp(t)
		a.data.Settings.Language = tc.lang
		a.data.Settings.Accent = "blue"
		if tc.name == "account-settings-alt" {
			a.data.Settings.Accent = "purple"
		}
		a.account = &account{mode: tc.mode, synced: clock.now, license: api.License{
			Email: "someone@example.com", TrialEnd: clock.now.Add(3 * 24 * time.Hour), ServerTime: clock.now,
		}}
		if tc.code {
			a.account.sentTo = "someone-with-a-long-email-address@example.com"
			a.account.codeRequested = true
			a.account.resendAt = clock.now.Add(time.Minute)
		}
		if tc.name == "login-zh" {
			a.account.focus = true
		}
		if tc.mode == gateOpen {
			a.page = pageSettings
			if tc.lang == langEn {
				a.account.license.Email = "someone-with-a-long-email-address@example.com"
				a.account.notice = "account.cachedSession"
			}
			if tc.name == "account-settings-busy" {
				a.account.busy = true
			}
		}
		tt.SetSize(tc.width, tc.height)
		tt.SetScale(2)
		tt.SetDark(tc.dark)
		tt.SetVibrancy(true)
		for range 6 {
			tt.Frame()
			tt.Advance(400 * time.Millisecond)
		}
		tt.Frame()
		if tc.name == "code-en-min" {
			for _, label := range []string{"Sign in", "Resend code (60s)", "Change email"} {
				bounds, ok := tt.Find(label)
				if !ok || bounds.Y < 0 || bounds.Y+bounds.H > float32(tc.height) {
					t.Fatalf("%q is outside the compact viewport: %+v, found=%v", label, bounds, ok)
				}
			}
		}
		if tc.name == "trial-settings" {
			for _, text := range []string{"someone@example.com", "Free"} {
				if !tt.HasText(text) {
					t.Fatalf("missing account summary text %q: %v", text, tt.Texts())
				}
			}
			if tt.HasText("试用至") || tt.HasText("内测期间") || tt.HasText("免费试用") {
				t.Fatalf("obsolete trial details still visible: %v", tt.Texts())
			}
			if tt.HasText("刷新登录状态") || tt.HasText("随手记下") {
				t.Fatalf("removed account controls are still visible: %v", tt.Texts())
			}
			email, _ := tt.Find("someone@example.com")
			signOut, ok := tt.Find("退出登录")
			if !ok || signOut.W < 20 || signOut.H < 20 || signOut.X <= email.X || signOut.Y > email.Y+email.H {
				t.Fatalf("sign-out icon is missing or not aligned with the account: email=%+v signOut=%+v", email, signOut)
			}
		}
		f, err := os.Create(filepath.Join(out, tc.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
