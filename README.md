# PYQ Vault

Previous-year question papers for Bennett University B.Tech CSE, sorted by year, semester
and subject. Live at [bupyqs.vercel.app](https://bupyqs.vercel.app).

Plain HTML, CSS and JavaScript with no dependencies: papers are in [`papers/`](papers),
the index is [`data.js`](data.js), and [`tools/prerender.mjs`](tools/prerender.mjs)
writes a real HTML page for every year and semester at build time.

## Add a paper

Drop the PDF in `papers/`, list it in `data.js`, and open a pull request. CI
([`checks.yml`](.github/workflows/checks.yml)) checks that every listed paper exists, is
a real PDF and is not a copy of another paper, then runs the same build as Vercel and fails
on any broken link. To run the checks yourself:

```sh
node tools/check-data.mjs
node tools/prerender.mjs && node tools/check-links.mjs
```

## Container and preview environments

The site also ships as a hardened container image ([`container/`](container)): nginx as a
non-root user, read-only filesystem, security headers and a `/healthz` endpoint. CI
([`image.yml`](.github/workflows/image.yml)) builds it for every commit, scans it with
Trivy, and pushes it to `ghcr.io/yashasvirasmit/pyqvault` with SBOM and provenance;
images from `main` are signed with cosign.

Those images power preview environments in
[Launchpad](https://github.com/YashasviRasmit/launchpad), a self-service internal developer
platform on Kubernetes: add the `preview` label to a pull request here and Launchpad
deploys it at its own URL. [`catalog-info.yaml`](catalog-info.yaml) describes this service
to Launchpad's catalog.

Run the container locally:

```bash
docker build -f container/Dockerfile -t pyqvault:dev .
docker run --rm -p 8080:8080 --read-only --tmpfs /tmp pyqvault:dev
```
