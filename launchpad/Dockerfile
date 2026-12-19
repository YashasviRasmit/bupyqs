# Launchpad portal image: React UI + Go API in one small, non-root binary.
# Build from the launchpad/ folder:  docker build -t ghcr.io/yashasvirasmit/launchpad:dev .

# 1. Build the web UI.
FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# 2. Build the API with the UI embedded.
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
COPY --from=web /web/dist/ ./internal/webui/dist/
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/launchpad ./cmd/launchpad

# 3. Run on distroless: no shell, no package manager, uid 65532.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=api /out/launchpad /launchpad
COPY charts/launchpad/catalog/ /etc/launchpad/catalog/
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/launchpad"]
CMD ["serve"]
