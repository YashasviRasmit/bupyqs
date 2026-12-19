package preview

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
)

// Catalog is the part of the service catalog the Manager needs.
type Catalog interface {
	Get(name string) (catalog.Service, bool)
}

// PullRequests looks up a pull request on GitHub.
type PullRequests interface {
	Get(ctx context.Context, repo string, number int) (github.PullRequest, error)
}

// Options tune the Manager. Zero values get the defaults noted on each field.
type Options struct {
	BaseDomain       string        // previews live at <name>.<BaseDomain>; default "localtest.me"
	Scheme           string        // "http" or "https"; default "http"
	PublicPort       int           // port in preview URLs; 0 or the scheme's default port leaves it out
	NamespacePrefix  string        // default "preview-"
	DefaultTTL       time.Duration // default 4h
	MaxTTL           time.Duration // default 72h
	MaxPreviews      int           // most manual previews at once; default 10
	RevisionOverride string        // when set, "main" previews deploy this git revision instead of the catalog's
	Now              func() time.Time
	Suffix           func() string // random part of new names; default 4 random lowercase letters and digits
}

// Manager applies Launchpad's rules on top of a Store.
type Manager struct {
	store   Store
	catalog Catalog
	prs     PullRequests // nil when GitHub is not configured
	opt     Options
}

// NewManager returns a Manager. prs may be nil, which turns off pull request previews from the portal.
func NewManager(store Store, cat Catalog, prs PullRequests, opt Options) *Manager {
	if opt.BaseDomain == "" {
		opt.BaseDomain = "localtest.me"
	}
	if opt.Scheme == "" {
		opt.Scheme = "http"
	}
	if opt.NamespacePrefix == "" {
		opt.NamespacePrefix = "preview-"
	}
	if opt.DefaultTTL == 0 {
		opt.DefaultTTL = 4 * time.Hour
	}
	if opt.MaxTTL == 0 {
		opt.MaxTTL = 72 * time.Hour
	}
	if opt.MaxPreviews == 0 {
		opt.MaxPreviews = 10
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.Suffix == nil {
		opt.Suffix = randomSuffix
	}
	return &Manager{store: store, catalog: cat, prs: prs, opt: opt}
}

// Settings reports the limits the UI should show in its forms.
type Settings struct {
	BaseDomain     string `json:"baseDomain"`
	DefaultTTLHrs  int    `json:"defaultTtlHours"`
	MaxTTLHrs      int    `json:"maxTtlHours"`
	MaxPreviews    int    `json:"maxPreviews"`
	PRPreviewsFrom bool   `json:"prPreviewsFromPortal"`
}

// Settings returns the Manager's limits.
func (m *Manager) Settings() Settings {
	return Settings{
		BaseDomain:     m.opt.BaseDomain,
		DefaultTTLHrs:  int(m.opt.DefaultTTL / time.Hour),
		MaxTTLHrs:      int(m.opt.MaxTTL / time.Hour),
		MaxPreviews:    m.opt.MaxPreviews,
		PRPreviewsFrom: m.prs != nil,
	}
}

// CreateRequest is what the portal sends to create a preview.
type CreateRequest struct {
	Service  string `json:"service"`
	Source   string `json:"source"` // "main" (default) or "pr"
	PR       int    `json:"pr,omitempty"`
	TTLHours int    `json:"ttlHours,omitempty"` // 0 means the default
	Owner    string `json:"owner,omitempty"`
}

var ownerRE = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,64}$`)

// nameRE matches names this package can create: a DNS label of at most 40 characters, so that
// "preview-" plus the name still fits in a 63-character namespace name.
var nameRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$`)

// ValidName reports whether s could be a preview name. Use it to reject bad URLs early.
func ValidName(s string) bool { return nameRE.MatchString(s) }

// List returns every preview, newest first.
func (m *Manager) List(ctx context.Context) ([]Preview, error) {
	items, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if !items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].CreatedAt.After(items[j].CreatedAt)
		}
		return items[i].Name < items[j].Name
	})
	return items, nil
}

// Get returns one preview.
func (m *Manager) Get(ctx context.Context, name string) (Preview, error) {
	if !ValidName(name) {
		return Preview{}, ErrNotFound
	}
	return m.store.Get(ctx, name)
}

// Create validates req, works out the revision, image and URL, and stores a new manual preview.
func (m *Manager) Create(ctx context.Context, req CreateRequest) (Preview, error) {
	svc, ok := m.catalog.Get(req.Service)
	if !ok {
		return Preview{}, invalid(fmt.Sprintf("unknown service %q", req.Service))
	}
	if !svc.Previewable {
		return Preview{}, invalid(fmt.Sprintf("service %q has no image or chart, so it cannot get previews", svc.Name))
	}

	ttl := m.opt.DefaultTTL
	if req.TTLHours != 0 {
		ttl = time.Duration(req.TTLHours) * time.Hour
	}
	if ttl <= 0 || ttl > m.opt.MaxTTL {
		return Preview{}, invalid(fmt.Sprintf("time to live must be between 1 and %d hours", int(m.opt.MaxTTL/time.Hour)))
	}

	owner := strings.TrimSpace(req.Owner)
	if owner == "" {
		owner = "anonymous"
	}
	if !ownerRE.MatchString(owner) {
		return Preview{}, invalid("owner may use letters, digits, dots, dashes, underscores and @, up to 64 characters")
	}

	// The chart usually lives next to the code, so it follows the code's revision. A shared
	// chart from the platform's own repository follows that repository's revision instead.
	chartRepo, sharedChartRevision := svc.RepoURL, ""
	if svc.ChartRepoURL != "" {
		chartRepo, sharedChartRevision = svc.ChartRepoURL, svc.ChartRevision
		if m.opt.RevisionOverride != "" {
			sharedChartRevision = m.opt.RevisionOverride
		}
	}
	spec := Spec{
		Service:   svc.Name,
		Kind:      KindManual,
		RepoURL:   chartRepo,
		ChartPath: svc.ChartPath,
		Image:     svc.Image,
		Port:      svc.Port,
		Health:    svc.HealthPath,
		Owner:     owner,
	}
	var refSlug string
	switch req.Source {
	case "", "main":
		spec.Ref = "main"
		spec.Revision = svc.DefaultRevision
		if m.opt.RevisionOverride != "" {
			spec.Revision = m.opt.RevisionOverride
		}
		spec.ImageTag = "main"
		refSlug = "main"
	case "pr":
		if req.PR <= 0 {
			return Preview{}, invalid("pick a pull request number")
		}
		if m.prs == nil {
			return Preview{}, invalid("pull request previews from the portal need GitHub access, which is not configured")
		}
		pr, err := m.prs.Get(ctx, svc.RepoSlug, req.PR)
		if errors.Is(err, github.ErrNotFound) {
			return Preview{}, invalid(fmt.Sprintf("pull request #%d does not exist in %s", req.PR, svc.RepoSlug))
		}
		if err != nil {
			return Preview{}, fmt.Errorf("looking up pull request #%d: %w", req.PR, err)
		}
		if pr.State != "open" {
			return Preview{}, invalid(fmt.Sprintf("pull request #%d is %s, only open pull requests get previews", req.PR, pr.State))
		}
		if len(pr.HeadSHA) < 7 {
			return Preview{}, fmt.Errorf("pull request #%d has no head commit", req.PR)
		}
		spec.PR = pr.Number
		spec.Ref = fmt.Sprintf("pr-%d", pr.Number)
		spec.Revision = pr.HeadSHA
		// CI tags every image with sha-<first 7 characters of the commit>, an immutable tag.
		spec.ImageTag = "sha-" + pr.HeadSHA[:7]
		refSlug = fmt.Sprintf("pr%d", pr.Number)
	default:
		return Preview{}, invalid(`source must be "main" or "pr"`)
	}
	if sharedChartRevision != "" {
		spec.Revision = sharedChartRevision
	}

	existing, err := m.store.List(ctx)
	if err != nil {
		return Preview{}, err
	}
	manual := 0
	for _, p := range existing {
		if p.Kind == KindManual {
			manual++
		}
	}
	if manual >= m.opt.MaxPreviews {
		return Preview{}, ErrLimitReached
	}

	now := m.opt.Now().UTC().Truncate(time.Second)
	expires := now.Add(ttl)
	spec.CreatedAt = now
	spec.ExpiresAt = &expires

	// Names carry a random suffix, so two people can preview the same pull request.
	// On the rare clash, try a new suffix.
	for attempt := 0; attempt < 3; attempt++ {
		spec.Name = fmt.Sprintf("%s-%s-%s", svc.Name, refSlug, m.opt.Suffix())
		if !ValidName(spec.Name) {
			return Preview{}, invalid(fmt.Sprintf("preview name %q would be too long", spec.Name))
		}
		spec.Namespace = m.opt.NamespacePrefix + spec.Name
		spec.Host = spec.Name + "." + m.opt.BaseDomain
		spec.URL = m.url(spec.Host)
		p, err := m.store.Create(ctx, spec)
		if errors.Is(err, ErrAlreadyExists) {
			continue
		}
		return p, err
	}
	return Preview{}, ErrAlreadyExists
}

func (m *Manager) url(host string) string {
	u := m.opt.Scheme + "://" + host
	defaultPort := map[string]int{"http": 80, "https": 443}[m.opt.Scheme]
	if m.opt.PublicPort != 0 && m.opt.PublicPort != defaultPort {
		u += fmt.Sprintf(":%d", m.opt.PublicPort)
	}
	return u
}

// Extend adds hours to a manual preview's time to live, never past MaxTTL from now.
func (m *Manager) Extend(ctx context.Context, name string, hours int) (Preview, error) {
	if hours <= 0 || time.Duration(hours)*time.Hour > m.opt.MaxTTL {
		return Preview{}, invalid(fmt.Sprintf("extend by 1 to %d hours", int(m.opt.MaxTTL/time.Hour)))
	}
	p, err := m.Get(ctx, name)
	if err != nil {
		return Preview{}, err
	}
	if p.Kind != KindManual || p.ExpiresAt == nil {
		return Preview{}, ErrNotManual
	}
	now := m.opt.Now().UTC().Truncate(time.Second)
	base := *p.ExpiresAt
	if base.Before(now) {
		base = now
	}
	next := base.Add(time.Duration(hours) * time.Hour)
	if limit := now.Add(m.opt.MaxTTL); next.After(limit) {
		next = limit
	}
	return m.store.SetExpiry(ctx, name, next)
}

// Delete removes a manual preview. Pull request previews belong to Argo CD's generator.
func (m *Manager) Delete(ctx context.Context, name string) error {
	p, err := m.Get(ctx, name)
	if err != nil {
		return err
	}
	if p.Kind != KindManual {
		return ErrNotManual
	}
	return m.store.Delete(ctx, name)
}

// ReapExpired deletes every manual preview whose time to live has run out and returns their names.
// It keeps going past failures and reports them all at the end.
func (m *Manager) ReapExpired(ctx context.Context) ([]string, error) {
	items, err := m.store.List(ctx)
	if err != nil {
		return nil, err
	}
	now := m.opt.Now()
	var reaped []string
	var errs []error
	for _, p := range items {
		if p.Kind != KindManual || p.ExpiresAt == nil || p.ExpiresAt.After(now) {
			continue
		}
		if err := m.store.Delete(ctx, p.Name); err != nil && !errors.Is(err, ErrNotFound) {
			errs = append(errs, fmt.Errorf("deleting %s: %w", p.Name, err))
			continue
		}
		reaped = append(reaped, p.Name)
	}
	return reaped, errors.Join(errs...)
}

const suffixAlphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

func randomSuffix() string {
	b := make([]byte, 4)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(suffixAlphabet))))
		if err != nil {
			panic(err) // crypto/rand does not fail on supported platforms
		}
		b[i] = suffixAlphabet[n.Int64()]
	}
	return string(b)
}
