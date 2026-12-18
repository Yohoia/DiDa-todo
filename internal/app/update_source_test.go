package app

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUpdateMirrors(t *testing.T) {
	const asset = releases + "download/v0.2.1/dida-0.2.1-darwin-arm64.tar.gz"
	const manifest = `{"version":"0.2.1","url":"` + asset + `","size":3,"signature":"test"}`
	for _, mode := range []string{"local", "missing", "bad manifest", "missing archive"} {
		t.Run(mode, func(t *testing.T) {
			s := newUpdateSource()
			var github int
			s.client.Transport = updateTransport(func(req *http.Request) (*http.Response, error) {
				u := req.URL.String()
				local := strings.HasPrefix(u, s.mirror)
				meta := strings.HasSuffix(u, ".json")
				body := "abc"
				code := 200
				if meta {
					body = manifest
				}
				if !local {
					github++
					if u != asset && !strings.HasPrefix(u, releases+"latest/download/update-") {
						t.Fatalf("unexpected request %s", u)
					}
				} else {
					if !meta && u != s.mirror+"0.2.1/dida-0.2.1-darwin-arm64.tar.gz" {
						t.Fatal(u)
					}
					if mode == "missing" || (!meta && mode == "missing archive") {
						code = 404
					}
					if meta && mode == "bad manifest" {
						body = "<html/>"
					}
				}
				return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			check := func(want string, r io.ReadCloser, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				b, err := io.ReadAll(r)
				if err != nil || string(b) != want {
					t.Fatalf("body %s err %v", b, err)
				}
			}
			r, err := s.Manifest(t.Context(), false)
			check(manifest, r, err)
			r, err = s.Open(t.Context(), asset)
			check("abc", r, err)
			if want := map[string]int{"missing": 2, "bad manifest": 1, "missing archive": 1}[mode]; github != want {
				t.Fatalf("got %d fallback requests, want %d", github, want)
			}
		})
	}
}

func TestRejectUnexpectedAsset(t *testing.T) {
	for _, url := range []string{"http://example.org/dida.tar.gz", releases + "download/v1.2.3/../x.tar.gz", releases + "download/v1.2.3/dida-x.tar.gz?x=1"} {
		if _, err := assetPath(url); err == nil {
			t.Fatal(url)
		}
	}
}

func TestAutoUpdateWhileBusy(t *testing.T) {
	a := &app{data: defaultData(langZh)}
	a.updating = true
	var scheduled bool
	a.schedule = func(d time.Duration, fn func()) { scheduled = d == 24*time.Hour }
	a.autoUpdate()
	if !scheduled || !a.updating {
		t.Fatal("busy check must only schedule the next tick")
	}
}

func TestReleaseWithoutManifest(t *testing.T) {
	for _, tag := range []string{"v0.1.0", "unknown"} {
		s := newUpdateSource()
		s.client.Transport = updateTransport(func(req *http.Request) (*http.Response, error) {
			if strings.HasPrefix(req.URL.String(), releases+"latest/download/") {
				req = req.Clone(req.Context())
				req.URL.Path = strings.Replace(req.URL.Path, "latest/download/", "download/"+tag+"/", 1)
			}
			return &http.Response{Request: req, StatusCode: 404, Status: "404 Not Found", Body: http.NoBody}, nil
		})
		_, err := s.Manifest(t.Context(), false)
		var missing *missingManifest
		if err == nil || (tag == "v0.1.0") != errors.As(err, &missing) || (missing != nil && missing.tag != tag) {
			t.Fatalf("tag %s: %v", tag, err)
		}
	}
}
