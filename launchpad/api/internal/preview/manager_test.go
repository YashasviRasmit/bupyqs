package preview

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
)

var t0 = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

type fakeCatalog map[string]catalog.Service

func (f fakeCatalog) Get(name string) (catalog.Service, bool) { s, ok := f[name]; return s, ok }

type fakePRs map[int]github.PullRequest

func (f fakePRs) Get(_ context.Context, repo string, n int) (github.PullRequest, error) {
	if repo != "YashasviRasmit/bupyqs" {
		return github.PullRequest{}, fmt.Errorf("unexpected repo %q", repo)
	}
	pr, ok := f[n]
	if !ok {
		return github.PullRequest{}, github.ErrNotFound
	}
	return pr, nil
}

func testCatalog() fakeCatalog {
	return fakeCatalog{
		"pyqvault": {
			Name: "pyqvault", Previewable: true, RepoSlug: "YashasviRasmit/bupyqs",
			RepoURL: "https://github.com/YashasviRasmit/bupyqs.git", Image: "ghcr.io/yashasvirasmit/pyqvault",
			ChartPath: "launchpad/charts/preview-app", DefaultRevision: "main", Port: 8080, HealthPath: "/healthz",
		},
		"launchpad": {Name: "launchpad"},
	}
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func newTestManager(prs PullRequests, mutate func(*Options)) (*Manager, *MemStore, *clock) {
	c := &clock{now: t0}
	store := NewMemStore()
	store.Now = c.Now
	n := 0
	opt := Options{
		Now:    c.Now,
		Suffix: func() string { n++; return fmt.Sprintf("x%03d", n) },
	}
	if mutate != nil {
		mutate(&opt)
	}
	return NewManager(store, testCatalog(), prs, opt), store, c
}

func TestCreateFromMain(t *testing.T) {
	m, _, _ := newTestManager(nil, nil)
	p, err := m.Create(context.Background(), CreateRequest{Service: "pyqvault", Owner: "yashu"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "pyqvault-main-x001" {
		t.Errorf("Name = %q", p.Name)
	}
	if p.Namespace != "preview-pyqvault-main-x001" || p.URL != "http://pyqvault-main-x001.localtest.me" {
		t.Errorf("namespace/url = %q %q", p.Namespace, p.URL)
	}
	if p.Kind != KindManual || p.Ref != "main" || p.Revision != "main" || p.ImageTag != "main" || p.Owner != "yashu" {
		t.Errorf("wrong preview: %+v", p)
	}
	if p.ExpiresAt == nil || !p.ExpiresAt.Equal(t0.Add(4*time.Hour)) {
		t.Errorf("default TTL is 4h, ExpiresAt = %v", p.ExpiresAt)
	}
}

func TestCreateFromPullRequestUsesHeadCommit(t *testing.T) {
	prs := fakePRs{12: {Number: 12, State: "open", HeadSHA: "abcdef1234567890", Author: "dev"}}
	m, _, _ := newTestManager(prs, nil)
	p, err := m.Create(context.Background(), CreateRequest{Service: "pyqvault", Source: "pr", PR: 12, TTLHours: 2})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "pyqvault-pr12-x001" || p.Ref != "pr-12" || p.PR != 12 {
		t.Errorf("name/ref = %q %q %d", p.Name, p.Ref, p.PR)
	}
	if p.Revision != "abcdef1234567890" || p.ImageTag != "sha-abcdef1" {
		t.Errorf("revision/tag = %q %q", p.Revision, p.ImageTag)
	}
	if p.Owner != "anonymous" {
		t.Errorf("empty owner should become anonymous, got %q", p.Owner)
	}
	if !p.ExpiresAt.Equal(t0.Add(2 * time.Hour)) {
		t.Errorf("ExpiresAt = %v", p.ExpiresAt)
	}
}

func TestRevisionOverrideAndCustomURL(t *testing.T) {
	m, _, _ := newTestManager(nil, func(o *Options) {
		o.RevisionOverride = "my-branch"
		o.BaseDomain = "preview.example.com"
		o.Scheme = "https"
		o.PublicPort = 8443
	})
	p, err := m.Create(context.Background(), CreateRequest{Service: "pyqvault"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Revision != "my-branch" || p.URL != "https://pyqvault-main-x001.preview.example.com:8443" {
		t.Errorf("revision/url = %q %q", p.Revision, p.URL)
	}
}

func TestCreateRejectsBadRequests(t *testing.T) {
	prs := fakePRs{7: {Number: 7, State: "closed", HeadSHA: "abcdef1234567890"}}
	m, _, _ := newTestManager(prs, nil)
	mNoGitHub, _, _ := newTestManager(nil, nil)
	cases := []struct {
		name string
		m    *Manager
		req  CreateRequest
		want string
	}{
		{"unknown service", m, CreateRequest{Service: "nope"}, "unknown service"},
		{"service without image", m, CreateRequest{Service: "launchpad"}, "cannot get previews"},
		{"ttl too long", m, CreateRequest{Service: "pyqvault", TTLHours: 73}, "between 1 and 72"},
		{"negative ttl", m, CreateRequest{Service: "pyqvault", TTLHours: -1}, "between 1 and 72"},
		{"bad owner", m, CreateRequest{Service: "pyqvault", Owner: "<script>"}, "owner"},
		{"bad source", m, CreateRequest{Service: "pyqvault", Source: "tag"}, "source"},
		{"pr without number", m, CreateRequest{Service: "pyqvault", Source: "pr"}, "pull request number"},
		{"missing pr", m, CreateRequest{Service: "pyqvault", Source: "pr", PR: 404}, "does not exist"},
		{"closed pr", m, CreateRequest{Service: "pyqvault", Source: "pr", PR: 7}, "only open"},
		{"no github", mNoGitHub, CreateRequest{Service: "pyqvault", Source: "pr", PR: 1}, "GitHub access"},
	}
	for _, c := range cases {
		_, err := c.m.Create(context.Background(), c.req)
		var ve *ValidationError
		if !errors.As(err, &ve) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want a ValidationError containing %q", c.name, err, c.want)
		}
	}
}

func TestCreateEnforcesLimitOnManualPreviewsOnly(t *testing.T) {
	m, store, _ := newTestManager(nil, func(o *Options) { o.MaxPreviews = 2 })
	ctx := context.Background()
	// PR previews made by Argo CD do not count against the portal's limit.
	store.Put(Preview{Name: "pyqvault-pr-3", Kind: KindPR, CreatedAt: t0})
	for i := 0; i < 2; i++ {
		if _, err := m.Create(ctx, CreateRequest{Service: "pyqvault"}); err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
	}
	if _, err := m.Create(ctx, CreateRequest{Service: "pyqvault"}); !errors.Is(err, ErrLimitReached) {
		t.Errorf("third manual preview: err = %v, want ErrLimitReached", err)
	}
}

func TestCreateRetriesOnNameClash(t *testing.T) {
	m, store, _ := newTestManager(nil, nil)
	store.Put(Preview{Name: "pyqvault-main-x001", Kind: KindPR})
	p, err := m.Create(context.Background(), CreateRequest{Service: "pyqvault"})
	if err != nil || p.Name != "pyqvault-main-x002" {
		t.Fatalf("got %q, %v; want a fresh suffix after a clash", p.Name, err)
	}
}

func TestExtend(t *testing.T) {
	m, _, c := newTestManager(nil, nil)
	ctx := context.Background()
	p, _ := m.Create(ctx, CreateRequest{Service: "pyqvault", TTLHours: 1})

	got, err := m.Extend(ctx, p.Name, 3)
	if err != nil || !got.ExpiresAt.Equal(t0.Add(4*time.Hour)) {
		t.Fatalf("extend adds to the current expiry: %v, %v", got.ExpiresAt, err)
	}
	// Past its expiry (janitor not run yet): extending counts from now.
	c.now = t0.Add(10 * time.Hour)
	got, _ = m.Extend(ctx, p.Name, 1)
	if !got.ExpiresAt.Equal(c.now.Add(time.Hour)) {
		t.Errorf("expired preview extends from now, got %v", got.ExpiresAt)
	}
	// Never more than MaxTTL ahead of now.
	got, _ = m.Extend(ctx, p.Name, 72)
	if !got.ExpiresAt.Equal(c.now.Add(72 * time.Hour)) {
		t.Errorf("extend caps at now+72h, got %v", got.ExpiresAt)
	}
	if _, err := m.Extend(ctx, p.Name, 0); err == nil {
		t.Error("0 hours must be rejected")
	}
	if _, err := m.Extend(ctx, "missing-preview", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing preview: %v", err)
	}
	if _, err := m.Extend(ctx, "../etc", 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("invalid name must look missing: %v", err)
	}
}

func TestPRPreviewsCannotBeExtendedOrDeleted(t *testing.T) {
	m, store, _ := newTestManager(nil, nil)
	store.Put(Preview{Name: "pyqvault-pr-3", Kind: KindPR, CreatedAt: t0})
	if _, err := m.Extend(context.Background(), "pyqvault-pr-3", 1); !errors.Is(err, ErrNotManual) {
		t.Errorf("extend PR preview: %v", err)
	}
	if err := m.Delete(context.Background(), "pyqvault-pr-3"); !errors.Is(err, ErrNotManual) {
		t.Errorf("delete PR preview: %v", err)
	}
}

func TestDeleteAndReapExpired(t *testing.T) {
	m, store, c := newTestManager(nil, nil)
	ctx := context.Background()
	short, _ := m.Create(ctx, CreateRequest{Service: "pyqvault", TTLHours: 1})
	long, _ := m.Create(ctx, CreateRequest{Service: "pyqvault", TTLHours: 5})
	gone, _ := m.Create(ctx, CreateRequest{Service: "pyqvault", TTLHours: 5})
	store.Put(Preview{Name: "pyqvault-pr-3", Kind: KindPR, CreatedAt: t0})

	if err := m.Delete(ctx, gone.Name); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(ctx, gone.Name); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}

	c.now = t0.Add(time.Hour) // exactly at expiry counts as expired
	reaped, err := m.ReapExpired(ctx)
	if err != nil || len(reaped) != 1 || reaped[0] != short.Name {
		t.Fatalf("reaped %v, %v; want only %s", reaped, err, short.Name)
	}
	left, _ := m.List(ctx)
	if len(left) != 2 {
		t.Fatalf("left %d previews, want the long one and the PR one", len(left))
	}
	if _, err := m.Get(ctx, long.Name); err != nil {
		t.Errorf("long preview should survive: %v", err)
	}
}

func TestListNewestFirstAndHealthProgresses(t *testing.T) {
	m, store, c := newTestManager(nil, nil)
	store.RolloutTime = 30 * time.Second
	ctx := context.Background()
	a, _ := m.Create(ctx, CreateRequest{Service: "pyqvault"})
	c.now = c.now.Add(time.Minute)
	b, _ := m.Create(ctx, CreateRequest{Service: "pyqvault"})
	list, _ := m.List(ctx)
	if list[0].Name != b.Name || list[1].Name != a.Name {
		t.Errorf("want newest first, got %s then %s", list[0].Name, list[1].Name)
	}
	if list[0].Health != HealthProgressing || list[1].Health != HealthHealthy {
		t.Errorf("health = %s, %s; want Progressing for the new one and Healthy for the old one", list[0].Health, list[1].Health)
	}
}

func TestSettings(t *testing.T) {
	m, _, _ := newTestManager(nil, nil)
	s := m.Settings()
	if s.DefaultTTLHrs != 4 || s.MaxTTLHrs != 72 || s.MaxPreviews != 10 || s.PRPreviewsFrom || s.BaseDomain != "localtest.me" {
		t.Errorf("Settings = %+v", s)
	}
}

func TestSharedChartUsesPlatformRevision(t *testing.T) {
	prs := fakePRs{12: {Number: 12, State: "open", HeadSHA: "abcdef1234567890"}}
	m, _, _ := newTestManager(prs, nil)
	svc := m.catalog.(fakeCatalog)["pyqvault"]
	svc.ChartRepoURL, svc.ChartRevision = "https://github.com/acme/platform.git", "v2"
	m.catalog.(fakeCatalog)["pyqvault"] = svc
	p, err := m.Create(context.Background(), CreateRequest{Service: "pyqvault", Source: "pr", PR: 12})
	if err != nil {
		t.Fatal(err)
	}
	if p.Revision != "v2" || p.ImageTag != "sha-abcdef1" {
		t.Errorf("shared chart: revision %q tag %q; the code version travels in the image tag", p.Revision, p.ImageTag)
	}
}
