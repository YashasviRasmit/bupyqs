package preview

import (
	"context"
	"sync"
	"time"
)

// MemStore keeps previews in memory. Demo mode uses it so the portal runs without a cluster,
// and tests use it to check the Manager's rules. A new preview reports Progressing for
// RolloutTime, then Healthy, the way a real deployment would.
type MemStore struct {
	RolloutTime time.Duration
	Now         func() time.Time

	mu    sync.Mutex
	items map[string]Preview
}

// NewMemStore returns an empty store.
func NewMemStore() *MemStore {
	return &MemStore{items: map[string]Preview{}}
}

func (s *MemStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// withHealth fills in Health and Sync from the preview's age.
func (s *MemStore) withHealth(p Preview) Preview {
	if p.Health != "" && p.Health != HealthProgressing {
		return p // seeded previews keep whatever health they were given
	}
	if s.now().Sub(p.CreatedAt) < s.RolloutTime {
		p.Health, p.Sync = HealthProgressing, "Synced"
	} else {
		p.Health, p.Sync = HealthHealthy, "Synced"
	}
	return p
}

// Put adds or replaces a preview as is. Demo mode seeds the store with it.
func (s *MemStore) Put(p Preview) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[p.Name] = p
}

// List returns all previews in no particular order.
func (s *MemStore) List(_ context.Context) ([]Preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Preview, 0, len(s.items))
	for _, p := range s.items {
		out = append(out, s.withHealth(p))
	}
	return out, nil
}

// Get returns one preview.
func (s *MemStore) Get(_ context.Context, name string) (Preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[name]
	if !ok {
		return Preview{}, ErrNotFound
	}
	return s.withHealth(p), nil
}

// Create stores a new preview built from spec.
func (s *MemStore) Create(_ context.Context, spec Spec) (Preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[spec.Name]; ok {
		return Preview{}, ErrAlreadyExists
	}
	p := Preview{
		Name: spec.Name, Service: spec.Service, Kind: spec.Kind, Ref: spec.Ref, PR: spec.PR,
		Revision: spec.Revision, ImageTag: spec.ImageTag, Owner: spec.Owner,
		Namespace: spec.Namespace, URL: spec.URL, CreatedAt: spec.CreatedAt,
		ExpiresAt: spec.ExpiresAt, Health: HealthProgressing, Sync: "OutOfSync",
	}
	s.items[p.Name] = p
	return s.withHealth(p), nil
}

// SetExpiry changes when a preview expires.
func (s *MemStore) SetExpiry(_ context.Context, name string, at time.Time) (Preview, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[name]
	if !ok {
		return Preview{}, ErrNotFound
	}
	p.ExpiresAt = &at
	s.items[name] = p
	return s.withHealth(p), nil
}

// Delete removes a preview.
func (s *MemStore) Delete(_ context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[name]; !ok {
		return ErrNotFound
	}
	delete(s.items, name)
	return nil
}
