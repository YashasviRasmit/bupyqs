// Package httpapi is Launchpad's REST API and the web server for the portal UI.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/scaffold"
)

// PullRequestLister lists open pull requests of a repository.
type PullRequestLister interface {
	ListOpen(ctx context.Context, repo string) ([]github.PullRequest, error)
}

// Links are the platform tools the portal links to.
type Links struct {
	ArgoCD     string `json:"argocd"`
	Grafana    string `json:"grafana"`
	Prometheus string `json:"prometheus"`
	Repo       string `json:"repo"`
}

// Deps is everything the server needs.
type Deps struct {
	Manager  *preview.Manager
	Catalog  *catalog.Catalog
	GitHub   PullRequestLister // nil when GitHub is turned off
	Scaffold scaffold.Options
	Links    Links
	Mode     string
	Version  string
	Logger   *slog.Logger
	Registry *prometheus.Registry
	UI       http.Handler // nil serves a short note instead of the portal
	Ready    func(ctx context.Context) error
}

type server struct {
	Deps
	metrics *httpMetrics
}

// New returns the HTTP handler with every route, metrics and logging in place.
func New(d Deps) http.Handler {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Registry == nil {
		d.Registry = prometheus.NewRegistry()
	}
	s := &server{Deps: d, metrics: newHTTPMetrics(d.Registry)}
	d.Registry.MustRegister(newPreviewCollector(d.Manager, d.Logger))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeText(w, "ok") })
	mux.HandleFunc("GET /readyz", s.readyz)
	mux.Handle("GET /metrics", metricsHandler(d.Registry))

	api := http.NewServeMux()
	api.HandleFunc("GET /api/v1/config", s.getConfig)
	api.HandleFunc("GET /api/v1/summary", s.getSummary)
	api.HandleFunc("GET /api/v1/services", s.listServices)
	api.HandleFunc("GET /api/v1/services/{name}/pulls", s.listPulls)
	api.HandleFunc("GET /api/v1/previews", s.listPreviews)
	api.HandleFunc("POST /api/v1/previews", s.createPreview)
	api.HandleFunc("GET /api/v1/previews/{name}", s.getPreview)
	api.HandleFunc("POST /api/v1/previews/{name}/extend", s.extendPreview)
	api.HandleFunc("DELETE /api/v1/previews/{name}", s.deletePreview)
	api.HandleFunc("GET /api/v1/templates", s.listTemplates)
	api.HandleFunc("POST /api/v1/scaffold", s.scaffold)
	mux.Handle("/api/", jsonRouteErrors(api))

	ui := d.UI
	if ui == nil {
		ui = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeText(w, "Launchpad API is running. The portal UI is not built into this binary: run `npm run build` in launchpad/web.")
		})
	}
	mux.Handle("/", ui)

	return chain(mux, s.recoverPanics, s.logAndMeasure, securityHeaders)
}

// jsonRouteErrors answers unknown API routes (404) and wrong methods (405, with Allow) in JSON,
// like every other API error, instead of the mux's plain-text replies.
func jsonRouteErrors(api *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := api.Handler(r); pattern != "" {
			api.ServeHTTP(w, r)
			return
		}
		probe := &headerOnly{header: http.Header{}}
		api.ServeHTTP(probe, r)
		msg := "no such API route"
		if probe.status == http.StatusMethodNotAllowed {
			msg = "method not allowed"
			w.Header().Set("Allow", probe.header.Get("Allow"))
		}
		writeError(w, probe.status, msg)
	})
}

// headerOnly records the status and headers a handler writes and drops the body.
type headerOnly struct {
	header http.Header
	status int
}

func (h *headerOnly) Header() http.Header         { return h.header }
func (h *headerOnly) Write(b []byte) (int, error) { return len(b), nil }
func (h *headerOnly) WriteHeader(code int)        { h.status = code }

func (s *server) readyz(w http.ResponseWriter, r *http.Request) {
	if s.Ready != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := s.Ready(ctx); err != nil {
			s.Logger.Warn("not ready", "err", err)
			writeError(w, http.StatusServiceUnavailable, "not ready: "+err.Error())
			return
		}
	}
	writeText(w, "ready")
}

func (s *server) getConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"mode":     s.Mode,
		"version":  s.Version,
		"links":    s.Links,
		"settings": s.Manager.Settings(),
		"github":   s.GitHub != nil,
	})
}

// Summary is what the overview page's stat tiles show.
type Summary struct {
	Total        int `json:"total"`
	Healthy      int `json:"healthy"`
	Progressing  int `json:"progressing"`
	Degraded     int `json:"degraded"`
	FromPRs      int `json:"fromPullRequests"`
	Manual       int `json:"manual"`
	ExpiringSoon int `json:"expiringSoon"` // manual previews with less than an hour left
	Services     int `json:"services"`
	MaxPreviews  int `json:"maxPreviews"`
}

func (s *server) getSummary(w http.ResponseWriter, r *http.Request) {
	items, err := s.Manager.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sum := Summary{Total: len(items), Services: len(s.Catalog.List()), MaxPreviews: s.Manager.Settings().MaxPreviews}
	soon := time.Now().Add(time.Hour)
	for _, p := range items {
		switch p.Health {
		case preview.HealthHealthy:
			sum.Healthy++
		case preview.HealthProgressing, preview.HealthMissing:
			sum.Progressing++
		case preview.HealthDegraded:
			sum.Degraded++
		}
		if p.Kind == preview.KindPR {
			sum.FromPRs++
		} else {
			sum.Manual++
			if p.ExpiresAt != nil && p.ExpiresAt.Before(soon) {
				sum.ExpiringSoon++
			}
		}
	}
	writeJSON(w, http.StatusOK, sum)
}

func (s *server) listServices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.Catalog.List()})
}

// PullRequestRow is an open pull request and whether it already has previews.
type PullRequestRow struct {
	github.PullRequest
	HasPreviewLabel bool     `json:"hasPreviewLabel"` // Argo CD deploys it automatically
	Previews        []string `json:"previews"`        // names of previews built from it
}

func (s *server) listPulls(w http.ResponseWriter, r *http.Request) {
	svc, ok := s.Catalog.Get(r.PathValue("name"))
	if !ok {
		writeError(w, http.StatusNotFound, "unknown service")
		return
	}
	if s.GitHub == nil || svc.RepoSlug == "" {
		writeJSON(w, http.StatusOK, map[string]any{"items": []PullRequestRow{}, "available": false})
		return
	}
	prs, err := s.GitHub.ListOpen(r.Context(), svc.RepoSlug)
	if err != nil {
		s.Logger.Warn("listing pull requests", "repo", svc.RepoSlug, "err", err)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	items, err := s.Manager.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	rows := make([]PullRequestRow, 0, len(prs))
	for _, pr := range prs {
		row := PullRequestRow{PullRequest: pr, Previews: []string{}}
		for _, l := range pr.Labels {
			row.HasPreviewLabel = row.HasPreviewLabel || l == "preview"
		}
		for _, p := range items {
			if p.Service == svc.Name && p.PR == pr.Number {
				row.Previews = append(row.Previews, p.Name)
			}
		}
		rows = append(rows, row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows, "available": true})
}

func (s *server) listPreviews(w http.ResponseWriter, r *http.Request) {
	items, err := s.Manager.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *server) getPreview(w http.ResponseWriter, r *http.Request) {
	p, err := s.Manager.Get(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *server) createPreview(w http.ResponseWriter, r *http.Request) {
	var req preview.CreateRequest
	if !s.decode(w, r, &req) {
		return
	}
	p, err := s.Manager.Create(r.Context(), req)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.metrics.previewsCreated.WithLabelValues(p.Service).Inc()
	s.Logger.Info("preview created", "preview", p.Name, "service", p.Service, "ref", p.Ref, "owner", p.Owner, "request_id", requestID(r))
	w.Header().Set("Location", "/api/v1/previews/"+p.Name)
	writeJSON(w, http.StatusCreated, p)
}

func (s *server) extendPreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Hours int `json:"hours"`
	}
	if !s.decode(w, r, &body) {
		return
	}
	p, err := s.Manager.Extend(r.Context(), r.PathValue("name"), body.Hours)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.Logger.Info("preview extended", "preview", p.Name, "expires_at", p.ExpiresAt, "request_id", requestID(r))
	writeJSON(w, http.StatusOK, p)
}

func (s *server) deletePreview(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := s.Manager.Delete(r.Context(), name); err != nil {
		s.fail(w, r, err)
		return
	}
	s.metrics.previewsDeleted.WithLabelValues("user").Inc()
	s.Logger.Info("preview deleted", "preview", name, "request_id", requestID(r))
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) listTemplates(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": scaffold.Templates})
}

func (s *server) scaffold(w http.ResponseWriter, r *http.Request) {
	var req scaffold.Request
	if !s.decode(w, r, &req) {
		return
	}
	zipBytes, err := scaffold.Generate(req, s.Scaffold)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.Logger.Info("service scaffolded", "name", req.Name, "template", req.Template, "request_id", requestID(r))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, req.Name+".zip"))
	_, _ = w.Write(zipBytes)
}

// decode reads a JSON body. Requiring the JSON content type also blocks simple cross-site form
// posts, since browsers cannot send application/json from another site without CORS approval.
func (s *server) decode(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "send a JSON body with Content-Type: application/json")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

// fail maps an error to an HTTP status. Unknown errors are logged and hidden from the client.
func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var pv *preview.ValidationError
	var sv *scaffold.ValidationError
	switch {
	case errors.As(err, &pv), errors.As(err, &sv):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, preview.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, preview.ErrAlreadyExists), errors.Is(err, preview.ErrNotManual), errors.Is(err, preview.ErrLimitReached):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, context.Canceled):
		// The client went away; nothing useful to send.
	default:
		s.Logger.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err, "request_id", requestID(r))
		writeError(w, http.StatusInternalServerError, "internal error, see the server log for request "+requestID(r))
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeText(w http.ResponseWriter, s string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(strings.TrimSpace(s) + "\n"))
}
