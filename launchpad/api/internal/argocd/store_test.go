package argocd

import (
	"context"
	"errors"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
)

func newFakeStore(objects ...runtime.Object) (*Store, *dynamicfake.FakeDynamicClient) {
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{ApplicationGVR: "ApplicationList"}, objects...)
	return NewStore(client, Config{}), client
}

func testSpec() preview.Spec {
	created := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	expires := created.Add(4 * time.Hour)
	return preview.Spec{
		Name: "pyqvault-pr12-ab12", Service: "pyqvault", Kind: preview.KindManual, Ref: "pr-12", PR: 12,
		RepoURL: "https://github.com/YashasviRasmit/bupyqs.git", ChartPath: "launchpad/charts/preview-app",
		Revision: "abcdef1234567890", Image: "ghcr.io/yashasvirasmit/pyqvault", ImageTag: "sha-abcdef1",
		Port: 8080, Health: "/healthz", Host: "pyqvault-pr12-ab12.localtest.me",
		URL: "http://pyqvault-pr12-ab12.localtest.me", Namespace: "preview-pyqvault-pr12-ab12",
		Owner: "yashu", CreatedAt: created, ExpiresAt: &expires,
	}
}

func TestApplicationShape(t *testing.T) {
	s, _ := newFakeStore()
	u := s.Application(testSpec())

	str := func(path ...string) string {
		v, _, err := unstructured.NestedString(u.Object, path...)
		if err != nil {
			t.Fatalf("%v: %v", path, err)
		}
		return v
	}
	checks := map[string][2]string{
		"namespace":   {str("metadata", "namespace"), "argocd"},
		"project":     {str("spec", "project"), "previews"},
		"revision":    {str("spec", "source", "targetRevision"), "abcdef1234567890"},
		"path":        {str("spec", "source", "path"), "launchpad/charts/preview-app"},
		"destination": {str("spec", "destination", "namespace"), "preview-pyqvault-pr12-ab12"},
		"image tag":   {str("spec", "source", "helm", "valuesObject", "image", "tag"), "sha-abcdef1"},
		"host":        {str("spec", "source", "helm", "valuesObject", "host"), "pyqvault-pr12-ab12.localtest.me"},
		"gateway":     {str("spec", "source", "helm", "valuesObject", "gateway", "name"), "launchpad"},
		"release":     {str("spec", "source", "helm", "releaseName"), "pyqvault"},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
	if u.GetLabels()[LabelPreview] != "true" || u.GetLabels()[LabelKind] != "manual" {
		t.Errorf("labels = %v", u.GetLabels())
	}
	if f := u.GetFinalizers(); len(f) != 1 || f[0] != "resources-finalizer.argocd.argoproj.io" {
		t.Errorf("finalizers = %v; without it Argo CD would leave the preview running after delete", f)
	}
	if prune, _, _ := unstructured.NestedBool(u.Object, "spec", "syncPolicy", "automated", "prune"); !prune {
		t.Error("automated sync with prune must be on")
	}
	// The object must survive a deep copy, which the Kubernetes client does on every call.
	_ = u.DeepCopy()
}

func TestCreateGetListRoundTrip(t *testing.T) {
	s, _ := newFakeStore()
	ctx := context.Background()
	spec := testSpec()
	if _, err := s.Create(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, spec); !errors.Is(err, preview.ErrAlreadyExists) {
		t.Errorf("duplicate create: %v", err)
	}
	p, err := s.Get(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	if p.Service != "pyqvault" || p.PR != 12 || p.Ref != "pr-12" || p.Owner != "yashu" || p.URL != spec.URL ||
		p.Namespace != spec.Namespace || p.Revision != spec.Revision || p.ImageTag != "sha-abcdef1" {
		t.Errorf("round trip lost data: %+v", p)
	}
	if !p.CreatedAt.Equal(spec.CreatedAt) || p.ExpiresAt == nil || !p.ExpiresAt.Equal(*spec.ExpiresAt) {
		t.Errorf("times = %v %v", p.CreatedAt, p.ExpiresAt)
	}
	if p.Health != preview.HealthUnknown {
		t.Errorf("no status yet means Unknown health, got %q", p.Health)
	}
	list, err := s.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("List = %v, %v", list, err)
	}
}

func TestPlatformApplicationsAreInvisible(t *testing.T) {
	platformApp := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
		"metadata": map[string]interface{}{"name": "launchpad", "namespace": "argocd"},
	}}
	s, _ := newFakeStore(platformApp)
	ctx := context.Background()
	if list, _ := s.List(ctx); len(list) != 0 {
		t.Errorf("List shows a non-preview application: %v", list)
	}
	if _, err := s.Get(ctx, "launchpad"); !errors.Is(err, preview.ErrNotFound) {
		t.Errorf("Get: %v", err)
	}
	if err := s.Delete(ctx, "launchpad"); !errors.Is(err, preview.ErrNotFound) {
		t.Errorf("Delete must refuse a non-preview application: %v", err)
	}
	if _, err := s.SetExpiry(ctx, "launchpad", time.Now()); !errors.Is(err, preview.ErrNotFound) {
		t.Errorf("SetExpiry: %v", err)
	}
}

func TestSetExpiryAndDelete(t *testing.T) {
	s, client := newFakeStore()
	ctx := context.Background()
	spec := testSpec()
	if _, err := s.Create(ctx, spec); err != nil {
		t.Fatal(err)
	}
	later := spec.ExpiresAt.Add(2 * time.Hour)
	p, err := s.SetExpiry(ctx, spec.Name, later)
	if err != nil || p.ExpiresAt == nil || !p.ExpiresAt.Equal(later) {
		t.Fatalf("SetExpiry = %v, %v", p.ExpiresAt, err)
	}
	if err := s.Delete(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Resource(ApplicationGVR).Namespace("argocd").Get(ctx, spec.Name, metav1.GetOptions{}); err == nil {
		t.Error("application still exists after Delete")
	}
	if err := s.Delete(ctx, spec.Name); !errors.Is(err, preview.ErrNotFound) {
		t.Errorf("second Delete: %v", err)
	}
}

func TestStatusFromArgoCD(t *testing.T) {
	s, _ := newFakeStore()
	u := s.Application(testSpec())
	u.Object["status"] = map[string]interface{}{
		"health": map[string]interface{}{"status": "Degraded", "message": "Back-off pulling image"},
		"sync":   map[string]interface{}{"status": "Synced"},
	}
	p := toPreview(u)
	if p.Health != "Degraded" || p.Sync != "Synced" || p.Message != "Back-off pulling image" {
		t.Errorf("status = %s %s %q", p.Health, p.Sync, p.Message)
	}
	u.Object["status"].(map[string]interface{})["operationState"] = map[string]interface{}{
		"phase": "Failed", "message": "one or more objects failed to apply",
	}
	if p := toPreview(u); p.Message != "one or more objects failed to apply" {
		t.Errorf("a failed sync explains more than health, got %q", p.Message)
	}
}

func TestApplicationSetPreviewIsReadAsPR(t *testing.T) {
	// What the ApplicationSet template in the platform chart produces.
	u := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1", "kind": "Application",
		"metadata": map[string]interface{}{
			"name": "pyqvault-pr-7", "namespace": "argocd",
			"labels": map[string]interface{}{LabelPreview: "true", LabelService: "pyqvault", LabelKind: "pr"},
			"annotations": map[string]interface{}{
				AnnotationPR: "7", AnnotationRef: "pr-7", AnnotationOwner: "octocat",
				AnnotationURL: "http://pyqvault-pr-7.localtest.me", AnnotationImageTag: "sha-1234567",
			},
		},
		"spec": map[string]interface{}{"destination": map[string]interface{}{"namespace": "preview-pyqvault-pr-7"}},
	}}
	s, _ := newFakeStore(u)
	p, err := s.Get(context.Background(), "pyqvault-pr-7")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != preview.KindPR || p.PR != 7 || p.ExpiresAt != nil || p.Owner != "octocat" {
		t.Errorf("PR preview read wrong: %+v", p)
	}
}
