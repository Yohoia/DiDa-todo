package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/Yohoia/DiDa-todo/internal/api"
	"github.com/Yohoia/DiDa-todo/internal/db"
	"github.com/egoist/mygo/ui"
)

const (
	sessionOffline = 24 * time.Hour
	accountRefresh = time.Hour
	accountRetry   = time.Minute
)

// Set by release builds with -ldflags. Local development may use DIDA_API_URL.
var defaultAPIURL string

type tokenStore interface {
	read() (string, error)
	write(string) error
	clear() error
}

type accountAPI interface {
	SendCode(context.Context, string) error
	VerifyCode(context.Context, string, string) (api.Login, error)
	CheckLicense(context.Context, string) (api.License, error)
}

type gate uint8

const (
	gateOpen gate = iota
	gateLoading
	gateLogin
	gateOffline
)

type account struct {
	api       accountAPI
	keys      tokenStore
	db        *db.DB
	update    func(func())
	configErr error

	mode                       gate
	busy                       bool
	codeRequested              bool
	email, code, sentTo, token string
	notice                     string
	resendAt                   time.Time
	input                      ui.Handle
	focus                      bool
	license                    api.License
	synced, lastCheck          time.Time
}

func (a *app) configureAccount() {
	origin := defaultAPIURL
	if origin == "" {
		origin = os.Getenv("DIDA_API_URL")
	}
	if origin == "" {
		return
	}
	u := &account{db: a.store.db, mode: gateLoading}
	a.account = u
	client, err := api.New(origin)
	if err == nil {
		u.api = client
		hash := sha256.Sum256([]byte(strings.TrimRight(origin, "/")))
		u.keys, err = newTokenStore("com.dida.todo.session." + hex.EncodeToString(hash[:8]))
	}
	u.configErr = err
}

func (a *app) startAccount() {
	u := a.account
	if u == nil {
		return
	}
	u.update = func(fn func()) { a.win.Update(fn) }
	if u.configErr != nil {
		a.setGate(gateOffline)
		u.notice = "account.configError"
		return
	}
	a.restoreAccount()
}

func runAccount[T any](u *account, work func(context.Context) (T, error), done func(T, error)) {
	update := u.update
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		result, err := work(ctx)
		update(func() { done(result, err) })
	}()
}

type cachedLogin struct {
	token   string
	license api.License
	synced  time.Time
}

// Authenticate cached account data with the Keychain token.
func cacheMAC(token string, v db.UserCache) string {
	m := hmac.New(sha256.New, []byte(token))
	data, _ := json.Marshal(v)
	m.Write(data)
	return hex.EncodeToString(m.Sum(nil))
}

func saveLicense(ctx context.Context, d *db.DB, token string, l api.License, now time.Time) error {
	if l.Email == "" || l.TrialEnd.IsZero() || l.ServerTime.IsZero() {
		return errors.New("missing license data")
	}
	v := db.UserCache{Email: l.Email,
		TrialEndAt: l.TrialEnd.Format(time.RFC3339Nano), ServerTime: l.ServerTime.Format(time.RFC3339Nano),
		LastSyncAt: now.Format(time.RFC3339Nano)}
	v.MAC = cacheMAC(token, v)
	return d.SaveUser(ctx, v)
}

func readLicense(ctx context.Context, d *db.DB, token string) (api.License, time.Time) {
	v, err := d.User(ctx)
	if err != nil || v == nil {
		return api.License{}, time.Time{}
	}
	got := v.MAC
	v.MAC = ""
	if !hmac.Equal([]byte(got), []byte(cacheMAC(token, *v))) {
		return api.License{}, time.Time{}
	}
	end, e1 := time.Parse(time.RFC3339Nano, v.TrialEndAt)
	server, e2 := time.Parse(time.RFC3339Nano, v.ServerTime)
	synced, e3 := time.Parse(time.RFC3339Nano, v.LastSyncAt)
	if e1 != nil || e2 != nil || e3 != nil {
		return api.License{}, time.Time{}
	}
	return api.License{Email: v.Email, TrialEnd: end, ServerTime: server}, synced
}

func (u *account) serverNow(now time.Time) time.Time {
	return u.license.ServerTime.Add(max(now.Sub(u.synced), 0))
}

func (u *account) days(now time.Time) int {
	left := u.license.TrialEnd.Sub(u.serverNow(now))
	if left <= 0 {
		return 0
	}
	return min(7, int((left+24*time.Hour-1)/(24*time.Hour)))
}

func (u *account) cachedGate(now time.Time) gate {
	if u.token == "" || u.license.Email == "" || u.synced.IsZero() || now.Before(u.synced) || now.Sub(u.synced) >= sessionOffline {
		return gateOffline
	}
	return gateOpen
}

func (a *app) setGate(mode gate) {
	u := a.account
	u.mode = mode
	if mode == gateLogin {
		u.focus = true
	}
	if mode != gateOpen {
		a.leftAt = time.Time{}
		if a.awayGlass {
			a.awayGlass = false
			if a.onAway != nil {
				a.onAway(false)
			}
		}
		a.closeComposer()
		a.finishEdit(false)
		a.searchOpen = false
		a.page = pageList
		if a.collapsed {
			a.expand()
		}
		if a.unpin != nil {
			a.unpin()
			a.unpin = nil
		}
	} else if a.data.Settings.Pinned && a.unpin == nil && a.onPin != nil {
		a.onPin(true)
	}
}

func (a *app) restoreAccount() {
	u := a.account
	if u.busy || u.configErr != nil {
		return
	}
	u.busy = true
	keys, d := u.keys, u.db
	runAccount(u, func(ctx context.Context) (cachedLogin, error) {
		token, err := keys.read()
		if err != nil || token == "" {
			return cachedLogin{}, err
		}
		l, synced := readLicense(ctx, d, token)
		return cachedLogin{token, l, synced}, nil
	}, func(v cachedLogin, err error) {
		u.busy = false
		if err != nil {
			a.setGate(gateOffline)
			u.notice = "account.keychain"
			return
		}
		u.token, u.license, u.synced = v.token, v.license, v.synced
		if v.token == "" {
			a.setGate(gateLogin)
			return
		}
		a.setGate(u.cachedGate(a.now()))
		a.refreshAccount(true)
	})
}

func (a *app) refreshAccount(force bool) {
	u := a.account
	if u == nil || u.token == "" || u.busy {
		return
	}
	now := a.now()
	mode := u.cachedGate(now)
	if !force && !now.Before(u.lastCheck) && now.Sub(u.lastCheck) < accountRefresh {
		if mode != gateOpen {
			a.setGate(mode)
		}
		return
	}
	u.lastCheck = now
	if mode != gateOpen {
		a.setGate(mode)
	}
	u.busy = true
	client, token, d := u.api, u.token, u.db
	runAccount(u, func(ctx context.Context) (api.License, error) {
		l, err := client.CheckLicense(ctx, token)
		if err == nil {
			err = saveLicense(ctx, d, token, l, now)
		}
		return l, err
	}, func(l api.License, err error) {
		u.busy = false
		if api.HasStatus(err, 401) {
			a.signOut(true)
			return
		}
		if err != nil {
			a.setGate(u.cachedGate(a.now()))
			u.notice = "account.network"
			if u.mode == gateOpen {
				u.notice = "account.cachedSession"
			}
			lastCheck := u.lastCheck
			a.schedule(accountRetry, func() {
				if u.token == token && u.lastCheck == lastCheck {
					a.refreshAccount(true)
				}
			})
			return
		}
		u.license, u.synced = l, now
		u.notice = ""
		a.setGate(u.cachedGate(a.now()))
		a.scheduleAccountRefresh()
	})
}

func (a *app) scheduleAccountRefresh() {
	u := a.account
	token, synced := u.token, u.synced
	a.schedule(accountRefresh, func() {
		if a.account == u && u.token == token && u.synced == synced {
			a.refreshAccount(false)
		}
	})
}

func (a *app) enteredEmail() (string, bool) {
	u := a.account
	email := strings.ToLower(strings.TrimSpace(u.email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || parsed.Name != "" || len(email) > 254 {
		u.notice = "account.invalidEmail"
		return "", false
	}
	return email, true
}

func (a *app) useExistingCode() {
	u := a.account
	if u.busy {
		return
	}
	if email, ok := a.enteredEmail(); ok {
		u.email, u.sentTo, u.code, u.notice = email, email, "", ""
		u.codeRequested = false
		u.focus = true
	}
}

func (a *app) sendCode() {
	u := a.account
	if u.busy || (!u.resendAt.IsZero() && a.now().Before(u.resendAt)) {
		return
	}
	email, ok := a.enteredEmail()
	if !ok {
		return
	}
	u.busy, u.notice = true, ""
	client := u.api
	runAccount(u, func(ctx context.Context) (struct{}, error) { return struct{}{}, client.SendCode(ctx, email) }, func(_ struct{}, err error) {
		u.busy = false
		if err != nil {
			u.notice = "account.network"
			if api.HasStatus(err, 429) {
				u.notice = "account.rate"
				u.resendAt = a.now().Add(time.Minute)
				a.tickResend()
			}
			if api.HasCode(err, "email_unavailable") {
				u.notice = "account.emailUnavailable"
			}
			return
		}
		u.email, u.sentTo, u.code = email, email, ""
		u.codeRequested = true
		u.focus = true
		u.resendAt = a.now().Add(time.Minute)
		a.tickResend()
	})
}

func (a *app) tickResend() {
	if a.now().Before(a.account.resendAt) {
		a.schedule(time.Second, a.tickResend)
	}
}

func (a *app) verifyCode() {
	u := a.account
	if u.busy || u.sentTo == "" {
		return
	}
	code := strings.TrimSpace(u.code)
	if len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		u.notice = "account.invalidCode"
		return
	}
	u.busy, u.notice = true, ""
	client, keys, d, email, now := u.api, u.keys, u.db, u.sentTo, a.now()
	runAccount(u, func(ctx context.Context) (api.Login, error) {
		login, err := client.VerifyCode(ctx, email, code)
		if err != nil {
			return api.Login{}, err
		}
		if err := keys.write(login.Token); err != nil {
			return api.Login{}, errLocalAccount
		}
		if err := saveLicense(ctx, d, login.Token, login.User, now); err != nil {
			_ = keys.clear()
			return api.Login{}, errLocalAccount
		}
		return login, nil
	}, func(login api.Login, err error) {
		u.busy = false
		if err != nil {
			u.notice = "account.network"
			if api.HasStatus(err, 401) {
				u.notice = "account.invalidCode"
			}
			if errors.Is(err, errLocalAccount) {
				u.notice = "account.keychain"
				u.code = ""
			}
			return
		}
		u.token, u.license, u.synced, u.lastCheck = login.Token, login.User, now, now
		u.sentTo, u.code, u.notice = "", "", ""
		u.resendAt = time.Time{}
		a.setGate(u.cachedGate(a.now()))
		a.scheduleAccountRefresh()
	})
}

var errLocalAccount = errors.New("local account storage failed")
var errAccountCache = errors.New("local account cache could not be cleared")

func (a *app) signOut(expired bool) {
	u := a.account
	if u.busy {
		return
	}
	u.busy = true
	keys, d := u.keys, u.db
	runAccount(u, func(ctx context.Context) (struct{}, error) {
		if err := keys.clear(); err != nil {
			return struct{}{}, errLocalAccount
		}
		if err := d.ClearUser(ctx); err != nil {
			return struct{}{}, errAccountCache
		}
		return struct{}{}, nil
	}, func(_ struct{}, err error) {
		u.busy = false
		if errors.Is(err, errLocalAccount) && !expired {
			u.notice = "account.keychain"
			return
		}
		u.token, u.license, u.synced, u.lastCheck = "", api.License{}, time.Time{}, time.Time{}
		u.email, u.sentTo, u.code = "", "", ""
		u.resendAt = time.Time{}
		u.notice = ""
		if errors.Is(err, errAccountCache) {
			u.notice = "account.cacheClear"
		}
		if expired {
			u.notice = "account.sessionExpired"
		}
		a.setGate(gateLogin)
	})
}

func (a *app) accountLocked() bool { return a.account != nil && a.account.mode != gateOpen }

func (a *app) retryAccount() {
	u := a.account
	u.notice = ""
	if u.token == "" {
		a.restoreAccount()
	} else {
		a.refreshAccount(true)
	}
}

func (a *app) resendLabel() string {
	seconds := int((a.account.resendAt.Sub(a.now()) + time.Second - 1) / time.Second)
	if seconds <= 0 {
		return a.tr("account.resend")
	}
	return fmt.Sprintf("%s (%ds)", a.tr("account.resend"), seconds)
}
