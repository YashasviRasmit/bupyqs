# 3. Helm

## What it is

Helm packages Kubernetes YAML as a **chart**: templates plus a `values.yaml` of settings.
Install the same chart with different values to get different releases.

## Why teams use it

Most third-party software ships as Helm charts (Argo CD, Prometheus and Envoy Gateway all
do here), and teams template their own apps so every service gets the same best practices.

## How Launchpad uses it

- [`charts/preview-app`](../../charts/preview-app) is the one chart every preview uses.
  The portal fills in values per preview: image tag, hostname, port, health path. It
  fails on purpose if no `host` is given (`required` in
  [`deployment.yaml`](../../charts/preview-app/templates/deployment.yaml)).
- [`charts/launchpad`](../../charts/launchpad) installs the platform itself. It reads the
  service catalog files into a ConfigMap with `.Files.Glob`, and only renders the
  ServiceMonitor when the cluster has the Prometheus CRDs
  (`.Capabilities.APIVersions.Has`).
- `_helpers.tpl` holds shared labels so every object is labelled the same way.

## Try it

```bash
cd launchpad
helm template demo charts/preview-app --set host=demo.localtest.me | less
helm template demo charts/preview-app                       # see the required-value error
helm template demo charts/preview-app --set host=x.localtest.me --set replicas=3 | grep replicas
helm list -A                                                 # what Terraform installed
helm get values -n argocd argocd                             # values used for Argo CD
make test-charts                                             # lint + schema validation
```

## Check yourself

- What problem does Helm solve that plain YAML does not? What does Kustomize do differently?
- What is a release? What do `helm upgrade --install` and `helm rollback` do?
- Why validate rendered output with kubeconform instead of trusting `helm lint`?
- Where do secrets belong, if not in `values.yaml`?
