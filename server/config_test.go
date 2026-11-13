package main

import (
	"strings"
	"testing"
)

func TestAccountConfiguration(t *testing.T) {
	for key, value := range map[string]string{
		"DATABASE_URL":   "postgres://dida:secret@db.example/dida?sslmode=require",
		"JWT_SECRET":     strings.Repeat("x", 32),
		"RESEND_API_KEY": "re_test",
		"RESEND_FROM":    "DiDa <noreply@example.com>",
	} {
		t.Setenv(key, value)
	}
	if _, err := loadConfig(true); err != nil {
		t.Fatalf("valid account configuration: %v", err)
	}
	t.Setenv("DATABASE_URL", "postgres://dida:private@db.example/dida?sslmode=prefer")
	if _, err := loadConfig(true); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatalf("require TLS without exposing credentials: %v", err)
	}
	t.Setenv("DATABASE_URL", "postgres://dida:private@localhost/dida?sslmode=disable")
	if _, err := loadConfig(false); err != nil {
		t.Fatalf("local development database: %v", err)
	}
	t.Setenv("JWT_SECRET", "short")
	t.Setenv("RESEND_API_KEY", "")
	t.Setenv("RESEND_FROM", "invalid")
	if _, err := loadConfig(false); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") || !strings.Contains(err.Error(), "RESEND_API_KEY") || !strings.Contains(err.Error(), "RESEND_FROM") {
		t.Fatalf("identify missing credentials: %v", err)
	}
}
