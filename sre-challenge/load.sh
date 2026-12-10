#!/usr/bin/env bash
# Drives sustained writes against the service and summarises what came back.
# Usage: ./load.sh [concurrency] [seconds]
set -euo pipefail

CONCURRENCY=${1:-20}
DURATION=${2:-25}
URL=${URL:-http://localhost:8080/append}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

end=$(( $(date +%s) + DURATION ))
echo "sending $CONCURRENCY concurrent writers for ${DURATION}s to $URL"

for i in $(seq 1 "$CONCURRENCY"); do
  (
    while [ "$(date +%s)" -lt "$end" ]; do
      code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
        -X POST "$URL" -H 'content-type: application/json' \
        -d "{\"value\":\"load-$i\"}") || code=timeout
      echo "$code" >> "$tmp/worker-$i"
    done
  ) &
done
wait

echo
echo "results:"
cat "$tmp"/worker-* | sort | uniq -c | sort -rn
