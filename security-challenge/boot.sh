#!/usr/bin/env bash
# Single documented entry point. Boots the whole stack on a clean machine.
set -euo pipefail
cd "$(dirname "$0")"

CLUSTER=ledger
NAMESPACE=ledger

if ! command -v kind >/dev/null || ! command -v docker >/dev/null; then
  echo "need kind and docker on PATH" >&2
  exit 1
fi

if ! docker info >/dev/null 2>&1; then
  echo "docker is not running" >&2
  exit 1
fi

mem=$(docker info --format '{{.MemTotal}}' 2>/dev/null || echo 0)
if [ "$mem" -lt 6000000000 ]; then
  echo "warning: docker has $((mem/1024/1024/1024)) GiB; this stack wants at least 6" >&2
  echo "         pods may stay Pending. Raise the limit in Docker Desktop settings." >&2
fi

if ! kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
  kind create cluster --config kind-config.yaml --wait 180s
fi

docker build -q -t ledger:dev app/
kind load docker-image ledger:dev --name "$CLUSTER" >/dev/null

kubectl apply -f manifests/10-postgres.yaml -f manifests/20-telemetry.yaml -f manifests/30-app.yaml >/dev/null

for d in postgres jaeger otel-collector ledger; do
  kubectl -n "$NAMESPACE" rollout status "deploy/$d" --timeout=180s
done


echo
echo "ledger    http://localhost:8080"
echo "jaeger    http://localhost:16686"
echo
echo "next: curl -s -X POST localhost:8080/append -H 'content-type: application/json' -d '{\"value\":\"check\"}'"
