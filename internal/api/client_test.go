package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginRejectsWrongAccountAndHandlesDeliveryErrors(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/send-code":
			w.WriteHeader(503)
			fmt.Fprint(w, `{"error":"email_unavailable"}`)
		case "/api/auth/verify-code":
			fmt.Fprintf(w, `{"token":"session","user":{"email":"other@example.com","trial_end_at":%q,"server_time":%q}}`, now, now)
		case "/api/license/check":
			if r.Header.Get("Authorization") != "Bearer session" {
				t.Error("missing session header")
			}
			fmt.Fprint(w, `{"email":"person@example.com"}`)
		}
	}))
	defer service.Close()
	client, err := New(service.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.SendCode(context.Background(), "person@example.com"); !HasStatus(err, 503) || !HasCode(err, "email_unavailable") {
		t.Fatalf("lost email error: %v", err)
	}
	if _, err := client.VerifyCode(context.Background(), "person@example.com", "123456"); err == nil {
		t.Fatal("accepted another account's response")
	}
	if _, err := client.CheckLicense(context.Background(), "session"); err == nil {
		t.Fatal("accepted incomplete session data")
	}
}

func TestSessionDoesNotFollowRedirects(t *testing.T) {
	reached := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer target.Close()
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer service.Close()
	client, err := New(service.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.CheckLicense(context.Background(), "secret-session"); !HasStatus(err, 307) || reached {
		t.Fatal("session request followed a redirect")
	}
	for _, origin := range []string{"http://example.com", "https://user:password@example.com", "https://example.com/path", "https://example.com?token=x"} {
		if _, err := New(origin); err == nil {
			t.Fatalf("accepted unsafe origin %s", origin)
		}
	}
}
