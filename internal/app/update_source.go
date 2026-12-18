package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const releases = "https://github.com/Yohoia/DiDa-todo/releases/"

var updatePath = regexp.MustCompile(`^v([0-9]+\.[0-9]+\.[0-9]+)/(dida-[a-zA-Z0-9.-]+\.(?:tar\.gz|delta))$`)

// GitHub redirects latest/download to the stable tag even when that
// release predates in-app updates and has no manifest.
type missingManifest struct{ tag string }

func (e *missingManifest) Error() string { return "no update manifest for " + e.tag }

var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

type updateSource struct {
	mirror string
	client *http.Client
}

func newUpdateSource() updateSource {
	return updateSource{"https://yohoia.cn/downloads/dida/", &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		host := r.URL.Hostname()
		if len(via) > 5 || r.URL.Scheme != "https" || (host != "github.com" && !strings.HasSuffix(host, ".githubusercontent.com")) {
			return errors.New("unexpected update redirect")
		}
		return nil
	}}}
}

func (s updateSource) get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		if name, ok := strings.CutPrefix(url, releases+"latest/download/"); ok && resp.StatusCode == http.StatusNotFound && resp.Request != nil {
			target := resp.Request.URL.String()
			tag, found := strings.CutPrefix(target, releases+"download/")
			tag, matched := strings.CutSuffix(tag, "/"+name)
			if found && matched && releaseTag.MatchString(tag) {
				return nil, &missingManifest{tag}
			}
		}
		return nil, fmt.Errorf("update: %s", resp.Status)
	}
	return resp.Body, nil
}

// The same GitHub manifest is published on both hosts. Only map DiDa
// assets, and pin downloads to the checked version even if latest moves.
func assetPath(raw string) (string, error) {
	path, ok := strings.CutPrefix(raw, releases+"download/")
	match := updatePath.FindStringSubmatch(path)
	if !ok || match == nil {
		return "", errors.New("invalid DiDa update URL")
	}
	return match[1] + "/" + match[2], nil
}

func (s updateSource) manifest(ctx context.Context, url string) (io.ReadCloser, error) {
	r, err := s.get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 1<<20+1))
	if err != nil {
		return nil, err
	}
	var m struct {
		Version, URL, Signature string
		Size                    int64
	}
	if len(data) > 1<<20 || json.Unmarshal(data, &m) != nil || m.Signature == "" || m.Size <= 0 {
		return nil, errors.New("invalid update manifest")
	}
	path, err := assetPath(m.URL)
	if err != nil || !strings.HasPrefix(path, m.Version+"/") {
		return nil, errors.New("invalid update version")
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s updateSource) Manifest(ctx context.Context, _ bool) (io.ReadCloser, error) {
	name := "update-" + runtime.GOOS + "-" + runtime.GOARCH + ".json"
	local, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if r, err := s.manifest(local, s.mirror+"latest/"+name); err == nil {
		return r, nil
	}
	return s.manifest(ctx, releases+"latest/download/"+name)
}

type timedBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b timedBody) Close() error { b.cancel(); return b.ReadCloser.Close() }

func (s updateSource) Open(ctx context.Context, raw string) (io.ReadCloser, error) {
	path, err := assetPath(raw)
	if err != nil {
		return nil, err
	}
	local, cancel := context.WithCancel(ctx)
	timer := time.AfterFunc(6*time.Second, cancel)
	r, err := s.get(local, s.mirror+path)
	ready := timer.Stop()
	if err == nil && ready {
		return timedBody{r, cancel}, nil
	}
	cancel()
	if r != nil {
		r.Close()
	}
	return s.get(ctx, raw)
}
