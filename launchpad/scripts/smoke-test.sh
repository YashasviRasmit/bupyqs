#!/usr/bin/env bash
# End-to-end smoke test: ask the portal for a preview of PYQ Vault's main branch,
# wait for Argo CD to deploy it, then fetch the site through Envoy Gateway.
#
#   PORTAL       portal address        (default http://launchpad.localtest.me)
#   TIMEOUT      seconds to wait        (default 420)
#   SKIP_TRAFFIC=1  only check the API (for demo mode, where previews are not real)
set -euo pipefail

PORTAL="${PORTAL:-http://launchpad.localtest.me}"
TIMEOUT="${TIMEOUT:-420}"
json() { python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
step() { printf '\n== %s\n' "$*"; }

step "portal is up"
curl -fsS --retry 30 --retry-delay 5 --retry-all-errors "$PORTAL/readyz"
echo

step "create a preview of pyqvault (main)"
created="$(curl -fsS -X POST "$PORTAL/api/v1/previews" \
  -H 'Content-Type: application/json' \
  -d '{"service":"pyqvault","source":"main","ttlHours":1,"owner":"smoke-test"}')"
name="$(json 'd["name"]' <<<"$created")"
url="$(json 'd["url"]' <<<"$created")"
echo "preview $name at $url"
cleanup() { curl -fsS -X DELETE "$PORTAL/api/v1/previews/$name" >/dev/null && echo "deleted $name"; }
trap cleanup EXIT

step "wait until Argo CD reports it Healthy"
deadline=$((SECONDS + TIMEOUT))
health=""
until [[ "$health" == "Healthy" ]]; do
  if ((SECONDS > deadline)); then
    echo "timed out; last status:"
    curl -fsS "$PORTAL/api/v1/previews/$name"
    echo
    exit 1
  fi
  sleep 5
  health="$(curl -fsS "$PORTAL/api/v1/previews/$name" | json 'd["health"]')"
  echo "$(date +%T) $health"
done

if [[ "${SKIP_TRAFFIC:-0}" == "1" ]]; then
  echo "SKIP_TRAFFIC=1: not fetching the site"
  exit 0
fi

step "fetch the preview through the gateway"
page="$(curl -fsS --retry 12 --retry-delay 5 --retry-all-errors "$url/")"
grep -q "PYQ" <<<"$page" || { echo "home page does not mention PYQ"; exit 1; }
curl -fsS "$url/healthz" && echo
curl -fsS "$url/version.json" && echo
code="$(curl -s -o /dev/null -w '%{http_code}' "$url/papers/3-1.pdf")"
[[ "$code" == "200" ]] || { echo "paper download returned $code"; exit 1; }
echo "paper download OK"

step "smoke test passed"
