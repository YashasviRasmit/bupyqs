# 7. CI/CD with GitHub Actions

## What it is

Continuous integration runs checks on every change; continuous delivery produces a
deployable artifact (here, an image) for every change. GitHub Actions runs workflows
defined in YAML on GitHub's machines.

## Why teams use it

Bugs are caught minutes after they are written, and every commit has a tested, scanned
image ready to deploy.

## How Launchpad uses it

Four workflows in [`.github/workflows`](../../../.github/workflows):

| Workflow | Does |
|----------|------|
| `launchpad-ci.yml` | Parallel jobs: Go vet and race tests, UI typecheck/tests/build, Helm lint and kubeconform, promtool alert tests, Terraform fmt/validate, Trivy config scan, PYQ Vault data check |
| `launchpad-images.yml` | Builds both images, scans with Trivy, pushes to GHCR with tags `sha-<commit>`, `pr-<n>`, `main`, adds SBOM and provenance, signs `main` images with cosign |
| `launchpad-e2e.yml` | Creates the whole platform with Terraform on kind inside the runner, runs the smoke test, checks tools and Prometheus; uploads diagnostics on failure |
| `codeql.yml` | Static analysis of the Go and TypeScript code |

Details worth noticing:

- **Tags tie previews to commits.** A PR preview asks for `sha-<head commit>`;
  `DOCKER_METADATA_PR_HEAD_SHA` makes CI tag the PR's own commit, not GitHub's
  temporary merge commit.
- **Least privilege.** Workflows default to `contents: read`; only the image job gets
  `packages: write`, `id-token: write` and `security-events: write`.
- **Pinned actions.** Every `uses:` is pinned to a commit SHA with the version in a
  comment; Dependabot updates them.
- `concurrency` cancels outdated runs when you push again.

## Try it

- Open a pull request that changes `styles.css`. Watch the checks, then add the `preview`
  label and open the preview from the portal.
- Break a test on purpose (`api/internal/catalog/catalog_test.go`), push, read the failure.
- Run the same checks locally: `make test`.

## Check yourself

- CI vs continuous delivery vs continuous deployment?
- Why tag images by commit SHA rather than `latest`?
- How do you keep CI fast (caching, parallel jobs, path filters)?
- What would a production deploy step look like here (update the image tag in Git and let
  Argo CD sync)?
