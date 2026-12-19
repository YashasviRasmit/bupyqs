package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
)

type middleware func(http.Handler) http.Handler

// chain applies middlewares so the first one listed runs innermost.
func chain(h http.Handler, m ...middleware) http.Handler {
	for _, mw := range m {
		h = mw(h)
	}
	return h
}

type ctxKey int

const requestIDKey ctxKey = 0

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey).(string)
	return id
}

func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// statusRecorder remembers the status code a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// logAndMeasure gives every request an ID, logs it as JSON and records Prometheus metrics,
// labelled by route pattern (not raw path) so metrics stay low-cardinality.
func (s *server) logAndMeasure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := r.Header.Get("X-Request-Id")
		if id == "" || len(id) > 64 {
			id = newRequestID()
		}
		w.Header().Set("X-Request-Id", id)
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey, id))
		rec := &statusRecorder{ResponseWriter: w}

		next.ServeHTTP(rec, r)

		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		elapsed := time.Since(start)
		s.metrics.requests.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
		s.metrics.duration.WithLabelValues(r.Method, route).Observe(elapsed.Seconds())

		level := slog.LevelInfo
		switch r.URL.Path {
		case "/healthz", "/readyz", "/metrics":
			level = slog.LevelDebug // probes and scrapes would drown the log
		}
		if rec.status >= 500 {
			level = slog.LevelError
		}
		s.Logger.Log(r.Context(), level, "http request",
			"method", r.Method, "path", r.URL.Path, "route", route, "status", rec.status,
			"duration_ms", elapsed.Milliseconds(), "request_id", id)
	})
}

// recoverPanics turns a panic in a handler into a 500 instead of a dropped connection.
func (s *server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.Logger.Error("panic", "value", v, "stack", string(debug.Stack()), "request_id", requestID(r))
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// securityHeaders sets headers that stop the portal being framed or sniffed, and a Content
// Security Policy that only lets it load code from itself.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; "+
			"font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

type httpMetrics struct {
	requests        *prometheus.CounterVec
	duration        *prometheus.HistogramVec
	previewsCreated *prometheus.CounterVec
	previewsDeleted *prometheus.CounterVec
}

func newHTTPMetrics(reg prometheus.Registerer) *httpMetrics {
	m := &httpMetrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "launchpad_http_requests_total",
			Help: "HTTP requests handled, by method, route pattern and status code.",
		}, []string{"method", "route", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "launchpad_http_request_duration_seconds",
			Help:    "Time to handle an HTTP request, by method and route pattern.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}, []string{"method", "route"}),
		previewsCreated: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "launchpad_previews_created_total",
			Help: "Previews created from the portal, by service.",
		}, []string{"service"}),
		previewsDeleted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "launchpad_previews_deleted_total",
			Help: "Previews deleted from the portal, by reason.",
		}, []string{"reason"}),
	}
	reg.MustRegister(m.requests, m.duration, m.previewsCreated, m.previewsDeleted)
	return m
}

func metricsHandler(reg *prometheus.Registry) http.Handler {
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg})
}

// previewCollector reports the current previews on every scrape, read from the store.
type previewCollector struct {
	manager *preview.Manager
	logger  *slog.Logger
	count   *prometheus.Desc
	expired *prometheus.Desc
	up      *prometheus.Desc
}

func newPreviewCollector(m *preview.Manager, logger *slog.Logger) *previewCollector {
	return &previewCollector{
		manager: m,
		logger:  logger,
		count:   prometheus.NewDesc("launchpad_previews", "Preview environments, by service, kind and health.", []string{"service", "kind", "health"}, nil),
		expired: prometheus.NewDesc("launchpad_previews_expired", "Manual previews past their expiry that the janitor has not removed yet.", nil, nil),
		up:      prometheus.NewDesc("launchpad_preview_store_up", "1 when Launchpad could read previews from its store (Argo CD) on this scrape.", nil, nil),
	}
}

func (c *previewCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.count
	ch <- c.expired
	ch <- c.up
}

func (c *previewCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	items, err := c.manager.List(ctx)
	if err != nil {
		c.logger.Warn("metrics: listing previews", "err", err)
		ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 0)
		return
	}
	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, 1)
	type key struct{ service, kind, health string }
	counts := map[key]int{}
	expired := 0
	now := time.Now()
	for _, p := range items {
		counts[key{p.Service, string(p.Kind), p.Health}]++
		if p.Kind == preview.KindManual && p.ExpiresAt != nil && !p.ExpiresAt.After(now) {
			expired++
		}
	}
	for k, n := range counts {
		ch <- prometheus.MustNewConstMetric(c.count, prometheus.GaugeValue, float64(n), k.service, k.kind, k.health)
	}
	ch <- prometheus.MustNewConstMetric(c.expired, prometheus.GaugeValue, float64(expired))
}
