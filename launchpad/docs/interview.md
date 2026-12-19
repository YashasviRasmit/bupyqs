# Talking about Launchpad in interviews

## The 30-second pitch

"I built Launchpad, a small internal developer platform. A developer picks a service and a
branch or pull request in a web portal, and gets a live preview environment on Kubernetes
in about a minute, with its own URL, resource limits, network policies, metrics and an
expiry time. Under the hood the portal, written in Go and React, creates Argo CD
Applications, so deployment is GitOps; traffic goes through Envoy Gateway with the
Gateway API; Terraform builds the whole platform on kind; and GitHub Actions tests,
scans, signs and end-to-end tests everything. The first app on it is a question-paper
site I run for my university, which has real users."

## Resume bullets (pick three or four)

- Built a self-service preview-environment platform (Go, React, Kubernetes) that deploys
  any branch or pull request in about a minute through Argo CD GitOps, with per-preview
  namespaces, quotas, NetworkPolicies and automatic expiry.
- Provisioned the full platform (kind, Envoy Gateway, Argo CD, Prometheus/Grafana) with
  Terraform and Helm; one command brings it up on a laptop.
- Designed a CI/CD pipeline in GitHub Actions with race-tested Go, UI tests, Helm schema
  validation, promtool-tested alert rules, and an end-to-end test that builds the
  platform on kind and verifies a preview through the gateway.
- Secured the supply chain with Trivy image and config scanning, CodeQL, SBOM and SLSA
  provenance, cosign keyless signing and SHA-pinned actions; enforced Pod Security
  `restricted` and least-privilege RBAC in the cluster.
- Instrumented the platform with Prometheus metrics, recording rules, SLO-style alerts
  and a Grafana dashboard.

## Questions you will get, and answers from this code

**Walk me through what happens when someone clicks "Create preview".**
Portal validates the request, resolves the commit (GitHub API for PRs), picks the image
tag `sha-<commit>`, and creates an Argo CD Application with labels and annotations as
the record. Argo CD renders `charts/preview-app` at that commit, creates the namespace and
objects, the HTTPRoute attaches to the Gateway, and the portal reads health back from the
Application. (See [design.md](design.md), "How a preview works" in the README.)

**Why Argo CD instead of having the portal call `kubectl apply`?**
One deployment engine, drift correction, visible history, and the portal only needs
permission on Applications in one namespace. If the portal is compromised, the blast
radius is "create previews inside the AppProject's rules", not "anything in the cluster".

**Where is the database?**
There is none: Applications are the source of truth. Trade-off: no history after
deletion and label-only queries; fine at this scale; I would add an event log beyond it.

**How do you stop previews eating the cluster?**
ResourceQuota and LimitRange per namespace, a cap of ten manual previews, a default
four-hour expiry with a 72-hour cap, a janitor CronJob, and an alert if expired previews
pile up.

**How do you know the alerts work?**
promtool unit tests in CI, for example the janitor alert must stay silent at 15 minutes
and fire at 25.

**Why Gateway API and not Ingress?**
Ingress was too limited and ingress-nginx was retired in March 2026. Gateway API separates
platform-owned Gateways from app-owned routes, and `allowedRoutes` stops other namespaces
from claiming hostnames.

**What would you change for production?**
EKS with Terraform modules and remote state, HTTPS with cert-manager, SSO in front of
the portal, External Secrets, signed-image enforcement with Kyverno, Loki for logs, and
Argo Rollouts for canaries. See [roadmap.md](roadmap.md).

**What was hard?**
Pick a real one you hit while running it. Examples from building it: making PR image tags
match the PR's head commit rather than GitHub's merge commit; Helm templates inside an
ApplicationSet template both using `{{ }}`; making everything pass Pod Security
`restricted` (read-only filesystem needs an emptyDir for nginx's `/tmp`).

## Demo script (5 minutes)

1. Portal: the previews board, create a preview of `main`, watch it go Healthy, open it.
2. Argo CD: the same preview as an Application; show the resource tree.
3. Drift: scale it to zero with kubectl; Argo CD heals it.
4. Grafana: the Launchpad dashboard with the requests you just made.
5. GitHub: a pull request with the green checks, the e2e job, and the Trivy results.
