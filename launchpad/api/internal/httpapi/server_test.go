package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/scaffold"
)

type fakeGitHub struct {
	prs []github.PullRequest
	err error
}

func (f *fakeGitHub) ListOpen(context.Context, string) ([]github.PullRequest, error) {
	return f.prs, f.err
}
func (f *fakeGitHub) Get(_ context.Context, _ string, n int) (github.PullRequest, error) {
	for _, p := range f.prs {
		if p.Number == n {
			return p, nil
		}
	}
	return github.PullRequest{}, github.ErrNotFound
}

type brokenStore struct{ preview.Store }

func (brokenStore) List(context.Context) ([]preview.Preview, error) {
	return nil, errors.New("connection refused to 10.0.0.1:6443")
}

func testCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.New([]catalog.Service{{
		Name: "pyqvault", Title: "PYQ Vault", Previewable: true, RepoSlug: "YashasviRasmit/bupyqs",
		RepoURL: "https://github.com/YashasviRasmit/bupyqs.git", Image: "ghcr.io/yashasvirasmit/pyqvault",
		ChartPath: "launchpad/charts/preview-app", DefaultRevision: "main", Port: 8080, HealthPath: "/healthz",
	}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func newTestServer(t *testing.T, store preview.Store, gh *fakeGitHub) http.Handler {
	t.Helper()
	cat := testCatalog(t)
	var prs preview.PullRequests
	var lister PullRequestLister
	if gh != nil {
		prs, lister = gh, gh
	}
	m := preview.NewManager(store, cat, prs, preview.Options{MaxPreviews: 2})
	return New(Deps{
		Manager: m, Catalog: cat, GitHub: lister, Mode: "test", Version: "v-test",
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Scaffold: scaffold.Options{PlatformRepoURL: "https://github.com/YashasviRasmit/bupyqs.git", PlatformChartPath: "launchpad/charts/preview-app"},
		Ready:    func(ctx context.Context) error { _, err := store.List(ctx); return err },
	})
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeJSON[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decoding %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestPreviewLifecycle(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)

	rec := do(t, h, "POST", "/api/v1/previews", `{"service":"pyqvault","ttlHours":2,"owner":"yashu"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	p := decodeJSON[preview.Preview](t, rec)
	if rec.Header().Get("Location") != "/api/v1/previews/"+p.Name || p.Owner != "yashu" {
		t.Errorf("Location %q, preview %+v", rec.Header().Get("Location"), p)
	}

	rec = do(t, h, "GET", "/api/v1/previews", "")
	list := decodeJSON[struct{ Items []preview.Preview }](t, rec)
	if rec.Code != 200 || len(list.Items) != 1 {
		t.Fatalf("list = %d %s", rec.Code, rec.Body)
	}

	rec = do(t, h, "POST", "/api/v1/previews/"+p.Name+"/extend", `{"hours":3}`)
	if got := decodeJSON[preview.Preview](t, rec); rec.Code != 200 || !got.ExpiresAt.Equal(p.ExpiresAt.Add(3*time.Hour)) {
		t.Errorf("extend = %d %s", rec.Code, rec.Body)
	}

	rec = do(t, h, "GET", "/api/v1/summary", "")
	sum := decodeJSON[Summary](t, rec)
	if sum.Total != 1 || sum.Manual != 1 || sum.Services != 1 || sum.MaxPreviews != 2 {
		t.Errorf("summary = %+v", sum)
	}

	if rec := do(t, h, "DELETE", "/api/v1/previews/"+p.Name, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete = %d %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, "GET", "/api/v1/previews/"+p.Name, ""); rec.Code != http.StatusNotFound {
		t.Errorf("get after delete = %d", rec.Code)
	}
}

func TestErrorMapping(t *testing.T) {
	store := preview.NewMemStore()
	store.Put(preview.Preview{Name: "pyqvault-pr-3", Service: "pyqvault", Kind: preview.KindPR})
	h := newTestServer(t, store, nil)
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/api/v1/previews", `{"service":"nope"}`, 400},
		{"POST", "/api/v1/previews", `{"service":"pyqvault","color":"red"}`, 400}, // unknown field
		{"POST", "/api/v1/previews", `not json`, 400},
		{"DELETE", "/api/v1/previews/pyqvault-pr-3", "", 409}, // PR previews belong to Argo CD
		{"POST", "/api/v1/previews/pyqvault-pr-3/extend", `{"hours":1}`, 409},
		{"GET", "/api/v1/previews/NOT_A_NAME", "", 404},
		{"GET", "/api/v1/nothing-here", "", 404},
		{"PUT", "/api/v1/previews", `{}`, 405},
		{"POST", "/api/v1/scaffold", `{"name":"Bad Name","template":"go-service","repoOwner":"acme"}`, 400},
		{"GET", "/api/v1/services/nope/pulls", "", 404},
	}
	for _, c := range cases {
		rec := do(t, h, c.method, c.path, c.body)
		if c.want == 405 && !strings.Contains(rec.Header().Get("Allow"), "GET") {
			t.Errorf("405 must list allowed methods, Allow = %q", rec.Header().Get("Allow"))
		}
		if rec.Code != c.want {
			t.Errorf("%s %s = %d, want %d (%s)", c.method, c.path, rec.Code, c.want, rec.Body)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s %s: errors must be JSON, got %q", c.method, c.path, rec.Header().Get("Content-Type"))
		}
	}
}

func TestLimitReachedIsConflict(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)
	for i := 0; i < 2; i++ {
		do(t, h, "POST", "/api/v1/previews", `{"service":"pyqvault"}`)
	}
	rec := do(t, h, "POST", "/api/v1/previews", `{"service":"pyqvault"}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "limit") {
		t.Errorf("third preview = %d %s", rec.Code, rec.Body)
	}
}

func TestJSONContentTypeIsRequired(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)
	req := httptest.NewRequest("POST", "/api/v1/previews", strings.NewReader(`{"service":"pyqvault"}`))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded") // what a cross-site form sends
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("form post = %d, want 415", rec.Code)
	}
}

func TestPullsMarksPreviews(t *testing.T) {
	gh := &fakeGitHub{prs: []github.PullRequest{
		{Number: 5, State: "open", HeadSHA: "abcdef1234567", Labels: []string{"preview"}},
		{Number: 6, State: "open", HeadSHA: "1234567abcdef", Labels: []string{}},
	}}
	store := preview.NewMemStore()
	store.Put(preview.Preview{Name: "pyqvault-pr-5", Service: "pyqvault", Kind: preview.KindPR, PR: 5})
	h := newTestServer(t, store, gh)
	rec := do(t, h, "GET", "/api/v1/services/pyqvault/pulls", "")
	body := decodeJSON[struct {
		Items     []PullRequestRow
		Available bool
	}](t, rec)
	if rec.Code != 200 || !body.Available || len(body.Items) != 2 {
		t.Fatalf("pulls = %d %s", rec.Code, rec.Body)
	}
	if !body.Items[0].HasPreviewLabel || len(body.Items[0].Previews) != 1 || body.Items[1].HasPreviewLabel || len(body.Items[1].Previews) != 0 {
		t.Errorf("rows = %+v", body.Items)
	}

	gh.err = errors.New("github: rate limit reached")
	if rec := do(t, h, "GET", "/api/v1/services/pyqvault/pulls", ""); rec.Code != http.StatusBadGateway {
		t.Errorf("GitHub failure = %d, want 502", rec.Code)
	}
}

func TestPullsWithoutGitHub(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)
	rec := do(t, h, "GET", "/api/v1/services/pyqvault/pulls", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"available":false`) {
		t.Errorf("pulls without GitHub = %d %s", rec.Code, rec.Body)
	}
}

func TestScaffoldReturnsZip(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)
	rec := do(t, h, "POST", "/api/v1/scaffold", `{"name":"hello","template":"static-site","repoOwner":"acme"}`)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" ||
		rec.Header().Get("Content-Disposition") != `attachment; filename="hello.zip"` || !strings.HasPrefix(rec.Body.String(), "PK") {
		t.Errorf("scaffold = %d %v", rec.Code, rec.Header())
	}
}

func TestProbesMetricsAndHeaders(t *testing.T) {
	store := preview.NewMemStore()
	h := newTestServer(t, store, nil)
	if rec := do(t, h, "GET", "/healthz", ""); rec.Code != 200 {
		t.Errorf("healthz = %d", rec.Code)
	}
	if rec := do(t, h, "GET", "/readyz", ""); rec.Code != 200 {
		t.Errorf("readyz = %d", rec.Code)
	}
	do(t, h, "POST", "/api/v1/previews", `{"service":"pyqvault"}`)
	rec := do(t, h, "GET", "/metrics", "")
	body := rec.Body.String()
	for _, want := range []string{
		`launchpad_http_requests_total{code="201",method="POST",route="POST /api/v1/previews"} 1`,
		`launchpad_previews_created_total{service="pyqvault"} 1`,
		`launchpad_previews{health="Healthy",kind="manual",service="pyqvault"} 1`,
		`launchpad_preview_store_up 1`,
		`launchpad_previews_expired 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q", want)
		}
	}
	if rec.Header().Get("X-Request-Id") == "" || rec.Header().Get("Content-Security-Policy") == "" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Errorf("headers = %v", rec.Header())
	}
}

func TestReadyzFailsWhenStoreIsDown(t *testing.T) {
	h := newTestServer(t, brokenStore{}, nil)
	if rec := do(t, h, "GET", "/readyz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz = %d, want 503", rec.Code)
	}
	rec := do(t, h, "GET", "/api/v1/previews", "")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "10.0.0.1") {
		t.Errorf("internal errors must not leak details: %d %s", rec.Code, rec.Body)
	}
	if body := do(t, h, "GET", "/metrics", "").Body.String(); !strings.Contains(body, "launchpad_preview_store_up 0") {
		t.Error("store_up must be 0 when the store fails")
	}
}

func TestUIFallbackNote(t *testing.T) {
	h := newTestServer(t, preview.NewMemStore(), nil)
	rec := do(t, h, "GET", "/", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "npm run build") {
		t.Errorf("/ without UI = %d %s", rec.Code, rec.Body)
	}
}
