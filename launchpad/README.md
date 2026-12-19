# Launchpad

**A self-service internal developer platform.** A developer opens the portal, picks a
service, and gets a live preview environment of any branch or pull request on Kubernetes
in about a minute, with its own URL, guard rails, metrics and an expiry time. Nobody
writes YAML or asks an ops team.

The first service on the platform is **PYQ Vault**, the previous-year question paper site
in this repository (live at [bupyqs.vercel.app](https://bupyqs.vercel.app)). Launchpad
packages it as a hardened container and previews every change to it before it ships.

![The Launchpad portal: four previews, one failing because CI has not pushed its image yet](docs/images/portal.png)

```
 Developer ──► Launchpad portal ──► Argo CD Application ──► Helm chart from Git
                (React + Go)          (GitOps)                   │
                                                                 ▼
 Browser  ◄── Envoy Gateway ◄── HTTPRoute ◄── preview-pyqvault-main-x7k2 namespace
              (Gateway API)                    Deployment, Service, NetworkPolicy,
                                               ResourceQuota, ServiceMonitor
                       Prometheus ──► Grafana dashboard and alerts
```

## Why this project

Platform engineering is how most companies now run DevOps: a small team builds paved
roads (an "internal developer platform") so product teams ship safely without learning
every tool. Launchpad is a small, complete, working version of that idea, built with the
tools those teams use today:

| Area | Tool | Where |
|------|------|-------|
| Containers | Docker multi-stage builds, distroless, non-root | [`Dockerfile`](Dockerfile), [`apps/pyqvault`](apps/pyqvault) |
| Orchestration | Kubernetes 1.37 on kind | [`deploy/kind-config.yaml`](deploy/kind-config.yaml) |
| Infrastructure as code | Terraform (kind, Helm and Kubernetes providers) | [`terraform/`](terraform) |
| Packaging | Helm 4 charts | [`charts/`](charts) |
| GitOps | Argo CD 3.6: Applications, ApplicationSet pull request generator, AppProject | [`charts/launchpad/templates/argocd.yaml`](charts/launchpad/templates/argocd.yaml) |
| Traffic | Gateway API with Envoy Gateway (ingress-nginx was retired in March 2026) | [`gateway.yaml`](charts/launchpad/templates/gateway.yaml), [`httproute.yaml`](charts/preview-app/templates/httproute.yaml) |
| Observability | Prometheus, Grafana, Alertmanager (kube-prometheus-stack), custom metrics, SLO alerts with unit tests | [`monitoring.yaml`](charts/launchpad/templates/monitoring.yaml), [`tests/alerts`](tests/alerts) |
| CI/CD | GitHub Actions: tests, image builds, kind end-to-end test | [`.github/workflows`](../.github/workflows) |
| Supply chain security | Trivy (images and config), CodeQL, SBOM, provenance, cosign keyless signing, actions pinned by SHA, Dependabot | same |
| Kubernetes security | Pod Security Admission `restricted`, NetworkPolicy, ResourceQuota, LimitRange, least-privilege RBAC | [`guardrails.yaml`](charts/preview-app/templates/guardrails.yaml), [`rbac.yaml`](charts/launchpad/templates/rbac.yaml) |
| Platform API | Go 1.27, client-go, Prometheus client | [`api/`](api) |
| Portal UI | React 19, TypeScript, Vite | [`web/`](web) |
| Service catalog | Backstage `catalog-info.yaml` format | [`charts/launchpad/catalog`](charts/launchpad/catalog) |

## What it does

- **Previews on demand.** Pick a service and `main` or an open pull request; Launchpad
  creates an Argo CD Application. Argo CD renders the service's Helm chart from Git and
  deploys it into its own namespace. The URL is `http://<preview>.localtest.me`.
- **Previews for pull requests, automatically.** Add the `preview` label to a pull request
  and an Argo CD ApplicationSet deploys it, keeps it on the PR's latest commit, and deletes
  it when the PR closes.
- **Expiry.** Manual previews live 4 hours by default (extendable up to 72). A janitor
  CronJob deletes expired ones, so forgotten environments do not eat the cluster.
- **Guard rails.** Every preview runs non-root with a read-only filesystem, inside a
  ResourceQuota, behind a default-deny NetworkPolicy, under Pod Security `restricted`.
  The Argo CD project only allows this repository and `preview-*` namespaces, and the
  portal's own ServiceAccount can only touch Argo CD Applications.
- **Golden paths.** "New service" generates a ready-to-push repository (Go API or static
  site) with a Dockerfile, CI that builds the image tags previews expect, and a catalog
  entry.
- **Observability.** The portal exports request, latency and preview metrics; a Grafana
  dashboard and six alerts (portal down, cannot read previews, error rate, slow API,
  degraded preview, janitor behind) come with it. The alert rules have unit tests.

## Run it on your laptop

Everything runs locally on Docker; no cloud account or credit card. You need about 8 GB
of free memory (16 GB total is fine). On Windows, follow
[docs/setup-windows.md](docs/setup-windows.md) first; it installs WSL2, Docker Desktop
and the tools below.

Tools: Docker, `kind`, `kubectl`, `helm`, `terraform`, `make`, Go 1.27 and Node 24 (the
last two only for `make dev` and tests).

```bash
git clone https://github.com/YashasviRasmit/bupyqs.git
cd bupyqs/launchpad
make up        # builds the images, then Terraform creates the cluster and installs everything (8-12 min first time)
make smoke     # creates a preview through the API and fetches it through the gateway
```

Then open:

| URL | What |
|-----|------|
| http://launchpad.localtest.me | The portal |
| http://argocd.localtest.me | Argo CD (user `admin`, password from `make argocd-password`) |
| http://grafana.localtest.me | Grafana (user `admin`, password `launchpad`), dashboard "Launchpad" |
| http://prometheus.localtest.me | Prometheus |

`*.localtest.me` is a public DNS name that always points to `127.0.0.1`, so no hosts-file
edits are needed. If port 80 is taken, set `http_port = 8080` in
`terraform/terraform.tfvars` and add `:8080` to the URLs.

Other commands (`make help` lists them all):

```bash
make dev       # portal only, in demo mode with sample data: http://localhost:8080 (no cluster)
make test      # Go and web tests, chart validation, alert rule tests
make reload    # rebuild images and restart the portal after a code change
make down      # delete the cluster
```

## How a preview works

1. You click **Create preview** (or label a pull request `preview`).
2. The Go API resolves the commit (via the GitHub API for pull requests), picks the image
   tag CI built for it (`sha-<commit>` or `main`) and creates an Argo CD `Application`
   with labels and annotations that describe the preview. That is its only write: the
   Application is the record. There is no database.
3. Argo CD renders [`charts/preview-app`](charts/preview-app) from Git with those values
   and applies it to a new `preview-<name>` namespace.
4. The chart's `HTTPRoute` attaches to the shared Envoy `Gateway`, which starts routing
   `<name>.localtest.me` to the preview.
5. The portal reads Argo CD's health and sync status back from the Application and shows
   it, with the time left on the expiry bar.
6. On delete or expiry, the Application is deleted; its finalizer makes Argo CD delete
   everything it deployed, namespace included.

Design decisions and their trade-offs are in [docs/design.md](docs/design.md).

## Learn it

[docs/learn](docs/learn/README.md) walks through every tool in the order you meet it,
with what it is, why the industry uses it, how Launchpad uses it (with file links) and
hands-on exercises on your cluster. [docs/interview.md](docs/interview.md) has the
questions interviewers ask about projects like this, and how to answer them from this
code. [docs/roadmap.md](docs/roadmap.md) is what to build next.

## Repository layout

```
launchpad/
  api/            Go API: catalog, previews, GitHub, Argo CD store, scaffolder, HTTP + metrics
  web/            React portal
  charts/
    launchpad/    the platform: portal, janitor, RBAC, gateway, Argo CD project and ApplicationSet, monitoring
    preview-app/  the chart every preview is deployed from
  apps/pyqvault/  container image for PYQ Vault (nginx, non-root)
  terraform/      kind cluster + Envoy Gateway + Argo CD + kube-prometheus-stack + Launchpad
  deploy/         kind config for running without Terraform
  scripts/        chart, alert and site-data checks, smoke test
  tests/alerts/   promtool unit tests for the alert rules
  docs/           design, learning guides, interview prep, roadmap
```

The PYQ Vault site itself (the repository root) is unchanged and still deploys to Vercel;
`.vercelignore` keeps `launchpad/` and `.github/` out of that deployment.
