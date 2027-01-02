#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$(realpath "$0")")" && pwd)"
REPO="$(cd "$1" && pwd)"
W="$2"
test ! -e "$W"
mkdir -p "$W"
W="$(cd "$W" && pwd)"
BASE=614f54126fe32f0f36cdc6933395a2702ff63637
TREE=0ba90bf28df4f0129e211b371dc56841a6611012
PRIOR=0145cd2b51998a02c0de7dbb247372ea48f64e91
PRIOR_TREE=1c920c57622cbd019d0410c8e8fdc0961dc6eb8a
(cd "$P"; sha256sum -c SHA256SUMS)
test "$(git -C "$REPO" rev-parse "$BASE^{tree}")" = "$TREE"
test "$(git -C "$REPO" rev-parse "$PRIOR^{tree}")" = "$PRIOR_TREE"
test "$(go env GOVERSION)" = go1.26.4
go version
go env GOHOSTOS GOHOSTARCH CGO_ENABLED
python3 --version
git clone --no-hardlinks "$REPO" "$W/work"
cd "$W/work"
git checkout --detach "$BASE"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
test -z "$(git status --porcelain)"
python3 - "$P" "$W" <<'PY'
import sys,json,pathlib
p,w=map(pathlib.Path,sys.argv[1:])
(w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/symbolic3_research_test.go'):str(p/'symbolic_test.go.in')}}))
PY
export SIC_SYMBOLIC_WIRES="$W/wires.jsonl.gz"
go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic3(Qualification|Sizes|WireOracle|TargetedRefusals|CanonicalMetadataRefusals|OffsetMetadata)$' ./compiler 2>&1 | tee "$W/focused.log"
grep -q 'SYMBOLIC3_QUALIFICATION fixtures=64 roundtrips=320 full_fingerprints=10560 malformed_stale=5184 lossy_encode_refused=1216' "$W/focused.log"
cmp "$W/wires.jsonl.gz" "$P/evidence/wires.jsonl.gz"
python3 "$P/oracle.py" "$W/wires.jsonl.gz" | tee "$W/oracle.log"
cmp "$W/oracle.log" "$P/evidence/oracle.log"
git -C "$REPO" show "$PRIOR:tools/research/symbolic2/evidence/wires.jsonl.gz" > "$W/prior-wires.jsonl.gz"
printf '%s  %s\n' ee760a32f2b9df1e92c3044c0cba2429c93af875ddf68b2c038c69c3d77acec3 "$W/prior-wires.jsonl.gz" | sha256sum -c -
python3 "$P/compare-prior.py" "$W/prior-wires.jsonl.gz" "$W/wires.jsonl.gz" | tee "$W/prior.log"
unset SIC_SYMBOLIC_WIRES
go vet ./... 2>&1 | tee "$W/vet.log"
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
test "$("$W/sic" runic examples/runic_nested_arithmetic_demo.sic Child 12 3)" = 4
test "$("$W/sic" runic-nested examples/runic_nested_arithmetic_demo.sic Parent 12 3)" = 40
git -C "$REPO" show "$PRIOR:tools/research/cov4/mixed.sic" > "$W/typed.sic"
test "$("$W/sic" runic-typed-research "$W/typed.sic" Parent true 12 3)" = true
echo SYMBOLIC3_MAINTAINED_CLI_PASS
SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$BASE race=0" "$W/h7.log"
if test "$(go env GOHOSTOS)" = linux; then
  go test -race -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic3(Qualification|TargetedRefusals|CanonicalMetadataRefusals|OffsetMetadata)$' ./compiler 2>&1 | tee "$W/race.log"
else
  echo NON_LINUX_FOCUSED_RACE_NOT_RUN
fi
if test "${SIC_SYMBOLIC_MEASURE:-0}" = 1; then
  for run in 1 2; do
    SIC_SYMBOLIC_REPLICA="$run" go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic3Measurements$' ./compiler 2>&1 | tee "$W/measurement$run.log"
    SIC_SYMBOLIC_REPLICA="$run" go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic3Production$' ./compiler 2>&1 | tee "$W/production$run.log"
  done
  go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic3RetainedMemory$' ./compiler 2>&1 | tee "$W/heap.log"
  python3 "$P/summarize.py" "$W" | tee "$W/measure-summary.log"
fi
test -z "$(git status --porcelain)"
test "$(git rev-parse HEAD^{tree})" = "$TREE"
echo SYMBOLIC3_SOURCE_PRESERVATION_PASS
echo SYMBOLIC3_REPRODUCTION_PASS

