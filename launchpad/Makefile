# Launchpad: everyday commands. Run them from the launchpad/ folder (WSL2 on Windows).
# `make help` lists them.

SHELL := /bin/bash
.DEFAULT_GOAL := help

REPO_ROOT   := $(abspath ..)
TAG         ?= main
LAUNCHPAD   := ghcr.io/yashasvirasmit/launchpad:$(TAG)
PYQVAULT    := ghcr.io/yashasvirasmit/pyqvault:main
CLUSTER     ?= launchpad
BRANCH      ?= $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null)

.PHONY: help
help: ## List the commands
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[1m%-14s\033[0m %s\n", $$1, $$2}'

## ---- Develop ----

.PHONY: dev
dev: ## Run the portal in demo mode (no cluster needed) at http://localhost:8080
	cd web && npm ci && npm run build
	find api/internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
	cp -r web/dist/. api/internal/webui/dist/
	cd api && LAUNCHPAD_MODE=demo go run ./cmd/launchpad serve

.PHONY: dev-ui
dev-ui: ## Run the UI with hot reload at http://localhost:5173 (run `make dev` in another terminal)
	cd web && npm run dev

## ---- Test ----

.PHONY: test
test: test-api test-web test-charts test-alerts ## Run every check that CI runs (except e2e)

.PHONY: test-api
test-api: ## Go vet and unit tests with the race detector
	cd api && go vet ./... && go test -race ./...

.PHONY: test-web
test-web: ## TypeScript check, unit tests and a production build of the UI
	cd web && npm ci && npm run typecheck && npm test && npm run build

.PHONY: test-charts
test-charts: ## Lint both Helm charts and validate the rendered YAML with kubeconform
	scripts/check-charts.sh

.PHONY: test-alerts
test-alerts: ## Check the Prometheus alert rules and run their unit tests with promtool
	scripts/check-alerts.sh

.PHONY: check-site
check-site: ## Check PYQ Vault's data: every paper exists and is a real PDF
	node scripts/check-site-data.mjs

## ---- Build ----

.PHONY: images
images: ## Build the Launchpad and PYQ Vault images
	docker build -t $(LAUNCHPAD) --build-arg VERSION=$$(git rev-parse --short HEAD) .
	docker build -t $(PYQVAULT) --build-arg GIT_SHA=$$(git rev-parse HEAD) -f apps/pyqvault/Dockerfile $(REPO_ROOT)

## ---- Run the platform ----

.PHONY: up
up: images ## Create the kind cluster and install everything with Terraform
	cd terraform && terraform init -upgrade && terraform apply -auto-approve -var git_revision=$(BRANCH)
	@echo
	@echo "Portal:   http://launchpad.localtest.me"
	@echo "Argo CD:  http://argocd.localtest.me   (user admin, password: make argocd-password)"
	@echo "Grafana:  http://grafana.localtest.me  (user admin, password launchpad)"

.PHONY: reload
reload: images ## Rebuild the images, load them into kind and restart the portal
	kind load docker-image $(LAUNCHPAD) $(PYQVAULT) --name $(CLUSTER)
	kubectl -n launchpad rollout restart deployment/launchpad
	kubectl -n launchpad rollout status deployment/launchpad

.PHONY: smoke
smoke: ## Create a preview through the portal API and wait until it serves traffic
	scripts/smoke-test.sh

.PHONY: argocd-password
argocd-password: ## Print the Argo CD admin password
	@kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d; echo

.PHONY: down
down: ## Delete the cluster and everything in it
	cd terraform && terraform destroy -auto-approve || kind delete cluster --name $(CLUSTER)
