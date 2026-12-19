// Package catalog loads the service catalog: one Backstage-style catalog-info YAML file per service.
//
// Launchpad reads the same file format Backstage (the open-source developer portal from Spotify)
// uses, so the catalog could be imported into Backstage later without changes. Launchpad-specific
// settings live in metadata.annotations under the launchpad.dev/ prefix.
package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"sigs.k8s.io/yaml"
)

// Annotation keys read from catalog files.
const (
	AnnotationRepoSlug        = "github.com/project-slug"        // owner/name of the GitHub repository
	AnnotationImage           = "launchpad.dev/image"            // container image repository, without a tag
	AnnotationChartPath       = "launchpad.dev/chart-path"       // Helm chart path inside the chart repository
	AnnotationChartRepo       = "launchpad.dev/chart-repo"       // git URL of a shared chart; default: the service's own repo
	AnnotationChartRevision   = "launchpad.dev/chart-revision"   // git revision of the shared chart; default "main"
	AnnotationDefaultRevision = "launchpad.dev/default-revision" // git revision used for "main" previews
	AnnotationPort            = "launchpad.dev/port"             // port the container listens on
	AnnotationHealthPath      = "launchpad.dev/health-path"      // HTTP path for liveness and readiness probes
)

// Link is a named URL shown on a service card.
type Link struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// Service is one entry of the catalog, flattened for the API and the UI.
type Service struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Type            string   `json:"type"`
	Lifecycle       string   `json:"lifecycle"`
	Owner           string   `json:"owner"`
	System          string   `json:"system,omitempty"`
	Tags            []string `json:"tags"`
	Links           []Link   `json:"links"`
	RepoSlug        string   `json:"repoSlug,omitempty"`
	RepoURL         string   `json:"repoUrl,omitempty"`
	Image           string   `json:"image,omitempty"`
	ChartPath       string   `json:"chartPath,omitempty"`
	ChartRepoURL    string   `json:"chartRepoUrl,omitempty"`  // set only when the chart lives in another repository
	ChartRevision   string   `json:"chartRevision,omitempty"` // revision of that shared chart
	DefaultRevision string   `json:"defaultRevision,omitempty"`
	Port            int      `json:"port,omitempty"`
	HealthPath      string   `json:"healthPath,omitempty"`
	// Previewable is true when the service has everything needed to deploy a preview.
	Previewable bool `json:"previewable"`
}

// entity mirrors the parts of a Backstage catalog entity that Launchpad reads.
type entity struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name        string            `json:"name"`
		Title       string            `json:"title"`
		Description string            `json:"description"`
		Annotations map[string]string `json:"annotations"`
		Tags        []string          `json:"tags"`
		Links       []Link            `json:"links"`
	} `json:"metadata"`
	Spec struct {
		Type      string `json:"type"`
		Lifecycle string `json:"lifecycle"`
		Owner     string `json:"owner"`
		System    string `json:"system"`
	} `json:"spec"`
}

// Service names become part of Kubernetes object names and hostnames, so they must be short
// DNS labels: lowercase letters, digits and dashes, starting with a letter.
var nameRE = regexp.MustCompile(`^[a-z]([a-z0-9-]{0,18}[a-z0-9])?$`)

// ValidName reports whether s can be used as a service name.
func ValidName(s string) bool { return nameRE.MatchString(s) }

// Catalog is an in-memory, read-only set of services.
type Catalog struct {
	byName map[string]Service
	sorted []Service
}

// New builds a catalog from services, rejecting duplicates.
func New(services []Service) (*Catalog, error) {
	c := &Catalog{byName: map[string]Service{}}
	for _, s := range services {
		if _, dup := c.byName[s.Name]; dup {
			return nil, fmt.Errorf("catalog: service %q is defined twice", s.Name)
		}
		c.byName[s.Name] = s
		c.sorted = append(c.sorted, s)
	}
	sort.Slice(c.sorted, func(i, j int) bool { return c.sorted[i].Name < c.sorted[j].Name })
	return c, nil
}

// LoadDir reads every *.yaml and *.yml file in dir. Each file holds one Component entity.
func LoadDir(dir string) (*Catalog, error) {
	var files []string
	for _, pattern := range []string{"*.yaml", "*.yml"} {
		m, err := filepath.Glob(filepath.Join(dir, pattern))
		if err != nil {
			return nil, err
		}
		files = append(files, m...)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("catalog: no *.yaml files in %s", dir)
	}
	sort.Strings(files)
	var services []Service
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		s, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("catalog: %s: %w", filepath.Base(f), err)
		}
		services = append(services, s)
	}
	return New(services)
}

// Parse turns one catalog-info YAML document into a Service and validates it.
func Parse(data []byte) (Service, error) {
	// A lenient parse: Backstage entities may carry fields Launchpad does not read.
	var e entity
	if err := yaml.Unmarshal(data, &e); err != nil {
		return Service{}, err
	}
	if e.Kind != "Component" {
		return Service{}, fmt.Errorf("kind must be Component, got %q", e.Kind)
	}
	if !strings.HasPrefix(e.APIVersion, "backstage.io/") {
		return Service{}, fmt.Errorf("apiVersion must be backstage.io/..., got %q", e.APIVersion)
	}
	if !ValidName(e.Metadata.Name) {
		return Service{}, fmt.Errorf("metadata.name %q must be a lowercase DNS label of at most 20 characters", e.Metadata.Name)
	}
	a := e.Metadata.Annotations
	s := Service{
		Name:            e.Metadata.Name,
		Title:           e.Metadata.Title,
		Description:     e.Metadata.Description,
		Type:            e.Spec.Type,
		Lifecycle:       e.Spec.Lifecycle,
		Owner:           e.Spec.Owner,
		System:          e.Spec.System,
		Tags:            e.Metadata.Tags,
		Links:           e.Metadata.Links,
		RepoSlug:        a[AnnotationRepoSlug],
		Image:           a[AnnotationImage],
		ChartPath:       a[AnnotationChartPath],
		ChartRepoURL:    a[AnnotationChartRepo],
		ChartRevision:   a[AnnotationChartRevision],
		DefaultRevision: a[AnnotationDefaultRevision],
		HealthPath:      a[AnnotationHealthPath],
	}
	if s.Title == "" {
		s.Title = s.Name
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Links == nil {
		s.Links = []Link{}
	}
	if s.RepoSlug != "" {
		if strings.Count(s.RepoSlug, "/") != 1 {
			return Service{}, fmt.Errorf("%s must look like owner/name, got %q", AnnotationRepoSlug, s.RepoSlug)
		}
		s.RepoURL = "https://github.com/" + s.RepoSlug + ".git"
	}
	if s.Image != "" && (strings.ToLower(s.Image) != s.Image || strings.Contains(s.Image, "@") || strings.Contains(lastSegment(s.Image), ":")) {
		return Service{}, fmt.Errorf("%s must be a lowercase image repository without a tag or digest, got %q", AnnotationImage, s.Image)
	}
	if s.ChartRepoURL != "" {
		if !strings.HasPrefix(s.ChartRepoURL, "https://") {
			return Service{}, fmt.Errorf("%s must be an https git URL, got %q", AnnotationChartRepo, s.ChartRepoURL)
		}
		if s.ChartRepoURL == s.RepoURL {
			s.ChartRepoURL = "" // same repository: the chart follows the code's revision
		} else if s.ChartRevision == "" {
			s.ChartRevision = "main"
		}
	}
	if p := a[AnnotationPort]; p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return Service{}, fmt.Errorf("%s must be a port number, got %q", AnnotationPort, p)
		}
		s.Port = port
	}
	s.Previewable = s.RepoSlug != "" && s.Image != "" && s.ChartPath != ""
	if s.Previewable {
		if s.DefaultRevision == "" {
			s.DefaultRevision = "main"
		}
		if s.Port == 0 {
			s.Port = 8080
		}
		if s.HealthPath == "" {
			s.HealthPath = "/healthz"
		}
	}
	return s, nil
}

func lastSegment(image string) string {
	if i := strings.LastIndex(image, "/"); i >= 0 {
		return image[i+1:]
	}
	return image
}

// List returns all services sorted by name.
func (c *Catalog) List() []Service {
	out := make([]Service, len(c.sorted))
	copy(out, c.sorted)
	return out
}

// Get returns the service with the given name.
func (c *Catalog) Get(name string) (Service, bool) {
	s, ok := c.byName[name]
	return s, ok
}
