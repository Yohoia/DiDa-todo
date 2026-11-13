package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Yohoia/DiDa-todo/server/database"
)

func TestAccountWithPostgres(t *testing.T) {
	dsn := os.Getenv("DIDA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DIDA_TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx := t.Context()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	now := time.Now()
	deliveryFailed := false
	inbox := map[string]string{}
	s := &Service{db: db, secret: bytes.Repeat([]byte("x"), 32), now: func() time.Time { return now },
		mail: func(_ context.Context, email, code string) error {
			if deliveryFailed {
				return errors.New("mail service unavailable")
			}
			inbox[email] = code
			return nil
		}}
	handler := s.routes()
	var nextIP int
	request := func(method, path, token string, body any, want int) []byte {
		t.Helper()
		var r *http.Request
		if form, ok := body.(url.Values); ok {
			r = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		} else {
			b, _ := json.Marshal(body)
			r = httptest.NewRequest(method, path, bytes.NewReader(b))
			r.Header.Set("Content-Type", "application/json")
		}
		nextIP++
		r.RemoteAddr = fmt.Sprintf("192.0.2.%d:4567", nextIP)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}
	email := fmt.Sprintf("dida-%d@example.test", time.Now().UnixNano())
	request("GET", "/health", "", nil, 200)
	request("GET", "/api/license/check", "not-a-token", nil, 401)
	request("POST", "/api/auth/send-code", "", map[string]string{"email": email}, 200)
	request("POST", "/api/auth/send-code", "", map[string]string{"email": email}, 429)
	code := inbox[email]
	bad := "000000"
	if code == bad {
		bad = "999999"
	}
	request("POST", "/api/auth/verify-code", "", map[string]string{"email": email, "code": bad}, 401)

	login := func(email, code string) (string, time.Time) {
		t.Helper()
		b := request("POST", "/api/auth/verify-code", "", map[string]string{"email": email, "code": code}, 200)
		var x struct {
			Token string
			User  struct {
				Days     int       `json:"days_left"`
				TrialEnd time.Time `json:"trial_end_at"`
			}
		}
		if err := json.Unmarshal(b, &x); err != nil || x.Token == "" || x.User.Days != 7 {
			t.Fatalf("unexpected login response: %s", b)
		}
		return x.Token, x.User.TrialEnd
	}
	token, trialEnd := login(email, code)
	request("POST", "/api/auth/verify-code", "", map[string]string{"email": email, "code": code}, 401)
	if _, err := sqlDB.ExecContext(ctx, "UPDATE verification_codes SET created_at=now()-interval '2 minutes' WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	request("POST", "/api/auth/send-code", "", map[string]string{"email": email}, 200)
	_, again := login(email, inbox[email])
	if !trialEnd.Equal(again) {
		t.Fatal("signing in restarted the trial")
	}

	deliveryFailed = true
	failed := "mail-failure-" + email
	if b := request("POST", "/api/auth/send-code", "", map[string]string{"email": failed}, 503); !bytes.Contains(b, []byte(`"error":"email_unavailable"`)) {
		t.Fatalf("email delivery failure should be distinguishable: %s", b)
	}
	deliveryFailed = false
	request("POST", "/api/auth/send-code", "", map[string]string{"email": failed}, 200)
	login(failed, inbox[failed])
	if _, err := sqlDB.ExecContext(ctx, "UPDATE users SET trial_started_at=now()-interval '8 days' WHERE email=$1", email); err != nil {
		t.Fatal(err)
	}
	b := request("GET", "/api/license/check", token, nil, 200)
	if !bytes.Contains(b, []byte(`"is_valid":true`)) {
		t.Fatalf("expired trial must not lock an authenticated account: %s", b)
	}

	for _, path := range []string{"/api/payment/create-order", "/api/payment/order/old", "/api/webhooks/vibepay", "/payment/success"} {
		request("POST", path, token, nil, 404)
		request("GET", path, token, nil, 404)
	}

	locked := "locked-" + email
	request("POST", "/api/auth/send-code", "", map[string]string{"email": locked}, 200)
	code = inbox[locked]
	bad = "000000"
	if code == bad {
		bad = "999999"
	}
	for range 5 {
		request("POST", "/api/auth/verify-code", "", map[string]string{"email": locked, "code": bad}, 401)
	}
	request("POST", "/api/auth/verify-code", "", map[string]string{"email": locked, "code": code}, 401)
	if _, err := sqlDB.ExecContext(ctx, "UPDATE verification_codes SET expires_at=now()-interval '1 minute' WHERE email=$1", locked); err != nil {
		t.Fatal(err)
	}
	request("POST", "/api/auth/verify-code", "", map[string]string{"email": locked, "code": code}, 401)

	now = now.Add(31 * 24 * time.Hour)
	request("GET", "/api/license/check", token, nil, 401)
}

func TestRejectsMissingTokenAndInvalidForm(t *testing.T) {
	s := (&Service{}).routes()
	for _, tc := range []struct {
		method, path, body, content string
		want                        int
	}{
		{"GET", "/api/license/check", "", "", 401},
		{"POST", "/api/auth/send-code", `{"email":"bad"}`, "application/json", 400},
		{"POST", "/api/webhooks/vibepay", "sign=bad", "application/x-www-form-urlencoded", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.content)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.want {
			b, _ := io.ReadAll(w.Result().Body)
			t.Fatalf("%s: %d %s", tc.path, w.Code, b)
		}
	}
}
