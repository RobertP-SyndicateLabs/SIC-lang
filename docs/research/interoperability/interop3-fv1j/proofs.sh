#!/usr/bin/env bash
set -euo pipefail
P=$(cd "$(dirname "$0")" && pwd)
E=$(cd "$1" && pwd)
M="$2"
mkdir "$M";cp "$P/FV1f.lean" "$P/FV1j.lean" "$M/"
export LEAN_PATH=. LEAN_NUM_THREADS=1 PYTHONDONTWRITEBYTECODE=1
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
cd "$M"
lean -o FV1f.olean FV1f.lean > "$E/lean-foundation.log"
lean -o FV1j.olean FV1j.lean > "$E/lean.log"
leanchecker -v FV1j > "$E/leanchecker.log"
leanexport FV1j -- SIC.FV1j.expression_correspondence SIC.FV1j.and_skip SIC.FV1j.or_skip SIC.FV1j.failed_left_no_continuation > "$E/leanexport.ndjson"
lean4lean --import "$E/leanexport.ndjson" > "$E/lean4lean.log"
python3 "$P/certificates.py" "$E/bundles.jsonl" Certificates.lean
lean -o Certificates.olean Certificates.lean > "$E/certificates.log"
leanchecker -v Certificates > "$E/certificates-checker.log"
mapfile -t names < <(grep '^theorem cert' Certificates.lean | cut -d' ' -f2)
leanexport Certificates -- "${names[@]}" > "$E/certificates.ndjson"
lean4lean --import "$E/certificates.ndjson" > "$E/certificates-lean4lean.log"
python3 "$P/negative_proofs.py" "$M" "$E"
test "$(grep -c 'does not depend on any axioms' "$E/certificates.log")" = "${#names[@]}"
if grep -q 'sorryAx' "$E/lean.log" "$E/certificates.log"; then exit 1; fi
echo FV1J_PROOF_REPLAY_PASS
