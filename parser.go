// Package parser implements the w_popularity adapter for the
// auth.marketmaker.cc registered-user count.
//
// Endpoint: GET https://auth.marketmaker.cc/api/v1/stats/users-count
//   response shape: {"count": <int>}
//
// The endpoint is public, cached on the auth side for 30s, and exposes only
// an aggregate count — no PII. The "handle" passed to FetchChannel is a
// label (e.g. "marketmaker" or "global") that's used purely for the
// snapshot URL/title; the API call itself is identical for any handle.
package parser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	shared "github.com/suenot/w-popularity-shared"
)

const defaultBaseURL = "https://auth.marketmaker.cc"
const defaultPath = "/api/v1/stats/users-count"
const defaultUserAgent = "w_popularity/1.0 (+https://github.com/suenot/w-popularity)"

type Config struct {
	BaseURL     string // overrides https://auth.marketmaker.cc (test hook)
	Path        string // overrides /api/v1/stats/users-count (test hook)
	HTTPClient  *http.Client
	HTTPTimeout time.Duration
	UserAgent   string
}

func New(cfg Config) *MMAuthParser {
	if cfg.HTTPTimeout == 0 {
		cfg.HTTPTimeout = 10 * time.Second
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.HTTPTimeout}
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUserAgent
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.Path == "" {
		cfg.Path = defaultPath
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	return &MMAuthParser{cfg: cfg}
}

type MMAuthParser struct{ cfg Config }

func (p *MMAuthParser) Platform() shared.Platform { return shared.PlatformMarketmakerAuth }

type countResp struct {
	Count int64 `json:"count"`
}

// FetchChannel returns a snapshot whose Followers = total registered users on
// auth.marketmaker.cc. The `handle` parameter is recorded verbatim on the
// snapshot but does not influence the API call.
func (p *MMAuthParser) FetchChannel(ctx context.Context, handle string) (shared.ChannelSnapshot, error) {
	u := p.cfg.BaseURL + p.cfg.Path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: %v", shared.ErrTransient, err)
	}
	req.Header.Set("User-Agent", p.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := p.cfg.HTTPClient.Do(req)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w", ctxErr)
		}
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: %v", shared.ErrTransient, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: endpoint /stats/users-count missing — auth-service may not be redeployed yet", shared.ErrNotFound)
	case resp.StatusCode == http.StatusTooManyRequests:
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w", shared.ErrRateLimited)
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w (http %d)", shared.ErrAuth, resp.StatusCode)
	case resp.StatusCode >= 500:
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: http %d", shared.ErrTransient, resp.StatusCode)
	case resp.StatusCode >= 400:
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: http %d", shared.ErrTransient, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	if err != nil {
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: %v", shared.ErrTransient, err)
	}
	var cr countResp
	if err := json.Unmarshal(body, &cr); err != nil {
		return shared.ChannelSnapshot{}, fmt.Errorf("mmauth: %w: invalid JSON: %v", shared.ErrTransient, err)
	}

	return shared.ChannelSnapshot{
		Platform:  shared.PlatformMarketmakerAuth,
		Handle:    handle,
		URL:       "https://auth.marketmaker.cc",
		FetchedAt: time.Now().UTC(),
		Followers: cr.Count,
		Raw: map[string]interface{}{
			"endpoint":     u,
			"source":       "auth.marketmaker.cc/stats/users-count",
			"metric":       "registered_users",
		},
	}, nil
}

// FetchRecentPosts is a no-op — this is an aggregate metric, no post stream.
func (p *MMAuthParser) FetchRecentPosts(ctx context.Context, handle string, since time.Time) ([]shared.PostSnapshot, error) {
	return nil, nil
}

var _ shared.Parser = (*MMAuthParser)(nil)
var _ = errors.Is
