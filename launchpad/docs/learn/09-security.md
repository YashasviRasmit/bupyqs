# 9. Security (DevSecOps)

## What it is

Security built into every step instead of checked at the end: what goes into images,
who can do what in the cluster, and what a compromised container could reach.

## How Launchpad uses it

**Supply chain** (from source to running image):

| Control | Where |
|---------|-------|
| Actions pinned by commit SHA (tags can be moved by an attacker, as happened to trivy-action in March 2026) | all workflows |
| Least-privilege `permissions:` per job | all workflows |
| Trivy image scan; fixable criticals fail the build; results in GitHub code scanning | `launchpad-images.yml` |
| Trivy config scan of Dockerfiles, charts and Terraform | `launchpad-ci.yml`, [`trivy.yaml`](../../trivy.yaml) |
| CodeQL static analysis | `codeql.yml` |
| SBOM and SLSA provenance attached to images | `launchpad-images.yml` |
| cosign keyless signing (identity from GitHub OIDC, no keys to leak) | `launchpad-images.yml` |
| Dependabot for actions, Go, npm, Docker and Terraform | [`.github/dependabot.yml`](../../../.github/dependabot.yml) |

**Cluster** (what a preview can do):

| Control | Where |
|---------|-------|
| Pod Security Admission `restricted` | namespace labels |
| Non-root, read-only filesystem, no capabilities, seccomp | [`deployment.yaml`](../../charts/preview-app/templates/deployment.yaml) |
| NetworkPolicy: only the gateway and Prometheus may connect | [`guardrails.yaml`](../../charts/preview-app/templates/guardrails.yaml) |
| ResourceQuota and LimitRange | same |
| Argo CD project limits repositories, namespaces and kinds | [`argocd.yaml`](../../charts/launchpad/templates/argocd.yaml) |
| Portal ServiceAccount can only manage Applications in `argocd` | [`rbac.yaml`](../../charts/launchpad/templates/rbac.yaml) |

**Application**: JSON-only API (blocks cross-site form posts), body size limits, strict
input validation, Content-Security-Policy and other security headers, errors that never
leak internals.

## Try it

```bash
# RBAC: ask Kubernetes what the portal may do
kubectl auth can-i create applications.argoproj.io -n argocd --as system:serviceaccount:launchpad:launchpad
kubectl auth can-i create deployments -n default --as system:serviceaccount:launchpad:launchpad
# Pod Security: this is rejected in a preview namespace
kubectl -n preview-<name> run root-test --image=busybox --restart=Never -- id
# Verify a signed image from main
cosign verify ghcr.io/yashasvirasmit/launchpad:main \
  --certificate-identity-regexp 'https://github.com/YashasviRasmit/bupyqs/.*' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
trivy image ghcr.io/yashasvirasmit/pyqvault:main
```

## Check yourself

- What is the software supply chain, and what do SBOMs, provenance and signatures each prove?
- RBAC: Role vs ClusterRole; why a Role here?
- Why are NetworkPolicies default-allow until you add one?
- How would you enforce "only signed images run" (Kyverno or a policy controller)?
