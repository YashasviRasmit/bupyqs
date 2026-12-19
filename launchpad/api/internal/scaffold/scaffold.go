// Package scaffold creates new services from Launchpad's golden-path templates.
//
// A golden path is the paved road a platform team offers: a new service that already has a
// Dockerfile, CI with security scanning, health checks and a catalog entry, so every team starts
// from the same good defaults instead of copying an old project.
package scaffold

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
)

//go:embed all:templates
var templatesFS embed.FS

// Template describes one golden path.
type Template struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Templates lists the available golden paths.
var Templates = []Template{
	{ID: "go-service", Title: "Go HTTP service", Description: "A small Go API with health checks, tests, a distroless image and CI."},
	{ID: "static-site", Title: "Static website", Description: "HTML served by an unprivileged nginx, with CI and image scanning."},
}

// Request is what the "New service" form sends.
type Request struct {
	Name        string `json:"name"`
	Template    string `json:"template"`
	RepoOwner   string `json:"repoOwner"` // GitHub user or organisation that will own the repository
	Owner       string `json:"owner"`     // team or person responsible, shown in the catalog
	Description string `json:"description"`
}

// Options are platform settings baked into generated files.
type Options struct {
	PlatformRepoURL   string // where the shared Helm chart lives
	PlatformChartPath string
}

// ValidationError is a problem with the request (HTTP 400).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

var githubOwnerRE = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)

type data struct {
	Name, Title, Description, Owner, RepoOwner, ImageOwner string
	PlatformRepoURL, PlatformChartPath                     string
}

// Generate renders a template into a zip archive whose files sit under a folder named after
// the service. It returns the archive bytes.
func Generate(req Request, opt Options) ([]byte, error) {
	if !catalog.ValidName(req.Name) {
		return nil, &ValidationError{"name must be lowercase letters, digits and dashes, start with a letter and be at most 20 characters"}
	}
	known := false
	for _, t := range Templates {
		known = known || t.ID == req.Template
	}
	if !known {
		return nil, &ValidationError{fmt.Sprintf("unknown template %q", req.Template)}
	}
	if !githubOwnerRE.MatchString(req.RepoOwner) {
		return nil, &ValidationError{"repository owner must be a GitHub user or organisation name"}
	}
	desc := strings.Join(strings.Fields(req.Description), " ") // one line, no control characters
	if desc == "" {
		desc = "A new service created with Launchpad."
	}
	if len(desc) > 200 {
		return nil, &ValidationError{"description must be at most 200 characters"}
	}
	owner := strings.Join(strings.Fields(req.Owner), " ")
	if owner == "" {
		owner = req.RepoOwner
	}
	if len(owner) > 64 {
		return nil, &ValidationError{"owner must be at most 64 characters"}
	}

	d := data{
		Name:              req.Name,
		Title:             titleCase(req.Name),
		Description:       desc,
		Owner:             owner,
		RepoOwner:         req.RepoOwner,
		ImageOwner:        strings.ToLower(req.RepoOwner), // container registries need lowercase names
		PlatformRepoURL:   opt.PlatformRepoURL,
		PlatformChartPath: opt.PlatformChartPath,
	}
	root := path.Join("templates", req.Template)
	var files []string
	err := fs.WalkDir(templatesFS, root, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			files = append(files, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	modified := time.Now().UTC()
	for _, f := range files {
		src, err := templatesFS.ReadFile(f)
		if err != nil {
			return nil, err
		}
		tmpl, err := template.New(f).Delims("[[", "]]").Funcs(template.FuncMap{"yaml": yamlString}).Option("missingkey=error").Parse(string(src))
		if err != nil {
			return nil, fmt.Errorf("template %s: %w", f, err)
		}
		var out bytes.Buffer
		if err := tmpl.Execute(&out, d); err != nil {
			return nil, fmt.Errorf("template %s: %w", f, err)
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(f, root+"/"), ".tmpl")
		w, err := zw.CreateHeader(&zip.FileHeader{Name: req.Name + "/" + rel, Method: zip.Deflate, Modified: modified})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(out.Bytes()); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// yamlString quotes s as a YAML double-quoted string. JSON strings are valid YAML.
func yamlString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func titleCase(name string) string {
	parts := strings.Split(name, "-")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
