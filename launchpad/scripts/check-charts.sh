#!/usr/bin/env bash
# Lint both Helm charts, render them with realistic values and validate every
# resource against the Kubernetes and CRD schemas with kubeconform.
set -euo pipefail
cd "$(dirname "$0")/.."

KUBE_VERSION="${KUBE_VERSION:-1.37.0}"
CRD_SCHEMAS='https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

echo "== helm lint"
helm lint charts/launchpad
helm lint charts/preview-app --set host=lint.localtest.me

echo "== render"
# --api-versions makes the chart render its ServiceMonitor, as in a cluster with Prometheus.
helm template launchpad charts/launchpad --namespace launchpad \
  --api-versions monitoring.coreos.com/v1 >"$out/launchpad.yaml"
helm template pyqvault charts/preview-app --namespace preview-pyqvault-main-ab12 \
  --api-versions monitoring.coreos.com/v1 \
  --set host=pyqvault-main-ab12.localtest.me \
  --set image.repository=ghcr.io/yashasvirasmit/pyqvault --set image.tag=main \
  --set preview.name=pyqvault-main-ab12 --set preview.kind=manual --set preview.ref=main \
  --set namespace.create=true >"$out/preview-app.yaml"

echo "== kubeconform (Kubernetes $KUBE_VERSION)"
kubeconform -strict -summary -kubernetes-version "$KUBE_VERSION" \
  -schema-location default -schema-location "$CRD_SCHEMAS" \
  "$out/launchpad.yaml" "$out/preview-app.yaml"
