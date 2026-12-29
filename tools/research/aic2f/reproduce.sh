#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cd "$here"
sha256sum -c SHA256SUMS
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
python3 -B qualify.py > "$tmp/qualification.json"
cmp QUALIFICATION.json "$tmp/qualification.json"
python3 -B isolate.py > "$tmp/isolation.json"
cat "$tmp/isolation.json"
cmp ISOLATION.json "$tmp/isolation.json"
echo AIC2F_OFFLINE_REPLAY_PASS
