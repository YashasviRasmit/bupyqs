# Next steps

In rough order: each one is a skill DevOps interviews ask about, and each builds on what
is already here.

## Do these first (one evening each)

1. **Make the images public.** GitHub creates new GHCR packages as private. After the
   images workflow runs on `main` once, open your GitHub profile > Packages > `pyqvault`
   and `launchpad` > Package settings > Change visibility > Public. Then the cluster can
   pull PR images without credentials.
2. **Run it and break it.** Work through [learn/](learn/README.md) on your own laptop.
   Every "try it" section ends with something you will be asked about.
3. **Record a 3-minute demo** following the script in [interview.md](interview.md) and
   link it from the README. Recruiters watch videos; they rarely clone repositories.

## Next features (a weekend each)

| Feature | Tools you learn |
|---------|-----------------|
| HTTPS on previews | cert-manager, a local CA, Gateway HTTPS listeners |
| Sign-in to the portal with GitHub | oauth2-proxy, OIDC |
| Logs next to metrics | Loki and Grafana Alloy, LogQL |
| Traces through the portal | OpenTelemetry SDK for Go, Tempo |
| Only signed images may run | Kyverno `verifyImages` policy with the cosign identity |
| Canary releases for the portal | Argo Rollouts with Prometheus analysis |
| Secrets from a vault | External Secrets Operator |
| Comment the preview URL on the pull request | Argo CD Notifications or a GitHub App |

## The big step: a real cloud

Move the same platform to AWS with Terraform: VPC and EKS modules, remote state in S3
with locking, IAM roles for service accounts, AWS Load Balancer Controller behind the
Gateway, and real DNS with ExternalDNS. Use the AWS free tier and budget alerts, and
`terraform destroy` after every session: EKS costs about $0.10 an hour for the control
plane alone.

## Certifications that match this project

- **KCNA** (Kubernetes and Cloud Native Associate): good first certificate.
- **CKA** (Certified Kubernetes Administrator): the one DevOps job posts ask for most.
- **Terraform Associate**: short, and Launchpad covers most of it.
