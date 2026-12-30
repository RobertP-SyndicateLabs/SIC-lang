#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1 PYTHONOPTIMIZE=0
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
mkdir "$2"
out=$(cd "$2" && pwd)
base=f9963d434850457e7fa5917676a0bee28cb27471
prior=45229b60c515140a151c5415974532921fce74a8
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
test "$(git -C "$repo" rev-parse "$prior^{tree}")" = bfde8d10c3a6052c155a79d9867a2d03cf9251be
(cd "$here"; sha256sum -c SHA256SUMS)
git -C "$repo" show "$prior:docs/research/interoperability/interop0/check.py" > "$out/oldcheck.py"
mkdir "$out/work"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
cp "$here/witness_test.go.in" "$out/work/compiler/interop1_witness_test.go"
(cd "$out/work"; INTEROP_ROWS="$out/rows.jsonl" INTEROP_BUNDLES="$out/bundles.jsonl" go test -p 2 -pgo=off ./compiler -run '^TestInterop1$' -count=1 -v)
gzip -dc "$here/evidence/bundles.jsonl.gz" | cmp - "$out/bundles.jsonl"
gzip -dc "$here/evidence/rows.jsonl.gz" | cmp - "$out/rows.jsonl"
python3 "$here/oracle.py" "$out/bundles.jsonl" "$out/rows.jsonl" | tee "$out/source-oracle.log"
cmp "$out/source-oracle.log" "$here/evidence/source-oracle.log"
python3 "$here/qualify.py" "$out/bundles.jsonl" "$out/rows.jsonl" "$out/oldcheck.py" "$out/qualification" | tee "$out/qualification.log"
cmp "$out/qualification.log" "$here/evidence/qualification.log"
cmp "$out/qualification/artifact-sha256.txt" "$here/evidence/artifact-sha256.txt"
python3 "$here/strict_extra.py" "$out/bundles.jsonl" "$out/qualification/gate" | tee "$out/strict-extra.log"
cmp "$out/strict-extra.log" "$here/evidence/strict-extra.log"
python3 "$here/failure_controls.py" "$out/bundles.jsonl" "$out/rows.jsonl" "$out/qualification/artifacts" "$out/failure-controls" | tee "$out/failure-controls.log"
cmp "$out/failure-controls.log" "$here/evidence/failure-controls.log"
python3 "$here/bindings.py" "$out/bundles.jsonl" "$out/qualification/artifacts" > "$out/artifact-bindings.jsonl"
cmp "$out/artifact-bindings.jsonl" "$here/evidence/artifact-bindings.jsonl"
mkdir "$out/published-artifacts";tar -xzf "$here/evidence/artifacts.tar.gz" -C "$out/published-artifacts"
diff -r "$out/published-artifacts" "$out/qualification/artifacts"
echo INTEROP1_REPRODUCTION_PASS
