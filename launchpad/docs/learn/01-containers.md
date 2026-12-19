# 1. Containers and Docker

## What it is

A container image is a filesystem plus a start command, packaged so it runs the same on
your laptop, in CI and in the cluster. A container is a running copy of an image,
isolated with Linux namespaces and limited with cgroups. Docker builds and runs them.

## Why teams use it

"Works on my machine" disappears: the image is the unit you test, scan, sign and deploy.
Every later tool in this project (Kubernetes, Helm, Argo CD) moves images around.

## How Launchpad uses it

- [`apps/pyqvault/Dockerfile`](../../apps/pyqvault/Dockerfile) builds PYQ Vault in two
  **stages**: a Node stage runs the site's prerender script, then only the output is
  copied into an `nginx-unprivileged` image. Build tools never ship.
- [`Dockerfile`](../../Dockerfile) builds the portal in three stages: Node builds the
  React UI, Go compiles a static binary with the UI embedded, and the final image is
  **distroless** (no shell, no package manager), about 30 MB, running as uid 65532.
- [`apps/pyqvault/nginx.conf`](../../apps/pyqvault/nginx.conf) listens on 8080 (non-root
  users cannot bind ports under 1024) and exposes `/healthz` for probes.
- `.dockerignore` files keep `.git`, `node_modules` and secrets out of the build context.

## Try it

```bash
cd launchpad
make images
docker images | grep yashasvirasmit          # compare the sizes
docker run --rm -p 8081:8080 --read-only --tmpfs /tmp ghcr.io/yashasvirasmit/pyqvault:main
# open http://localhost:8081, then Ctrl+C
docker run --rm --entrypoint sh ghcr.io/yashasvirasmit/launchpad:main   # fails: there is no shell. Why is that good?
docker history ghcr.io/yashasvirasmit/pyqvault:main                     # one line per layer
```

Change one line in `styles.css` and rebuild: notice which steps say `CACHED`. Layer
order matters: copy what changes least first.

## Check yourself

- Image vs container? Layer caching, and why `COPY package.json` comes before `COPY . .`?
- Why multi-stage builds? Why distroless? What do you lose (debugging) and how do you
  debug anyway (`kubectl debug` with an ephemeral container)?
- Why run as non-root, and why with a read-only root filesystem?
- `CMD` vs `ENTRYPOINT`? What does `HEALTHCHECK` do, and why does Kubernetes ignore it?
