// Package api calls DiDa's account service.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	origin string
	http   *http.Client
}

func New(origin string) (*Client, error) {
	u, err := url.Parse(origin)
	if err != nil {
		return nil, errors.New("invalid DiDa API origin")
	}
	loopback := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if (u.Scheme != "https" && !(loopback && u.Scheme == "http")) || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("invalid DiDa API origin")
	}
	return &Client{origin: strings.TrimRight(origin, "/"), http: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type Error struct {
	Status int
	Code   string
}

func (e *Error) Error() string { return http.StatusText(e.Status) }

func HasStatus(err error, status int) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == status
}

type License struct {
	Email      string    `json:"email"`
	TrialEnd   time.Time `json:"trial_end_at"`
	ServerTime time.Time `json:"server_time"`
}

func (l License) valid() bool { return l.Email != "" && !l.ServerTime.IsZero() && !l.TrialEnd.IsZero() }

type Login struct {
	Token string  `json:"token"`
	User  License `json:"user"`
}

func HasCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

func (c *Client) SendCode(ctx context.Context, email string) error {
	return c.call(ctx, http.MethodPost, "/api/auth/send-code", "", map[string]string{"email": email}, nil)
}

func (c *Client) VerifyCode(ctx context.Context, email, code string) (Login, error) {
	var out Login
	err := c.call(ctx, http.MethodPost, "/api/auth/verify-code", "", map[string]string{"email": email, "code": code}, &out)
	if err == nil && (!out.User.valid() || !strings.EqualFold(out.User.Email, email) || out.Token == "") {
		err = errors.New("invalid login response")
	}
	return out, err
}

func (c *Client) CheckLicense(ctx context.Context, token string) (License, error) {
	var out License
	err := c.call(ctx, http.MethodGet, "/api/license/check", token, nil, &out)
	if err == nil && !out.valid() {
		err = errors.New("invalid license response")
	}
	return out, err
}

func (c *Client) call(ctx context.Context, method, path, token string, input, output any) error {
	var body io.Reader
	if input != nil {
		b, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	dec := json.NewDecoder(io.LimitReader(res.Body, 32<<10))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var body struct {
			Code string `json:"error"`
		}
		_ = dec.Decode(&body)
		return &Error{res.StatusCode, body.Code}
	}
	if output != nil {
		return dec.Decode(output)
	}
	_, err = io.Copy(io.Discard, io.LimitReader(res.Body, 32<<10))
	return err
}
