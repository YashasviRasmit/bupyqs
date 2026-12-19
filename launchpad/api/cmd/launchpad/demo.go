package main

import (
	"context"
	"time"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/catalog"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/config"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/github"
	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
)

// Demo mode shows the portal with realistic sample data and no cluster, which is handy for
// working on the UI and for showing the project in an interview without starting everything.

type demoPullRequests struct{ prs []github.PullRequest }

func newDemoPullRequests() *demoPullRequests {
	now := time.Now().UTC()
	return &demoPullRequests{prs: []github.PullRequest{
		{Number: 15, Title: "Add DBMS end semester paper 2025", State: "open", Author: "yashu", Branch: "dbms-2025",
			HeadSHA: "9f3c2a1b7d4e5f60718293a4b5c6d7e8f9a0b1c2", URL: "https://github.com/YashasviRasmit/bupyqs/pull/15",
			Labels: []string{"preview", "papers"}, UpdatedAt: now.Add(-25 * time.Minute)},
		{Number: 14, Title: "Search: match subject codes without the dash", State: "open", Author: "classmate", Branch: "search-codes",
			HeadSHA: "4b1d6e2f8a9c0b3d5e7f1a2b4c6d8e0f1a3b5c7d", URL: "https://github.com/YashasviRasmit/bupyqs/pull/14",
			Labels: []string{"preview"}, UpdatedAt: now.Add(-3 * time.Hour)},
		{Number: 13, Title: "Dark mode contrast fixes", State: "open", Author: "yashu", Branch: "contrast",
			HeadSHA: "c0ffee1234567890abcdef1234567890abcdef12", URL: "https://github.com/YashasviRasmit/bupyqs/pull/13",
			Labels: []string{}, UpdatedAt: now.Add(-26 * time.Hour)},
	}}
}

func (d *demoPullRequests) ListOpen(_ context.Context, _ string) ([]github.PullRequest, error) {
	return d.prs, nil
}

func (d *demoPullRequests) Get(_ context.Context, _ string, n int) (github.PullRequest, error) {
	for _, pr := range d.prs {
		if pr.Number == n {
			return pr, nil
		}
	}
	return github.PullRequest{}, github.ErrNotFound
}

func seedDemo(store *preview.MemStore, cat *catalog.Catalog, cfg config.Config) {
	svc, ok := cat.Get("pyqvault")
	if !ok {
		return
	}
	now := time.Now().UTC().Truncate(time.Second)
	url := func(name string) string { return cfg.Scheme + "://" + name + "." + cfg.BaseDomain }
	in := func(d time.Duration) *time.Time { t := now.Add(d); return &t }
	store.Put(preview.Preview{
		Name: "pyqvault-pr-15", Service: svc.Name, Kind: preview.KindPR, Ref: "pr-15", PR: 15,
		Revision: "9f3c2a1b7d4e5f60718293a4b5c6d7e8f9a0b1c2", ImageTag: "sha-9f3c2a1", Owner: "yashu",
		Namespace: "preview-pyqvault-pr-15", URL: url("pyqvault-pr-15"), CreatedAt: now.Add(-24 * time.Minute),
		Health: preview.HealthHealthy, Sync: "Synced",
	})
	store.Put(preview.Preview{
		Name: "pyqvault-pr-14", Service: svc.Name, Kind: preview.KindPR, Ref: "pr-14", PR: 14,
		Revision: "4b1d6e2f8a9c0b3d5e7f1a2b4c6d8e0f1a3b5c7d", ImageTag: "sha-4b1d6e2", Owner: "classmate",
		Namespace: "preview-pyqvault-pr-14", URL: url("pyqvault-pr-14"), CreatedAt: now.Add(-3 * time.Hour),
		Health: preview.HealthDegraded, Sync: "Synced",
		Message: `Back-off pulling image "ghcr.io/yashasvirasmit/pyqvault:sha-4b1d6e2": CI has not pushed it yet`,
	})
	store.Put(preview.Preview{
		Name: "pyqvault-main-k3f9", Service: svc.Name, Kind: preview.KindManual, Ref: "main",
		Revision: "main", ImageTag: "main", Owner: "yashu",
		Namespace: "preview-pyqvault-main-k3f9", URL: url("pyqvault-main-k3f9"), CreatedAt: now.Add(-3*time.Hour - 20*time.Minute),
		ExpiresAt: in(40 * time.Minute), Health: preview.HealthHealthy, Sync: "Synced",
	})
	store.Put(preview.Preview{
		Name: "pyqvault-pr13-x7q2", Service: svc.Name, Kind: preview.KindManual, Ref: "pr-13", PR: 13,
		Revision: "c0ffee1234567890abcdef1234567890abcdef12", ImageTag: "sha-c0ffee1", Owner: "mentor",
		Namespace: "preview-pyqvault-pr13-x7q2", URL: url("pyqvault-pr13-x7q2"), CreatedAt: now.Add(-50 * time.Minute),
		ExpiresAt: in(7*time.Hour + 10*time.Minute), Health: preview.HealthHealthy, Sync: "Synced",
	})
}
