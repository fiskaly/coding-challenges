#!/usr/bin/env bash
# Returns the stack to a known state without touching the fault definition.
set -euo pipefail
cd "$(dirname "$0")"

kubectl -n ledger exec deploy/postgres -- psql -U ledger -d ledger -c 'TRUNCATE entries RESTART IDENTITY;'
kubectl -n ledger rollout restart deploy/ledger >/dev/null
kubectl -n ledger rollout status deploy/ledger --timeout=120s
echo "reset complete"
