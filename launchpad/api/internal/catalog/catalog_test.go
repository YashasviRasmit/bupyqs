package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pyqvault = `
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: pyqvault
  title: PYQ Vault
  description: Past question papers
  annotations:
    github.com/project-slug: YashasviRasmit/bupyqs
    launchpad.dev/image: ghcr.io/yashasvirasmit/pyqvault
    launchpad.dev/chart-path: launchpad/charts/preview-app
  tags: [website]
  links:
    - url: https://bupyqs.vercel.app
      title: Production
spec:
  type: website
  lifecycle: production
  owner: yashu
`

func TestParsePreviewableServiceFillsDefaults(t *testing.T) {
	s, err := Parse([]byte(pyqvault))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Previewable {
		t.Fatal("want previewable")
	}
	if s.RepoURL != "https://github.com/YashasviRasmit/bupyqs.git" {
		t.Errorf("RepoURL = %q", s.RepoURL)
	}
	if s.DefaultRevision != "main" || s.Port != 8080 || s.HealthPath != "/healthz" {
		t.Errorf("defaults not applied: %+v", s)
	}
	if len(s.Links) != 1 || s.Links[0].Title != "Production" {
		t.Errorf("links = %+v", s.Links)
	}
}

func TestParseServiceWithoutImageIsNotPreviewable(t *testing.T) {
	s, err := Parse([]byte("apiVersion: backstage.io/v1alpha1\nkind: Component\nmetadata:\n  name: docs\nspec:\n  type: documentation\n"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Previewable {
		t.Error("service without image and chart must not be previewable")
	}
	if s.Title != "docs" || s.Tags == nil || s.Links == nil {
		t.Errorf("title, tags and links need defaults so the UI never sees null: %+v", s)
	}
}

func TestParseRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"wrong kind":       strings.Replace(pyqvault, "kind: Component", "kind: API", 1),
		"not backstage":    strings.Replace(pyqvault, "backstage.io/v1alpha1", "v1", 1),
		"uppercase name":   strings.Replace(pyqvault, "name: pyqvault", "name: PyqVault", 1),
		"name too long":    strings.Replace(pyqvault, "name: pyqvault", "name: a-very-long-service-name-indeed", 1),
		"image with tag":   strings.Replace(pyqvault, "ghcr.io/yashasvirasmit/pyqvault", "ghcr.io/yashasvirasmit/pyqvault:v1", 1),
		"uppercase image":  strings.Replace(pyqvault, "ghcr.io/yashasvirasmit/pyqvault", "ghcr.io/YashasviRasmit/pyqvault", 1),
		"bad repo slug":    strings.Replace(pyqvault, "YashasviRasmit/bupyqs", "bupyqs", 1),
		"port not numeric": strings.Replace(pyqvault, "    launchpad.dev/image:", "    launchpad.dev/port: http\n    launchpad.dev/image:", 1),
		"not yaml":         "{{{",
	}
	for name, doc := range cases {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestImageWithRegistryPortIsAccepted(t *testing.T) {
	doc := strings.Replace(pyqvault, "ghcr.io/yashasvirasmit/pyqvault", "localhost:5000/pyqvault", 1)
	if _, err := Parse([]byte(doc)); err != nil {
		t.Fatalf("a registry with a port is not a tag: %v", err)
	}
}

func TestLoadDirSortsAndRejectsDuplicates(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("b.yaml", pyqvault)
	write("a.yml", "apiVersion: backstage.io/v1alpha1\nkind: Component\nmetadata:\n  name: alpha\n")
	c, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := c.List()
	if len(got) != 2 || got[0].Name != "alpha" || got[1].Name != "pyqvault" {
		t.Fatalf("List = %+v", got)
	}
	if _, ok := c.Get("pyqvault"); !ok {
		t.Error("Get(pyqvault) not found")
	}
	write("c.yaml", pyqvault)
	if _, err := LoadDir(dir); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Errorf("duplicate service: err = %v", err)
	}
}

func TestLoadDirEmpty(t *testing.T) {
	if _, err := LoadDir(t.TempDir()); err == nil {
		t.Error("empty dir must be an error, a portal with no services is a misconfiguration")
	}
}

func TestSharedChartFromAnotherRepository(t *testing.T) {
	doc := strings.Replace(pyqvault, "    launchpad.dev/chart-path:", "    launchpad.dev/chart-repo: https://github.com/acme/platform.git\n    launchpad.dev/chart-path:", 1)
	s, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if s.ChartRepoURL != "https://github.com/acme/platform.git" || s.ChartRevision != "main" {
		t.Errorf("shared chart = %q @ %q", s.ChartRepoURL, s.ChartRevision)
	}
	same := strings.Replace(pyqvault, "    launchpad.dev/chart-path:", "    launchpad.dev/chart-repo: https://github.com/YashasviRasmit/bupyqs.git\n    launchpad.dev/chart-path:", 1)
	if s, _ := Parse([]byte(same)); s.ChartRepoURL != "" {
		t.Errorf("a chart in the service's own repo is not a shared chart, got %q", s.ChartRepoURL)
	}
	bad := strings.Replace(pyqvault, "    launchpad.dev/chart-path:", "    launchpad.dev/chart-repo: git@github.com:acme/platform.git\n    launchpad.dev/chart-path:", 1)
	if _, err := Parse([]byte(bad)); err == nil {
		t.Error("ssh chart repo URL should be rejected")
	}
}
