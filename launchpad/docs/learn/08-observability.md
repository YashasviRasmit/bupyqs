# 8. Observability

## What it is

Observability is being able to answer "what is happening and why" from the outside.
**Metrics** (numbers over time) live in Prometheus; **dashboards** in Grafana;
**alerts** fire from Prometheus rules through Alertmanager. Logs and traces are the other
two pillars (see the roadmap).

## Why teams use it

You cannot run what you cannot see. On-call engineers need alerts that mean real user
pain, not noise.

## How Launchpad uses it

- The portal exports metrics at `/metrics`
  ([`internal/httpapi`](../../api/internal/httpapi)): request count and latency by route,
  previews by service, kind and health, expired previews, store reachability, janitor
  deletions.
- Every preview runs an nginx exporter sidecar, so Prometheus scrapes its traffic too.
- `ServiceMonitor` objects tell the Prometheus Operator what to scrape.
- [`monitoring.yaml`](../../charts/launchpad/templates/monitoring.yaml) has **recording
  rules** (precomputed error ratio and latency) and six **alerts**, each with a summary
  and a next step. The Grafana dashboard ships as a ConfigMap that Grafana's sidecar
  loads automatically.
- The alerts have **unit tests** ([`tests/alerts`](../../tests/alerts)) run by `promtool`
  in CI: for example, the janitor alert must not fire at 15 minutes but must at 25.

## Try it

Open http://prometheus.localtest.me and run:

```promql
up{namespace="launchpad"}
sum by (route) (rate(launchpad_http_requests_total[5m]))
histogram_quantile(0.95, sum by (le) (rate(launchpad_http_request_duration_seconds_bucket[5m])))
launchpad_previews
```

Open Grafana, dashboard "Launchpad". Create and delete previews and watch the panels.
Then make an alert fire: `kubectl -n launchpad scale deploy/launchpad --replicas=0`,
wait 5 minutes, and look at http://prometheus.localtest.me/alerts. Scale back to 1.

## Check yourself

- Counter vs gauge vs histogram? Why `rate()` on counters?
- What are SLIs, SLOs and error budgets? Which SLI does `LaunchpadHighErrorRate` use?
- Why alert on symptoms (errors, latency) rather than causes (CPU)?
- What is label cardinality and why is a per-user label dangerous?
