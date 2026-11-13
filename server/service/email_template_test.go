package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/resend/resend-go/v4"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestVerificationEmailTemplateEscapesCodeAndExplainsExpiry(t *testing.T) {
	html := verificationEmailHTML(`<123456&`)
	for _, want := range []string{"DiDa", "登录 DiDa", "signing in", "&lt;123456&amp;", "5 分钟内有效", "Never share it", "#3b5bdb"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML template missing %q", want)
		}
	}
	if !strings.Contains(verificationEmailText("042619"), "042619") || !strings.Contains(verificationEmailText("042619"), "5 分钟") {
		t.Fatal("plain-text template lost the leading-zero code or expiry")
	}
}

func TestMailerSendsHTMLTextAndInlineWordmark(t *testing.T) {
	calls := 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/emails" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("incorrect provider request")
		}
		var email struct {
			From        string   `json:"from"`
			To          []string `json:"to"`
			Subject     string   `json:"subject"`
			HTML        string   `json:"html"`
			Text        string   `json:"text"`
			Attachments []struct {
				ContentID string `json:"content_id"`
				Content   []int  `json:"content"`
			} `json:"attachments"`
		}
		if err := json.NewDecoder(r.Body).Decode(&email); err != nil {
			t.Fatal(err)
		}
		if email.From != "DiDa <login@example.test>" || len(email.To) != 1 || email.To[0] != "person@example.test" || email.Subject != verificationEmailSubject {
			t.Error("incorrect email envelope")
		}
		if !strings.Contains(email.HTML, "042619") || !strings.Contains(email.Text, "042619") || strings.Contains(email.HTML, "{{CODE}}") {
			t.Error("code not rendered into both message versions")
		}
		if len(email.Attachments) != 1 || email.Attachments[0].ContentID != "dida-wordmark" || len(email.Attachments[0].Content) < 100 {
			t.Error("missing inline wordmark")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"test-email"}`)
	}))
	defer provider.Close()
	client := resend.NewCustomClient(provider.Client(), "test-key")
	client.BaseURL, _ = url.Parse(provider.URL + "/")
	if err := resendMailer(client, "DiDa <login@example.test>")(t.Context(), "person@example.test", "042619"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("sent %d messages", calls)
	}
}

func TestEmailPreview(t *testing.T) {
	path := os.Getenv("DIDA_EMAIL_PREVIEW")
	if path == "" {
		t.Skip("set DIDA_EMAIL_PREVIEW to export a sample email")
	}
	html := verificationEmailHTML("042619")
	html = strings.ReplaceAll(html, "cid:dida-wordmark", "data:image/png;base64,"+base64.StdEncoding.EncodeToString(verificationWordmark))
	if err := os.WriteFile(path, []byte(html), 0644); err != nil {
		t.Fatal(err)
	}
}
