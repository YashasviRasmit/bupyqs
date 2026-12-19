#!/usr/bin/env bash
# Pull the PrometheusRule out of the rendered chart and test it with promtool:
# syntax check first, then the unit tests in tests/alerts.
set -euo pipefail
cd "$(dirname "$0")/.."

helm template launchpad charts/launchpad --namespace launchpad --api-versions monitoring.coreos.com/v1 \
  --show-only templates/monitoring.yaml |
  python3 -c '
import sys, yaml
for doc in yaml.safe_load_all(sys.stdin):
    if doc and doc.get("kind") == "PrometheusRule":
        yaml.safe_dump({"groups": doc["spec"]["groups"]}, sys.stdout, sort_keys=False)
' >tests/alerts/rules.yaml

promtool check rules tests/alerts/rules.yaml
promtool test rules tests/alerts/alerts_test.yaml
