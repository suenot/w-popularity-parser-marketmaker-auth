package parser

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	shared "github.com/suenot/w-popularity-shared"
)

func TestFetchChannel_Happy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/stats/users-count") {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if !strings.Contains(r.Header.Get("User-Agent"), "w_popularity") {
			t.Fatalf("missing UA")
		}
		_, _ = w.Write([]byte(`{"count": 1234}`))
	}))
	defer srv.Close()

	p := New(Config{BaseURL: srv.URL})
	snap, err := p.FetchChannel(context.Background(), "marketmaker")
	if err != nil {
		t.Fatal(err)
	}
	if snap.Platform != shared.PlatformMarketmakerAuth {
		t.Fatalf("platform: %s", snap.Platform)
	}
	if snap.Followers != 1234 {
		t.Fatalf("followers: %d", snap.Followers)
	}
	if snap.Handle != "marketmaker" {
		t.Fatalf("handle: %s", snap.Handle)
	}
	if snap.Raw["metric"] != "registered_users" {
		t.Fatalf("raw.metric: %v", snap.Raw["metric"])
	}
}

func TestFetchChannel_404_NotDeployed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	_, err := New(Config{BaseURL: srv.URL}).FetchChannel(context.Background(), "x")
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestFetchChannel_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	_, err := New(Config{BaseURL: srv.URL}).FetchChannel(context.Background(), "x")
	if !errors.Is(err, shared.ErrRateLimited) {
		t.Fatalf("want ErrRateLimited, got %v", err)
	}
}

func TestFetchChannel_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()
	_, err := New(Config{BaseURL: srv.URL}).FetchChannel(context.Background(), "x")
	if !errors.Is(err, shared.ErrTransient) {
		t.Fatalf("want ErrTransient, got %v", err)
	}
}

func TestFetchRecentPosts_IsNoop(t *testing.T) {
	p := New(Config{})
	posts, err := p.FetchRecentPosts(context.Background(), "any", time.Time{})
	if err != nil || posts != nil {
		t.Fatalf("want (nil, nil), got (%v, %v)", posts, err)
	}
}

func TestPlatform(t *testing.T) {
	if New(Config{}).Platform() != shared.PlatformMarketmakerAuth {
		t.Fatal("platform mismatch")
	}
}
