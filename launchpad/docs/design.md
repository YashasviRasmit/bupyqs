# Launchpad design

## Goal

Give a developer a running copy of any branch or pull request of a service, on real
Kubernetes, without writing YAML or waiting for anyone, while keeping the cluster safe
and tidy. Show, in one small codebase, how a platform team builds a paved road: GitOps,
guard rails, observability and a supply chain you can trust.

Non-goals: production hosting of PYQ Vault (Vercel does that well and costs nothing),
multi-cluster, user accounts.

## Architecture

```
            ┌──────────────── kind cluster (one Docker container) ────────────────┐
 browser ──►│ Envoy Gateway (NodePort 30080 ◄── host port 80)                      │
            │   ├─ launchpad.localtest.me ──► Launchpad portal (Go + React)        │
            │   ├─ argocd / grafana / prometheus.localtest.me ──► tools            │
            │   └─ <preview>.localtest.me ──► preview-<name> namespace             │
            │                                                                      │
            │ Launchpad ── creates/deletes ──► Argo CD Applications (argocd ns)    │
            │ Argo CD ── renders charts/preview-app from GitHub ──► preview-* ns   │
            │ ApplicationSet ── polls GitHub for PRs labelled "preview"            │
            │ Prometheus ◄── scrapes portal + every preview's nginx exporter       │
            └──────────────────────────────────────────────────────────────────────┘
 GitHub Actions ── builds, scans, signs images ──► ghcr.io ──► pulled by previews
```

## Decisions

### 1. Argo CD Applications are the database

The portal stores nothing itself. A preview *is* an Argo CD `Application` with
`launchpad.dev/*` labels and annotations (service, kind, ref, owner, expiry). Listing
previews is a label query; health comes from Argo CD's status.

- Why: no database to run, back up or keep in sync; what the portal shows is exactly what
  is deployed; `kubectl get applications -l launchpad.dev/preview=true` works as a
  fallback UI; deleting the Application cleans up everything through its finalizer.
- Trade-off: queries are limited to what labels can express, and history is lost when a
  preview is deleted. At a few hundred previews this is fine; past that, add an event log.

### 2. GitOps for previews, not `kubectl apply` from the portal

The portal writes an Application; Argo CD does the deploying.

- Why: one deployment engine for everything, drift correction (`selfHeal`), retries,
  visible diffs and history in the Argo CD UI. The portal needs permission only for
  Applications in one namespace, not for Deployments everywhere.
- Trade-off: one extra hop (up to the reconciliation interval, set to 60 s locally).

### 3. Two ways in: portal and pull request label

Manual previews come from the portal (any branch, with expiry). Pull request previews
come from an ApplicationSet with the pull request generator, which also removes them when
the PR closes. The portal shows both, and refuses to delete PR previews itself (409),
because the ApplicationSet would recreate them.

### 4. One shared chart, values per preview

Every preview uses `charts/preview-app`, read from the same commit as the preview, so a
pull request that changes the chart previews the chart change too. Services describe
themselves with Backstage-format catalog annotations (image, port, health path, chart).

### 5. Gateway API with Envoy Gateway

ingress-nginx was retired in March 2026, and Gateway API is the Kubernetes standard for
traffic. One shared `Gateway` is owned by the platform; each preview brings its own
`HTTPRoute`. The Gateway only accepts routes from namespaces labelled
`launchpad.dev/gateway-access=true`, so a random namespace cannot hijack a hostname.

### 6. Guard rails in layers

| Layer | Control |
|-------|---------|
| Argo CD AppProject `previews` | Only this repository; only `preview-*` namespaces; only an allow-list of resource kinds; no cluster resources except the namespace. |
| Namespace | Pod Security Admission `restricted` (enforced). |
| ResourceQuota, LimitRange | A preview cannot starve the cluster. |
| NetworkPolicy | Default deny in; only the gateway and Prometheus may connect. |
| Pod | Non-root, read-only root filesystem, no privilege escalation, all capabilities dropped, seccomp `RuntimeDefault`. |
| Portal RBAC | A Role on `applications` in `argocd` only. Verified: it cannot create Deployments or Applications in other namespaces. |
| API | JSON-only bodies (blocks cross-site form posts), size limits, unknown fields rejected, strict name validation, CSP and security headers. |
| Expiry | Max 10 manual previews, 4 h default, 72 h cap, janitor every 5 minutes. |

### 7. Terraform for the cluster and the platform, Helm for the apps

Terraform creates the kind cluster and installs the three platform charts (Envoy
Gateway, Argo CD, kube-prometheus-stack) and Launchpad with pinned versions, so
`make up` gives everyone the same platform. Inside the platform, Argo CD and Helm own
application deployment. This mirrors how teams split "infrastructure" from "workloads".

An AWS (EKS) version was considered and left out: it costs money every hour, and a
portfolio project should be runnable by any reviewer for free. The roadmap describes the
EKS step.

### 8. Supply chain

Images are built in CI only, tagged by commit (`sha-<7>`) so a preview always runs the
exact code it claims to. Each image is scanned with Trivy (results in GitHub code
scanning; fixable criticals fail the build), gets an SBOM and SLSA provenance
attestation, and images from `main` are signed with cosign keyless signing. Every
GitHub Action is pinned to a commit SHA, because tags can be moved (the trivy-action tag
compromise in March 2026 is the textbook example). Dependabot proposes updates weekly.

## What is tested, and how

| Check | Where |
|-------|-------|
| Go unit tests with the race detector, including generated golden-path code compiling and passing its own tests | `make test-api`, CI |
| UI typecheck, unit tests, production build | `make test-web`, CI |
| Helm lint, and every rendered resource validated against Kubernetes 1.37 and CRD schemas | `make test-charts`, CI |
| Alert rules: syntax and unit tests with promtool | `make test-alerts`, CI |
| Dockerfile, chart and Terraform misconfiguration scan | Trivy config, CI |
| Image vulnerabilities | Trivy image, CI |
| Whole platform on a real cluster: Terraform apply, preview created through the API, site fetched through the gateway, tools reachable, Prometheus scraping | `launchpad-e2e` workflow |

## Known limits

- No login: anyone who can reach the portal can create previews. Fine on a laptop; the
  roadmap adds oauth2-proxy with GitHub sign-in.
- Previews of commits whose image CI has not finished show `Progressing` until the image
  exists.
- GHCR packages start private; make them public once (see roadmap) or add a pull secret.
