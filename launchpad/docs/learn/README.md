# Learn DevOps with Launchpad

Ten short guides, in the order you meet the tools when a change travels from your editor
to a running preview. Each one has the same parts: **what it is**, **why teams use it**,
**how Launchpad uses it** (with links to the real files), **try it** (commands to run on
your own cluster), and **check yourself** (questions interviewers ask).

Do them in order; each builds on the last. Run `make up` once before you start.

1. [Containers and Docker](01-containers.md): multi-stage builds, distroless, non-root
2. [Kubernetes](02-kubernetes.md): pods, deployments, services, namespaces, probes
3. [Helm](03-helm.md): charts, values, templates
4. [Gateway API and Envoy](04-gateway-api.md): how a URL reaches a pod
5. [GitOps with Argo CD](05-gitops-argocd.md): Applications, ApplicationSets, projects
6. [Terraform](06-terraform.md): infrastructure as code, providers, state
7. [CI/CD with GitHub Actions](07-cicd.md): pipelines, image tags, end-to-end tests
8. [Observability](08-observability.md): metrics, PromQL, dashboards, alerts, SLOs
9. [Security](09-security.md): supply chain and Kubernetes guard rails
10. [Platform engineering](10-platform-engineering.md): golden paths, catalogs, self-service

A good rhythm: read one guide, do its "try it" section, then explain it out loud as if
in an interview. If you can explain why, not just what, you have learned it.
