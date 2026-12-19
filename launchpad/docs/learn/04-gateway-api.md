# 4. Gateway API and Envoy Gateway

## What it is

Gateway API is the Kubernetes standard for getting outside traffic to services. It
splits the job by role: the platform team owns the `GatewayClass` and `Gateway` (the
load balancer and its listeners); app teams own `HTTPRoute`s (which hostname or path goes
to which Service). Envoy Gateway implements it with the Envoy proxy.

## Why teams use it

The older Ingress API was too limited and every controller extended it differently.
ingress-nginx, the most common controller, was retired in March 2026, so new platforms
use Gateway API.

## How Launchpad uses it

- [`gateway.yaml`](../../charts/launchpad/templates/gateway.yaml) creates the
  `GatewayClass`, an `EnvoyProxy` that exposes Envoy on NodePort 30080 (kind maps it to
  port 80 on your laptop), and one `Gateway` with an HTTP listener. `allowedRoutes`
  only accepts routes from namespaces labelled `launchpad.dev/gateway-access=true`.
- Each preview's [`httproute.yaml`](../../charts/preview-app/templates/httproute.yaml)
  attaches to that Gateway for its own hostname.
- [`tool-routes.yaml`](../../charts/launchpad/templates/tool-routes.yaml) publishes
  Argo CD, Grafana and Prometheus the same way.

The path of one request: browser → `127.0.0.1:80` → kind node port 30080 → Envoy pod →
matching HTTPRoute → Service → preview pod.

## Try it

```bash
kubectl get gatewayclass,gateway -A
kubectl get httproute -A
kubectl describe gateway -n launchpad launchpad        # listeners and attached routes
curl -sI http://launchpad.localtest.me/healthz
curl -sI -H 'Host: nothing.localtest.me' http://127.0.0.1/   # 404 from Envoy: no route
```

Try to hijack a hostname: create a namespace *without* the label, add an HTTPRoute for
`launchpad.localtest.me` in it, and check its status (`kubectl describe httproute`). The
Gateway refuses it.

## Check yourself

- Ingress vs Gateway API? Why the role split?
- North-south vs east-west traffic? Where would a service mesh fit?
- How would you add HTTPS (cert-manager and a Gateway HTTPS listener)?
