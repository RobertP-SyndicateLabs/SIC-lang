#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(mktemp -d)"
echo "R.1 scratch: $w"
baseline=ef70e8da56827e913befd8228362f090f64dc88d
test "$(git -C "$repo" rev-parse "$baseline^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
test "$(go env GOVERSION)" = go1.26.4
git -C "$repo" archive "$baseline" | tar -x -C "$w"
for f in lowering evaluate differential benchmark; do cp "$d/$f.go.txt" "$w/compiler/r1_${f}_test.go"; done
python3 - "$w/compiler/canonical_bridge.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
old='type canonicalExecutor struct {'
if s.count(old)!=1: raise SystemExit("executor anchor mismatch")
s=s.replace(old,old+'\n r1Body func(*canonicalExecutor,*canonical.Undertaking,*canonicalFrame) canonicalResult')
old='result := e.passage(work.Body, frame)'
if s.count(old)!=1: raise SystemExit("invocation anchor mismatch")
s=s.replace(old,'var result canonicalResult\n if e.r1Body != nil {result=e.r1Body(e,work,frame)} else {result=e.passage(work.Body,frame)}')
p.write_text(s)
PY
cd "$w"
go test -pgo=off -count=1 -v -run '^TestRunicR1' ./compiler
if [[ "${R1_RACE:-0}" == 1 ]]; then go test -pgo=off -race -count=1 -run '^TestRunicR1' ./compiler; fi
if [[ "${R1_BENCH:-0}" == 1 ]]; then go test -pgo=off -run '^$' -bench '^BenchmarkRunicR1$' -benchmem -benchtime=150ms -count=5 ./compiler; fi
if [[ -n "${R1_PAIRED_CPUS:-}" ]]; then
  go test -pgo=off -c -o "$w/r1.test" ./compiler
  python3 -B "$d/paired.py" "$w/r1.test" "$w/paired.csv" "$R1_PAIRED_CPUS"
  echo "RAW: $w/paired.csv"
fi
