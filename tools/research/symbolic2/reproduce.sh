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
(w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'work/compiler/symbolic2_research_test.go'):str(p/'symbolic_test.go.in')}}))
PY
export SIC_SYMBOLIC_WIRES="$W/wires.jsonl.gz"
go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic2(Qualification|Sizes|WireOracle|TargetedRefusals|CanonicalMetadataRefusals)$' ./compiler 2>&1 | tee "$W/focused.log"
grep -q 'SYMBOLIC2_QUALIFICATION fixtures=64 roundtrips=192 full_fingerprints=6336 malformed_stale=3072 lossy_encode_refused=576' "$W/focused.log"
cmp "$W/wires.jsonl.gz" "$P/evidence/wires.jsonl.gz"
python3 "$P/oracle.py" "$W/wires.jsonl.gz" | tee "$W/oracle.log"
cmp "$W/oracle.log" "$P/evidence/oracle.log"
PRIOR=d35ee7cb86715ae376353e56d6a098c57542407c
test "$(git -C "$REPO" rev-parse "$PRIOR^{tree}")" = 9182a6abe51e910a08e8853d78ccce6899eeb34f
git -C "$REPO" show "$PRIOR:tools/research/symbolic1/evidence/wires.jsonl.gz" > "$W/prior-wires.jsonl.gz"
printf '%s  %s\n' e3e83ef322214e9a6975efc7f806626c6605e75509fd4a7f1959f814ac7082e7 "$W/prior-wires.jsonl.gz" | sha256sum -c -
python3 "$P/compare-prior.py" "$W/prior-wires.jsonl.gz" "$W/wires.jsonl.gz"
unset SIC_SYMBOLIC_WIRES
go vet ./...
go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
SIC_RACE=0 bash tools/qualify-h7.sh 2>&1 | tee "$W/h7.log"
grep -q "H7_AUTOMATED_PASS revision=$BASE race=0" "$W/h7.log"
if test "$(go env GOHOSTOS)" = linux; then
  go test -race -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic2(Qualification|TargetedRefusals|CanonicalMetadataRefusals)$' ./compiler 2>&1 | tee "$W/race.log"
else
  echo NON_LINUX_FOCUSED_RACE_NOT_RUN
fi
if test "${SIC_SYMBOLIC_MEASURE:-0}" = 1; then
  for run in 1 2; do
    go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic2Measurements$' ./compiler 2>&1 | tee "$W/measurement$run.log"
  done
  go test -count=1 -v -benchtime=100x -overlay "$W/overlay.json" -run '^TestSymbolic2Production$' ./compiler 2>&1 | tee "$W/production1.log"
  go test -count=1 -v -overlay "$W/overlay.json" -run '^TestSymbolic2RetainedMemory$' ./compiler 2>&1 | tee "$W/heap.log"
  python3 "$P/summarize.py" "$W" | tee "$W/measure-summary.log"
fi
test -z "$(git status --porcelain)"
echo SYMBOLIC2_SOURCE_PRESERVATION_PASS
echo SYMBOLIC2_REPRODUCTION_PASS
