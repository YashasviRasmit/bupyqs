package github

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const prJSON = `{"number":12,"title":"Add DBMS paper","state":"open","draft":false,
"html_url":"https://github.com/o/r/pull/12","user":{"login":"yashu"},
"head":{"ref":"dbms","sha":"0123456789abcdef"},"labels":[{"name":"preview"}],
"updated_at":"2026-12-19T08:00:00Z"}`

func newServer(t *testing.T, calls *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing token header")
		}
		switch r.URL.Path {
		case "/repos/o/r/pulls":
			if r.URL.Query().Get("state") != "open" {
				t.Errorf("want state=open, got %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte("[" + prJSON + "]"))
		case "/repos/o/r/pulls/12":
			_, _ = w.Write([]byte(prJSON))
		case "/repos/o/limited/pulls":
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestListOpenConvertsAndCaches(t *testing.T) {
	var calls int32
	srv := newServer(t, &calls)
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "tok"}
	for i := 0; i < 2; i++ {
		prs, err := c.ListOpen(context.Background(), "o/r")
		if err != nil {
			t.Fatal(err)
		}
		if len(prs) != 1 {
			t.Fatalf("got %d pull requests", len(prs))
		}
		p := prs[0]
		if p.Number != 12 || p.Author != "yashu" || p.Branch != "dbms" || p.HeadSHA != "0123456789abcdef" || p.Labels[0] != "preview" || p.State != "open" {
			t.Errorf("converted wrong: %+v", p)
		}
	}
	if calls != 1 {
		t.Errorf("second call should come from the cache, server saw %d calls", calls)
	}
}

func TestGetAndErrors(t *testing.T) {
	var calls int32
	srv := newServer(t, &calls)
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "tok"}
	p, err := c.Get(context.Background(), "o/r", 12)
	if err != nil || p.Number != 12 {
		t.Fatalf("Get = %+v, %v", p, err)
	}
	if _, err := c.Get(context.Background(), "o/r", 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing PR: err = %v, want ErrNotFound", err)
	}
	if _, err := c.ListOpen(context.Background(), "o/limited"); err == nil || !contains(err.Error(), "rate limit") {
		t.Errorf("rate limit: err = %v", err)
	}
	for _, bad := range []string{"", "o", "o/r/x", "../r", "o/ r"} {
		if _, err := c.ListOpen(context.Background(), bad); err == nil {
			t.Errorf("repo %q should be rejected", bad)
		}
	}
}

func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}
