# syntax=docker/dockerfile:1
# PYQ Vault, the question-paper website, packaged as a container.
# Build from the repository root:
#   docker build -f container/Dockerfile -t pyqvault:dev .
# CI builds it for every commit (.github/workflows/image.yml); Launchpad
# (github.com/YashasviRasmit/launchpad) runs these images as preview environments.

# Stage 1: run the same prerender step Vercel runs, so every page exists as real HTML.
FROM node:26-alpine AS build
WORKDIR /site
COPY index.html app.js data.js seo.js styles.css robots.txt google372232ae41b7924b.html ./
COPY icons ./icons
COPY vendor ./vendor
COPY go ./go
COPY tools ./tools
RUN node tools/prerender.mjs
# Build info served at /version.json, so you can see which commit a preview runs.
ARG GIT_SHA=dev
RUN printf '{"service":"pyqvault","commit":"%s"}\n' "$GIT_SHA" > version.json
# The papers are big and need no processing, so they skip the build stage.

# Stage 2: serve the static files with an unprivileged nginx (runs as user 101, port 8080).
FROM nginxinc/nginx-unprivileged:1.31-alpine
LABEL org.opencontainers.image.title="pyqvault" \
      org.opencontainers.image.description="Bennett University previous-year question papers" \
      org.opencontainers.image.source="https://github.com/YashasviRasmit/bupyqs"
# Base images lag behind Alpine's security fixes; pull them in at build time.
USER root
RUN apk upgrade --no-cache
COPY container/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /site /usr/share/nginx/html
COPY papers /usr/share/nginx/html/papers
# The base image already runs as nginx (uid 101); saying it here makes it explicit and scannable.
USER 101
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
