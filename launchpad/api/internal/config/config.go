// Package config reads Launchpad's settings from environment variables, the usual way to
// configure a container (see https://12factor.net/config).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Modes Launchpad can run in.
const (
	ModeKubernetes = "kubernetes" // previews are Argo CD Applications in a real cluster
	ModeDemo       = "demo"       // previews live in memory, with sample data; no cluster needed
)

// Config holds every setting. Field comments name the environment variable and its default.
type Config struct {
	Addr       string // LAUNCHPAD_ADDR, ":8080"
	Mode       string // LAUNCHPAD_MODE, "kubernetes"
	CatalogDir string // LAUNCHPAD_CATALOG_DIR, "/etc/launchpad/catalog"

	ArgoNamespace    string // LAUNCHPAD_ARGOCD_NAMESPACE, "argocd"
	ArgoProject      string // LAUNCHPAD_ARGOCD_PROJECT, "previews"
	GatewayName      string // LAUNCHPAD_GATEWAY_NAME, "launchpad"
	GatewayNamespace string // LAUNCHPAD_GATEWAY_NAMESPACE, "launchpad"

	BaseDomain       string        // LAUNCHPAD_BASE_DOMAIN, "localtest.me" (every subdomain points to 127.0.0.1)
	Scheme           string        // LAUNCHPAD_URL_SCHEME, "http"
	PublicPort       int           // LAUNCHPAD_PUBLIC_PORT, 80
	DefaultTTL       time.Duration // LAUNCHPAD_DEFAULT_TTL_HOURS, 4
	MaxTTL           time.Duration // LAUNCHPAD_MAX_TTL_HOURS, 72
	MaxPreviews      int           // LAUNCHPAD_MAX_PREVIEWS, 10
	RevisionOverride string        // LAUNCHPAD_REVISION_OVERRIDE, "" (set to test a branch before it is merged)
	JanitorInterval  time.Duration // LAUNCHPAD_JANITOR_INTERVAL, "0s" in kubernetes mode (a CronJob runs it), "30s" in demo mode

	GitHubToken   string // GITHUB_TOKEN, "" (public repositories work without one, at a lower rate limit)
	GitHubEnabled bool   // LAUNCHPAD_GITHUB_ENABLED, true

	PlatformRepoURL   string // LAUNCHPAD_PLATFORM_REPO_URL, "https://github.com/YashasviRasmit/bupyqs.git"
	PlatformChartPath string // LAUNCHPAD_PLATFORM_CHART_PATH, "launchpad/charts/preview-app"

	LinkArgoCD     string // LAUNCHPAD_LINK_ARGOCD, "http://argocd.localtest.me"
	LinkGrafana    string // LAUNCHPAD_LINK_GRAFANA, "http://grafana.localtest.me"
	LinkPrometheus string // LAUNCHPAD_LINK_PROMETHEUS, "http://prometheus.localtest.me"
	LinkRepo       string // LAUNCHPAD_LINK_REPO, "https://github.com/YashasviRasmit/bupyqs"
}

// FromEnv reads the configuration from the process environment.
func FromEnv() (Config, error) { return Load(os.Getenv) }

// Load reads the configuration through getenv, so tests can pass a map.
func Load(getenv func(string) string) (Config, error) {
	str := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}
	var errs []string
	num := func(key string, def int) int {
		v := strings.TrimSpace(getenv(key))
		if v == "" {
			return def
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			errs = append(errs, fmt.Sprintf("%s must be a whole number, got %q", key, v))
			return def
		}
		return n
	}
	boolean := func(key string, def bool) bool {
		v := strings.TrimSpace(getenv(key))
		if v == "" {
			return def
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s must be true or false, got %q", key, v))
			return def
		}
		return b
	}

	c := Config{
		Addr:              str("LAUNCHPAD_ADDR", ":8080"),
		Mode:              str("LAUNCHPAD_MODE", ModeKubernetes),
		CatalogDir:        str("LAUNCHPAD_CATALOG_DIR", "/etc/launchpad/catalog"),
		ArgoNamespace:     str("LAUNCHPAD_ARGOCD_NAMESPACE", "argocd"),
		ArgoProject:       str("LAUNCHPAD_ARGOCD_PROJECT", "previews"),
		GatewayName:       str("LAUNCHPAD_GATEWAY_NAME", "launchpad"),
		GatewayNamespace:  str("LAUNCHPAD_GATEWAY_NAMESPACE", "launchpad"),
		BaseDomain:        str("LAUNCHPAD_BASE_DOMAIN", "localtest.me"),
		Scheme:            str("LAUNCHPAD_URL_SCHEME", "http"),
		PublicPort:        num("LAUNCHPAD_PUBLIC_PORT", 80),
		DefaultTTL:        time.Duration(num("LAUNCHPAD_DEFAULT_TTL_HOURS", 4)) * time.Hour,
		MaxTTL:            time.Duration(num("LAUNCHPAD_MAX_TTL_HOURS", 72)) * time.Hour,
		MaxPreviews:       num("LAUNCHPAD_MAX_PREVIEWS", 10),
		RevisionOverride:  str("LAUNCHPAD_REVISION_OVERRIDE", ""),
		GitHubToken:       strings.TrimSpace(getenv("GITHUB_TOKEN")),
		GitHubEnabled:     boolean("LAUNCHPAD_GITHUB_ENABLED", true),
		PlatformRepoURL:   str("LAUNCHPAD_PLATFORM_REPO_URL", "https://github.com/YashasviRasmit/bupyqs.git"),
		PlatformChartPath: str("LAUNCHPAD_PLATFORM_CHART_PATH", "launchpad/charts/preview-app"),
		LinkArgoCD:        str("LAUNCHPAD_LINK_ARGOCD", "http://argocd.localtest.me"),
		LinkGrafana:       str("LAUNCHPAD_LINK_GRAFANA", "http://grafana.localtest.me"),
		LinkPrometheus:    str("LAUNCHPAD_LINK_PROMETHEUS", "http://prometheus.localtest.me"),
		LinkRepo:          str("LAUNCHPAD_LINK_REPO", "https://github.com/YashasviRasmit/bupyqs"),
	}

	defaultJanitor := "0s"
	if c.Mode == ModeDemo {
		defaultJanitor = "30s"
	}
	janitor := str("LAUNCHPAD_JANITOR_INTERVAL", defaultJanitor)
	d, err := time.ParseDuration(janitor)
	if err != nil || d < 0 {
		errs = append(errs, fmt.Sprintf("LAUNCHPAD_JANITOR_INTERVAL must be a duration like 30s or 5m, got %q", janitor))
	}
	c.JanitorInterval = d

	if c.Mode != ModeKubernetes && c.Mode != ModeDemo {
		errs = append(errs, fmt.Sprintf("LAUNCHPAD_MODE must be %q or %q, got %q", ModeKubernetes, ModeDemo, c.Mode))
	}
	if c.Scheme != "http" && c.Scheme != "https" {
		errs = append(errs, fmt.Sprintf("LAUNCHPAD_URL_SCHEME must be http or https, got %q", c.Scheme))
	}
	if c.DefaultTTL <= 0 || c.MaxTTL <= 0 || c.DefaultTTL > c.MaxTTL {
		errs = append(errs, "LAUNCHPAD_DEFAULT_TTL_HOURS must be at least 1 and no more than LAUNCHPAD_MAX_TTL_HOURS")
	}
	if c.MaxPreviews < 1 {
		errs = append(errs, "LAUNCHPAD_MAX_PREVIEWS must be at least 1")
	}
	if c.PublicPort < 1 || c.PublicPort > 65535 {
		errs = append(errs, "LAUNCHPAD_PUBLIC_PORT must be a port number")
	}
	if len(errs) > 0 {
		return Config{}, fmt.Errorf("invalid configuration:\n  %s", strings.Join(errs, "\n  "))
	}
	return c, nil
}
