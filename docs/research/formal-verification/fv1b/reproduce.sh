#!/usr/bin/env bash
# Linux AMD64 isolated research. No network, push, or production modification.
# Usage: bash reproduce.sh SOURCE_REPO LEAN_BIN GO_BIN NEW_OUTPUT_DIR
set -euo pipefail
test "$#" -eq 4
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"; leanbin="$(cd "$2" && pwd)"; gobin="$(cd "$3" && pwd)"
test ! -e "$4"; mkdir "$4"; out="$(cd "$4" && pwd)"
case "$out/" in "$repo/"*) echo 'output must be outside source repository' >&2; exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
pin=5799f03faa4d7e4491b0a76b1af3b824d3070f25
tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a
prior=e165f68f2fe89254a14d288b2e36d7d5adfff041
old=30230221b2756b8c6f06f5acd48bf062596802d5
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = "$tree"
test "$(git -C "$repo" rev-parse "$old^{tree}")" = 2f9f266fabee4aeafc204e3889376724c6423269
test "$(git -C "$repo" ls-tree -r "$pin" | sha256sum | cut -d' ' -f1)" = "$(cat "$here/evidence/maintained-tree-list.sha256")"
git -C "$repo" diff --name-only "$old" "$pin" | cmp - "$here/evidence/base-change-paths.txt"
for f in FV1a.lean FV1aExprProofs.lean FirstLight.sic; do
  git -C "$repo" show "$prior:docs/research/formal-verification/fv1a/$f" | cmp - "$here/$f"
done
git -C "$repo" show "$prior:docs/research/formal-verification/fv1a/fv1a_clean_test.go.in" | cmp - "$here/prior_fv1a_clean_test.go.in"
git -C "$repo" show "$prior:docs/research/formal-verification/fv1a/evidence/lean-modeled.tsv.gz" | cmp - "$here/prior-model.tsv.gz"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 GOFLAGS=-p=1 LEAN_NUM_THREADS=1
export GOCACHE="$out/gocache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
mkdir "$out/model" "$out/src" "$out/evidence"
e="$out/evidence"
cp "$here/"*.lean "$here/"*.py "$here/FirstLight.sic" "$out/model/"
git -C "$repo" archive "$pin" | tar xf - -C "$out/src"
(cd "$out/src"; sha256sum -c "$here/evidence/source-files.sha256"; cmp conformance/canonical/valid/FirstLight.sic "$here/FirstLight.sic")
python3 "$here/generate.py" > "$e/fixtures.jsonl"
cp "$here/fv1b_bridge_test.go.in" "$out/src/compiler/fv1b_bridge_test.go"
cp "$here/prior_fv1a_clean_test.go.in" "$out/src/compiler/fv1a_clean_test.go"
gzip -dc "$here/prior-model.tsv.gz" > "$e/prior-model.tsv"
export SIC_FV1A_MODEL="$e/prior-model.tsv"
export FV1B_FIXTURES="$e/fixtures.jsonl" FV1B_GO_ADMISSION="$e/go-admission.tsv" FV1B_GO_RUN="$e/go-run.tsv"
(
  cd "$out/src"
  gofmt -w compiler/fv1b_bridge_test.go compiler/fv1a_clean_test.go
  go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1bActualCheck$' -v ./compiler | tee "$e/go-check.log"
  go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1aCleanCorrespondence$' -v ./compiler | tee "$e/prior-pin-replay.log"
  go test -buildvcs=false -pgo=off -count=1 ./... | tee "$e/full-regression.log"
  go vet ./... | tee "$e/vet.log"
  go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
  { "$out/sic" run conformance/canonical/valid/FirstLight.sic; "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85; "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 115; } | tee "$e/cli-smoke.txt"
  cmp "$e/cli-smoke.txt" "$here/evidence/cli-smoke.txt"
  FV1B_GO_ADMISSION="$e/go-admission-race.tsv" FV1B_GO_RUN="$e/go-run-race.tsv" go test -race -buildvcs=false -pgo=off -count=1 -run '^TestFV1bActualCheck$' -v ./compiler | tee "$e/race.log"
  cmp "$e/go-admission.tsv" "$e/go-admission-race.tsv"; cmp "$e/go-run.tsv" "$e/go-run-race.tsv"
)
(
 cd "$out/model"
 export LEAN_PATH=.
 lean -j1 -M1400 -o FV1a.olean FV1a.lean > "$e/lean-FV1a.log"
 lean -j1 -M1400 -o FV1aExprProofs.olean FV1aExprProofs.lean > "$e/lean-FV1aExprProofs.log"
 lean -j1 -M1400 -o FV1bSource.olean FV1bSource.lean | tee "$e/lean-kernel.log"
 lean -j1 -M1400 -o FV1bMeaning.olean FV1bMeaning.lean | tee "$e/lean-meaning.log"
 lean -j1 -M1400 -o FV1bAudit.olean FV1bAudit.lean
 python3 - "$e" <<'PY'
import re,sys,pathlib
p=pathlib.Path(sys.argv[1]); count=0
for name in ('lean-kernel.log','lean-meaning.log'):
 for line in (p/name).read_text().splitlines():
    if line.startswith("'SIC.FV1b."):
      count+=1
      if 'depends on axioms:' in line:
        allowed={'propext','Classical.choice','Quot.sound'}
        got=set(line.split('[')[1].split(']')[0].replace(' ','').split(','))
        assert got<=allowed,(line,got)
      else:assert 'does not depend on any axioms' in line,line
assert count==30,count
print('FV1B_AXIOM_AUDIT_PASS',count)
PY
 leanchecker -v FV1a FV1aExprProofs FV1bSource FV1bMeaning 2>&1 | tee "$e/leanchecker-final.log"
 mapfile -t decls < <(grep -h '^theorem ' FV1bSource.lean FV1bMeaning.lean | sed -E 's/^theorem ([A-Za-z0-9_]+).*/SIC.FV1b.\1/')
 test "${#decls[@]}" -eq 30
 leanexport FV1bAudit -- "${decls[@]}" > "$e/proof-export-final.ndjson"
 lean4lean --import "$e/proof-export-final.ndjson" 2>&1 | tee "$e/lean4lean-final.log"
 lean -j1 -M1800 --run FV1bBridge.lean "$e/go-admission.tsv" "$e/go-run.tsv" "$e/lean-admissions.tsv" "$e/lean-run.tsv" | tee "$e/lean-bridge.log"
 python3 negative.py "$out/negative" "$e" | tee "$e/negative-summary.log"
 python3 verify.py "$e" | tee "$e/independent-recount.log"
)
(cd "$e"; sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1B_REPRODUCTION_PASS
