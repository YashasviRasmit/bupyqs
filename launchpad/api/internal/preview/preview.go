// Package preview holds the core of Launchpad: what a preview environment is, the rules for
// creating, extending and deleting one, and the Store interface the rules run against.
//
// A preview environment is one running copy of a service, built from a pull request or from
// main, in its own Kubernetes namespace and at its own URL. The rules live here; how previews
// are stored (as Argo CD Applications, or in memory for demos and tests) lives in the stores.
package preview

import (
	"context"
	"errors"
	"time"
)

// Kind says how a preview was created, which decides who may delete it.
type Kind string

const (
	// KindPR previews are created by the Argo CD pull-request generator for every open pull
	// request with the "preview" label, and removed when the pull request closes.
	KindPR Kind = "pr"
	// KindManual previews are created from the portal and deleted by the janitor when their
	// time to live runs out.
	KindManual Kind = "manual"
)

// Health values, the same words Argo CD uses so the UI can show either.
const (
	HealthHealthy     = "Healthy"
	HealthProgressing = "Progressing"
	HealthDegraded    = "Degraded"
	HealthMissing     = "Missing"
	HealthSuspended   = "Suspended"
	HealthUnknown     = "Unknown"
)

// Preview is a preview environment as the API and the UI see it.
type Preview struct {
	Name      string     `json:"name"`
	Service   string     `json:"service"`
	Kind      Kind       `json:"kind"`
	Ref       string     `json:"ref"`          // what it was built from: "main" or "pr-12"
	PR        int        `json:"pr,omitempty"` // pull request number, 0 for main
	Revision  string     `json:"revision"`     // git revision Argo CD deploys
	ImageTag  string     `json:"imageTag"`
	Owner     string     `json:"owner"`
	Namespace string     `json:"namespace"`
	URL       string     `json:"url"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"` // nil for PR previews: they live as long as the PR
	Health    string     `json:"health"`
	Sync      string     `json:"sync"`
	Message   string     `json:"message,omitempty"` // why it is unhealthy, when Argo CD says
}

// Spec is everything a Store needs to create a preview. The Manager fills it in.
type Spec struct {
	Name      string
	Service   string
	Kind      Kind
	Ref       string
	PR        int
	RepoURL   string
	ChartPath string
	Revision  string
	Image     string
	ImageTag  string
	Port      int
	Health    string // health check path
	Host      string
	URL       string
	Namespace string
	Owner     string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

// Store keeps previews. Implementations must be safe for concurrent use.
type Store interface {
	List(ctx context.Context) ([]Preview, error)
	Get(ctx context.Context, name string) (Preview, error)
	Create(ctx context.Context, spec Spec) (Preview, error)
	SetExpiry(ctx context.Context, name string, at time.Time) (Preview, error)
	Delete(ctx context.Context, name string) error
}

// Errors returned by stores and the Manager. The HTTP layer maps them to status codes.
var (
	ErrNotFound      = errors.New("preview not found")
	ErrAlreadyExists = errors.New("a preview with this name already exists")
	ErrLimitReached  = errors.New("preview limit reached: delete a preview or wait for one to expire")
	ErrNotManual     = errors.New("pull request previews follow their pull request: remove the preview label or close the pull request to delete it")
)

// ValidationError is a problem with the request itself (HTTP 400).
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(msg string) error { return &ValidationError{Msg: msg} }
