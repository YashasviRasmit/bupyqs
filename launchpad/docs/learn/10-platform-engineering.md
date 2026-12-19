# 10. Platform engineering

## What it is

Platform engineering is building an internal product, the **internal developer platform**,
that lets product teams ship on their own along a paved road ("golden path"), while the
platform team bakes in security, reliability and cost controls. Backstage (from Spotify)
is the best-known portal; Launchpad is a small one built from scratch.

## Why teams use it

DevOps asked every developer to learn every tool. That does not scale. A platform gives
self-service with guard rails: developers move fast, and the defaults are safe.

## How Launchpad applies it

| Idea | In Launchpad |
|------|--------------|
| Self-service | Previews from a form, no tickets, no YAML |
| Golden paths | "New service" generates a repository with Dockerfile, CI, catalog entry ([`internal/scaffold`](../../api/internal/scaffold)) |
| Service catalog | Backstage-format `catalog-info.yaml` files ([`catalog/`](../../charts/launchpad/catalog)) |
| Guard rails by default | Every preview gets quotas, policies and Pod Security without asking |
| Cost control | Expiry, a cap on manual previews, the janitor |
| Platform as a product | A UI designed for its users, docs, metrics on its own use |

## Try it

1. In the portal, open **New service**, generate a Go service, unzip it and run
   `go test ./...` inside. Read its `catalog-info.yaml` and CI workflow.
2. Add a second service to the catalog: copy
   [`pyqvault.yaml`](../../charts/launchpad/catalog/pyqvault.yaml), change the name and
   image, then `helm upgrade launchpad charts/launchpad -n launchpad --reuse-values`.
   The catalog's checksum changes, the portal restarts, and the service shows up.

## Check yourself

- DevOps vs SRE vs platform engineering?
- What makes a golden path good (optional, opinionated, maintained)?
- How would you measure whether the platform helps (DORA metrics: deployment frequency,
  lead time, change failure rate, time to restore)?
- Build vs buy: when would you adopt Backstage instead?
