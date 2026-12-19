package scaffold

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
)

var opts = Options{PlatformRepoURL: "https://github.com/YashasviRasmit/bupyqs.git", PlatformChartPath: "launchpad/charts/preview-app"}

func unzip(t *testing.T, b []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(rc)
		rc.Close()
		files[f.Name] = string(body)
	}
	return files
}

func TestGenerateStaticSite(t *testing.T) {
	b, err := Generate(Request{Name: "notes-site", Template: "static-site", RepoOwner: "YashasviRasmit",
		Description: `Notes <b>for</b> "exams"`}, opts)
	if err != nil {
		t.Fatal(err)
	}
	files := unzip(t, b)
	for _, want := range []string{"notes-site/index.html", "notes-site/Dockerfile", "notes-site/nginx.conf",
		"notes-site/catalog-info.yaml", "notes-site/.github/workflows/ci.yml", "notes-site/README.md"} {
		if _, ok := files[want]; !ok {
			t.Errorf("missing %s (have %v)", want, keys(files))
		}
	}
	if html := files["notes-site/index.html"]; !strings.Contains(html, "Notes &lt;b&gt;for&lt;/b&gt;") || strings.Contains(html, "[[") {
		t.Errorf("index.html must escape the description and leave no template markers:\n%s", html)
	}
	ci := files["notes-site/.github/workflows/ci.yml"]
	if !strings.Contains(ci, "ghcr.io/yashasvirasmit/notes-site") {
		t.Errorf("image must use the lowercase owner:\n%s", ci)
	}
	if !strings.Contains(ci, "${{ steps.meta.outputs.tags }}") || !strings.Contains(ci, "{{is_default_branch}}") {
		t.Error("GitHub Actions expressions must pass through untouched")
	}
	svc, err := catalog.Parse([]byte(files["notes-site/catalog-info.yaml"]))
	if err != nil {
		t.Fatalf("generated catalog entry does not parse: %v\n%s", err, files["notes-site/catalog-info.yaml"])
	}
	if !svc.Previewable || svc.Image != "ghcr.io/yashasvirasmit/notes-site" || svc.ChartRepoURL != opts.PlatformRepoURL || svc.Description != `Notes <b>for</b> "exams"` {
		t.Errorf("generated catalog entry is wrong: %+v", svc)
	}
}

func TestGeneratedGoServiceBuildsAndPassesItsTests(t *testing.T) {
	b, err := Generate(Request{Name: "hello-api", Template: "go-service", RepoOwner: "acme", Owner: "team-a"}, opts)
	if err != nil {
		t.Fatal(err)
	}
	files := unzip(t, b)
	if _, ok := files["hello-api/go.mod"]; !ok {
		t.Fatalf("the .tmpl suffix must be stripped, got %v", keys(files))
	}
	if testing.Short() {
		t.Skip("skipping go test of the generated service in -short mode")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(goBin, "test", "./...")
	cmd.Dir = filepath.Join(dir, "hello-api")
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated service fails go test: %v\n%s", err, out)
	}
}

func TestGenerateRejectsBadInput(t *testing.T) {
	cases := map[string]Request{
		"bad name":       {Name: "Hello_API", Template: "go-service", RepoOwner: "acme"},
		"unknown tmpl":   {Name: "hello", Template: "rails", RepoOwner: "acme"},
		"bad owner":      {Name: "hello", Template: "go-service", RepoOwner: "acme/evil"},
		"long desc":      {Name: "hello", Template: "go-service", RepoOwner: "acme", Description: strings.Repeat("a", 201)},
		"empty template": {Name: "hello", RepoOwner: "acme"},
	}
	for name, req := range cases {
		_, err := Generate(req, opts)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("%s: err = %v, want ValidationError", name, err)
		}
	}
}

func TestMultilineDescriptionIsFlattened(t *testing.T) {
	b, err := Generate(Request{Name: "hello", Template: "go-service", RepoOwner: "acme", Description: "line one\n// injected\nline two"}, opts)
	if err != nil {
		t.Fatal(err)
	}
	main := unzip(t, b)["hello/main.go"]
	if !strings.Contains(main, "// hello: line one // injected line two") {
		t.Errorf("description must stay on one comment line:\n%s", main[:200])
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
