// Package argocd stores previews as Argo CD Applications.
//
// This is the GitOps part of Launchpad: the portal never creates Deployments itself. It writes
// an Application that says "deploy this Helm chart, from this git revision, into this
// namespace", and Argo CD does the deploying, keeps it in sync, and reports health back.
// Deleting the Application makes Argo CD delete everything it created.
package argocd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"

	"github.com/YashasviRasmit/bupyqs/launchpad/api/internal/preview"
)

// ApplicationGVR identifies Argo CD Applications in the Kubernetes API.
var ApplicationGVR = schema.GroupVersionResource{Group: "argoproj.io", Version: "v1alpha1", Resource: "applications"}

// Labels and annotations Launchpad puts on Applications. The ApplicationSet for pull request
// previews sets the same ones, so the portal can show both kinds.
const (
	LabelPreview          = "launchpad.dev/preview" // "true" on every preview; nothing else is ever touched
	LabelService          = "launchpad.dev/service"
	LabelKind             = "launchpad.dev/kind"
	AnnotationOwner       = "launchpad.dev/owner"
	AnnotationRef         = "launchpad.dev/ref"
	AnnotationPR          = "launchpad.dev/pr"
	AnnotationImageTag    = "launchpad.dev/image-tag"
	AnnotationURL         = "launchpad.dev/url"
	AnnotationCreatedAt   = "launchpad.dev/created-at"
	AnnotationExpiresAt   = "launchpad.dev/expires-at"
	resourcesFinalizer    = "resources-finalizer.argocd.argoproj.io"
	defaultDestinationURL = "https://kubernetes.default.svc"
)

// Config says where Applications live and which gateway previews attach to.
type Config struct {
	Namespace        string // namespace Argo CD watches for Applications, usually "argocd"
	Project          string // Argo CD project that limits what previews may deploy, usually "previews"
	GatewayName      string // Gateway API Gateway the preview's HTTPRoute attaches to
	GatewayNamespace string
}

// Store implements preview.Store on top of the Kubernetes API.
type Store struct {
	client dynamic.Interface
	cfg    Config
}

// NewStore returns a Store. Empty config fields get Launchpad's defaults.
func NewStore(client dynamic.Interface, cfg Config) *Store {
	if cfg.Namespace == "" {
		cfg.Namespace = "argocd"
	}
	if cfg.Project == "" {
		cfg.Project = "previews"
	}
	if cfg.GatewayName == "" {
		cfg.GatewayName = "launchpad"
	}
	if cfg.GatewayNamespace == "" {
		cfg.GatewayNamespace = "launchpad"
	}
	return &Store{client: client, cfg: cfg}
}

func (s *Store) apps() dynamic.ResourceInterface {
	return s.client.Resource(ApplicationGVR).Namespace(s.cfg.Namespace)
}

// List returns every Application labelled as a preview.
func (s *Store) List(ctx context.Context) ([]preview.Preview, error) {
	list, err := s.apps().List(ctx, metav1.ListOptions{LabelSelector: LabelPreview + "=true"})
	if err != nil {
		return nil, fmt.Errorf("listing Argo CD applications: %w", err)
	}
	out := make([]preview.Preview, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, toPreview(&list.Items[i]))
	}
	return out, nil
}

// Get returns one preview. Applications without the preview label count as missing, so the
// portal can never touch the platform's own Applications.
func (s *Store) Get(ctx context.Context, name string) (preview.Preview, error) {
	u, err := s.get(ctx, name)
	if err != nil {
		return preview.Preview{}, err
	}
	return toPreview(u), nil
}

func (s *Store) get(ctx context.Context, name string) (*unstructured.Unstructured, error) {
	u, err := s.apps().Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, preview.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting Argo CD application %s: %w", name, err)
	}
	if u.GetLabels()[LabelPreview] != "true" {
		return nil, preview.ErrNotFound
	}
	return u, nil
}

// Create writes a new Application for spec.
func (s *Store) Create(ctx context.Context, spec preview.Spec) (preview.Preview, error) {
	u := s.Application(spec)
	created, err := s.apps().Create(ctx, u, metav1.CreateOptions{})
	if apierrors.IsAlreadyExists(err) {
		return preview.Preview{}, preview.ErrAlreadyExists
	}
	if err != nil {
		return preview.Preview{}, fmt.Errorf("creating Argo CD application: %w", err)
	}
	return toPreview(created), nil
}

// SetExpiry moves a preview's expiry time.
func (s *Store) SetExpiry(ctx context.Context, name string, at time.Time) (preview.Preview, error) {
	if _, err := s.get(ctx, name); err != nil {
		return preview.Preview{}, err
	}
	patch := fmt.Sprintf(`{"metadata":{"annotations":{%q:%q}}}`, AnnotationExpiresAt, at.UTC().Format(time.RFC3339))
	u, err := s.apps().Patch(ctx, name, types.MergePatchType, []byte(patch), metav1.PatchOptions{})
	if apierrors.IsNotFound(err) {
		return preview.Preview{}, preview.ErrNotFound
	}
	if err != nil {
		return preview.Preview{}, fmt.Errorf("updating Argo CD application %s: %w", name, err)
	}
	return toPreview(u), nil
}

// Delete removes the Application. Its finalizer makes Argo CD delete the preview's resources,
// namespace included, before the Application goes away.
func (s *Store) Delete(ctx context.Context, name string) error {
	if _, err := s.get(ctx, name); err != nil {
		return err
	}
	err := s.apps().Delete(ctx, name, metav1.DeleteOptions{})
	if apierrors.IsNotFound(err) {
		return preview.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("deleting Argo CD application %s: %w", name, err)
	}
	return nil
}

// Application builds the Argo CD Application for spec. It is exported so tests and tools can
// print exactly what Launchpad sends to the cluster.
func (s *Store) Application(spec preview.Spec) *unstructured.Unstructured {
	annotations := map[string]interface{}{
		AnnotationOwner:     spec.Owner,
		AnnotationRef:       spec.Ref,
		AnnotationImageTag:  spec.ImageTag,
		AnnotationURL:       spec.URL,
		AnnotationCreatedAt: spec.CreatedAt.UTC().Format(time.RFC3339),
	}
	if spec.PR > 0 {
		annotations[AnnotationPR] = strconv.Itoa(spec.PR)
	}
	if spec.ExpiresAt != nil {
		annotations[AnnotationExpiresAt] = spec.ExpiresAt.UTC().Format(time.RFC3339)
	}
	return &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Application",
		"metadata": map[string]interface{}{
			"name":      spec.Name,
			"namespace": s.cfg.Namespace,
			"labels": map[string]interface{}{
				"app.kubernetes.io/managed-by": "launchpad",
				LabelPreview:                   "true",
				LabelService:                   spec.Service,
				LabelKind:                      string(spec.Kind),
			},
			"annotations": annotations,
			"finalizers":  []interface{}{resourcesFinalizer},
		},
		"spec": map[string]interface{}{
			"project": s.cfg.Project,
			"source": map[string]interface{}{
				"repoURL":        spec.RepoURL,
				"path":           spec.ChartPath,
				"targetRevision": spec.Revision,
				"helm": map[string]interface{}{
					"releaseName": spec.Service,
					"valuesObject": map[string]interface{}{
						"image": map[string]interface{}{
							"repository": spec.Image,
							"tag":        spec.ImageTag,
						},
						"port":       int64(spec.Port),
						"healthPath": spec.Health,
						"host":       spec.Host,
						"gateway": map[string]interface{}{
							"name":      s.cfg.GatewayName,
							"namespace": s.cfg.GatewayNamespace,
						},
						"preview": map[string]interface{}{
							"name":  spec.Name,
							"kind":  string(spec.Kind),
							"ref":   spec.Ref,
							"owner": spec.Owner,
						},
					},
				},
			},
			"destination": map[string]interface{}{
				"server":    defaultDestinationURL,
				"namespace": spec.Namespace,
			},
			"syncPolicy": map[string]interface{}{
				"automated": map[string]interface{}{"prune": true, "selfHeal": true},
				"retry": map[string]interface{}{
					"limit":   int64(5),
					"backoff": map[string]interface{}{"duration": "10s", "factor": int64(2), "maxDuration": "3m"},
				},
			},
		},
	}}
}

// toPreview reads a Preview back from an Application, whoever created it.
func toPreview(u *unstructured.Unstructured) preview.Preview {
	labels := u.GetLabels()
	ann := u.GetAnnotations()
	p := preview.Preview{
		Name:     u.GetName(),
		Service:  labels[LabelService],
		Kind:     preview.Kind(labels[LabelKind]),
		Ref:      ann[AnnotationRef],
		ImageTag: ann[AnnotationImageTag],
		Owner:    ann[AnnotationOwner],
		URL:      ann[AnnotationURL],
		Health:   preview.HealthUnknown,
		Sync:     "Unknown",
	}
	if p.Kind == "" {
		p.Kind = preview.KindManual
	}
	if n, err := strconv.Atoi(ann[AnnotationPR]); err == nil {
		p.PR = n
	}
	p.CreatedAt = u.GetCreationTimestamp().UTC()
	if t, err := time.Parse(time.RFC3339, ann[AnnotationCreatedAt]); err == nil {
		p.CreatedAt = t
	}
	if t, err := time.Parse(time.RFC3339, ann[AnnotationExpiresAt]); err == nil {
		p.ExpiresAt = &t
	}
	p.Namespace, _, _ = unstructured.NestedString(u.Object, "spec", "destination", "namespace")
	p.Revision, _, _ = unstructured.NestedString(u.Object, "spec", "source", "targetRevision")
	if h, ok, _ := unstructured.NestedString(u.Object, "status", "health", "status"); ok && h != "" {
		p.Health = h
	}
	if sy, ok, _ := unstructured.NestedString(u.Object, "status", "sync", "status"); ok && sy != "" {
		p.Sync = sy
	}
	p.Message = statusMessage(u)
	if u.GetDeletionTimestamp() != nil {
		p.Health = "Deleting"
	}
	return p
}

// statusMessage picks the most useful explanation Argo CD gives for a problem.
func statusMessage(u *unstructured.Unstructured) string {
	if phase, _, _ := unstructured.NestedString(u.Object, "status", "operationState", "phase"); phase == "Failed" || phase == "Error" {
		if msg, _, _ := unstructured.NestedString(u.Object, "status", "operationState", "message"); msg != "" {
			return msg
		}
	}
	conditions, _, _ := unstructured.NestedSlice(u.Object, "status", "conditions")
	for _, c := range conditions {
		if m, ok := c.(map[string]interface{}); ok {
			if msg, ok := m["message"].(string); ok && msg != "" {
				return msg
			}
		}
	}
	msg, _, _ := unstructured.NestedString(u.Object, "status", "health", "message")
	return msg
}
