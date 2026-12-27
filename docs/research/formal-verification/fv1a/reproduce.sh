#!/usr/bin/env bash
# Disjoint research reconstruction; no runtime integration, network, or pushes.
# Usage: bash reproduce.sh SOURCE_REPO LEAN_BIN_DIR GO_BIN_DIR NEW_OUTPUT
set -euo pipefail
test "$#" -eq 4
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"; LEAN_BIN="$(cd "$2" && pwd)"; GO_BIN="$(cd "$3" && pwd)"
test ! -e "$4"; mkdir "$4"; out="$(cd "$4" && pwd)"
case "$out/" in "$repo/"*) echo 'output must be outside source repository' >&2; exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
pin=30230221b2756b8c6f06f5acd48bf062596802d5
tree=2f9f266fabee4aeafc204e3889376724c6423269
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = "$tree"
export PATH="$LEAN_BIN:$GO_BIN:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 GOFLAGS=-p=1 LEAN_NUM_THREADS=1
export GOCACHE="$out/gocache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
mkdir "$out/model" "$out/evidence" "$out/clean" "$out/trace"
cp "$here"/FV1a*.lean "$out/model/"
(
 cd "$out/model"
 export LEAN_PATH=.
 lean -j1 -M1400 -o FV1a.olean FV1a.lean 2>&1 | tee "$out/evidence/lean-kernel.log"
 lean -j1 -M1400 -o FV1aPrefix.olean FV1aPrefix.lean 2>&1 | tee "$out/evidence/lean-prefix.log"
 lean -j1 -M1400 -o FV1aExprProofs.olean FV1aExprProofs.lean 2>&1 | tee "$out/evidence/lean-expr-proof.log"
 lean -j1 -M1400 -o FV1aAudit.olean FV1aAudit.lean
 leanchecker -v FV1a FV1aPrefix FV1aExprProofs 2>&1 | tee "$out/evidence/leanchecker.log"
 mapfile -t decls < <(grep '^theorem ' FV1a.lean FV1aPrefix.lean FV1aExprProofs.lean | sed -E 's/^[^:]+:theorem ([A-Za-z0-9_]+).*/SIC.FV1a.\1/')
 test "${#decls[@]}" -eq 26
 leanexport FV1aAudit -- "${decls[@]}" > "$out/evidence/proof-export.ndjson"
 lean4lean --import "$out/evidence/proof-export.ndjson" 2>&1 | tee "$out/evidence/lean4lean-export.log"
 lean -j1 -M1400 --run FV1aRun.lean > "$out/evidence/lean-modeled.tsv"
)
git -C "$repo" archive "$pin" | tar -xf - -C "$out/clean"
git -C "$repo" archive "$pin" | tar -xf - -C "$out/trace"
for lane in clean trace; do
 (cd "$out/$lane"; sha256sum -c "$here/evidence/source-files.sha256"; cmp conformance/canonical/valid/FirstLight.sic "$here/FirstLight.sic")
done
cp "$here/fv1a_clean_test.go.in" "$out/clean/compiler/fv1a_clean_test.go"
(
 cd "$out/clean"
 gofmt -w compiler/fv1a_clean_test.go
 SIC_FV1A_MODEL="$out/evidence/lean-modeled.tsv" go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1aCleanCorrespondence$' -v ./compiler 2>&1 | tee "$out/evidence/go-clean.log"
 go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
 {
 "$out/sic" run conformance/canonical/valid/FirstLight.sic
 "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85
 "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 115
 } | tee "$out/evidence/cli-smoke.log"
 cmp "$out/evidence/cli-smoke.log" "$here/evidence/cli-smoke.log"
)
python3 "$here/fv1a_instrument.py" "$out/trace"
cp "$here/fv1a_trace_test.go.in" "$out/trace/compiler/fv1a_trace_test.go"
(
 cd "$out/trace"
 gofmt -w compiler/fv1a_{observer,trace_test}.go compiler/{canonical_bridge,canonical_accounting}.go
 SIC_FV1A_TRACE="$out/evidence/go-observed.tsv" go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1aActualTrace$' -v ./compiler 2>&1 | tee "$out/evidence/go-trace.log"
)
python3 "$here/verify.py" "$out/evidence" | tee "$out/evidence/verification.log"
(cd "$out/evidence"; sha256sum * > "$out/EVIDENCE_SHA256SUMS")
echo FV1A_REPRODUCTION_PASS
