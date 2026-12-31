#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "${1:?repository path required}" && pwd)"
W="${2:?new scratch directory required}"
test ! -e "$W"
mkdir -p "$W"
W="$(cd "$W" && pwd)"
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
TREE=18ce6cdb4f91b079b4c7078ee3719b30ebcfeced
(cd "$P"; sha256sum -c SHA256SUMS)
test "$(git -C "$REPO" rev-parse "$BASE^{tree}")" = "$TREE"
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
(w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/symbolic1_research_test.go'):str(p/'symbolic_test.go.in')}}))
PY
export SIC_SYMBOLIC_WIRES="$W/wires.jsonl.gz"
go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic1(Qualification|Sizes|WireOracle|TargetedRefusals)$' ./compiler 2>&1 | tee "$W/focused.log"
grep -q 'SYMBOLIC1_QUALIFICATION fixtures=64 roundtrips=256 full_fingerprints=8448 malformed_stale=4096 lossy_encode_refused=768' "$W/focused.log"
cmp "$W/wires.jsonl.gz" "$P/evidence/wires.jsonl.gz"
python3 "$P/oracle.py" "$W/wires.jsonl.gz" | tee "$W/oracle.log"
cmp "$W/oracle.log" "$P/evidence/oracle.log"
unset SIC_SYMBOLIC_WIRES
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
test "$("$W/sic" runic compiler/testdata/cov1/quotient.sic Compute 12 3)" = 4
test "$("$W/sic" runic-nested compiler/testdata/cov1/quotient.sic Compute 12 3)" = 4
set +e
OUT=$("$W/sic" symbolic compiler/testdata/cov1/quotient.sic 2>&1); STATUS=$?
set -e
test "$STATUS" = 1
test "$OUT" = "unknown command: symbolic"
echo SYMBOLIC1_MAINTAINED_CLI_ROUTES_PASS
SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$BASE race=0" "$W/h7.log"
if test "$(go env GOHOSTOS)" = linux; then
  go test -race -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic1(Qualification|TargetedRefusals)$' ./compiler 2>&1 | tee "$W/race.log"
else
  echo NON_LINUX_FOCUSED_RACE_NOT_RUN
fi
if test "${SIC_SYMBOLIC_MEASURE:-0}" = 1; then
  for run in 1 2; do
    go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic1Measurements$' ./compiler 2>&1 | tee "$W/measurement$run.log"
  done
  go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic1Production$' ./compiler 2>&1 | tee "$W/production1.log"
  go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic1RetainedMemory$' ./compiler 2>&1 | tee "$W/heap.log"
  python3 "$P/summarize.py" "$W" | tee "$W/measure-summary.log"
fi
test -z "$(git status --porcelain)"
echo SYMBOLIC1_SOURCE_PRESERVATION_PASS
echo SYMBOLIC1_REPRODUCTION_PASS
