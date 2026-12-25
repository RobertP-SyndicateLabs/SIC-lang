#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
test "$(git -C "$repo" rev-parse '66189d349315afc57c82dc1f3e10a9d15a700790^{tree}')" = a6835a330a49ede0e0a19a51236fba640c87a6b5
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/overlay" trace
cp "$d/sic.go.txt" "$w/overlay/compiler/clq2_test.go"
python3 - "$w/overlay/compiler/canonical_bridge.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='\n}\n\nfunc (e *canonicalExecutor) reference('
assert s.count(a)==1
s=s.replace(a,'\n if e.r2SlotTrace != nil && name=="x" {entry,present,_:=readSigilBinding(frame.sigils,name); if present && entry.canonical!=nil {n,ok:=entry.canonical.asInteger(); if ok {e.r2SlotTrace("bind",2,true,n.String())}}}'+a)
p.write_text(s)
PY
(cd "$w/overlay"; CLQ_SPEC="$w/spec.jsonl" CLQ_EXPECT="$w/expect.jsonl" go test -pgo=off -count=1 -run '^TestCLQ2$' -v ./compiler)
cp "$d/go.txt" "$w/external.go"; go build -pgo=off -o "$w/go" "$w/external.go"
for mode in '' skip-mutation skip-false; do
 suffix=""; [[ -z "$mode" ]] || suffix="-$mode"
 python3 "$d/python.py" "$w/spec.jsonl" "$mode" > "$w/python$suffix.jsonl"
 python3 "$d/python_fast.py" "$w/spec.jsonl" "$mode" > "$w/python-fast$suffix.jsonl"
 "$w/go" "$w/spec.jsonl" "$mode" > "$w/go$suffix.jsonl"
done
python3 "$d/check.py" "$w/expect.jsonl" "$w/python.jsonl" "$w/go.jsonl" "$w/python-skip-mutation.jsonl" "$w/python-skip-false.jsonl" "$w/go-skip-mutation.jsonl" "$w/go-skip-false.jsonl"
python3 "$d/check.py" "$w/expect.jsonl" "$w/python-fast.jsonl" "$w/python-fast-skip-mutation.jsonl" "$w/python-fast-skip-false.jsonl"
python3 "$d/evidence.py" "$w" "$out"
if [[ "${2:-}" == timing ]]; then
 bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/timing-overlay" timing
 cp "$d/timing_sic.go.txt" "$w/timing-overlay/compiler/clq2_timing_test.go"
 (cd "$w/timing-overlay"; go test -pgo=off -c -o "$w/sic.test" ./compiler)
 sed 's/func main() {/func qualifyMain() {/' "$d/go.txt" > "$w/external_timing.go"; cp "$d/timing_go.txt" "$w/timing.go"
 go build -pgo=off -o "$w/go-timing" "$w/external_timing.go" "$w/timing.go"
 python3 "$d/timing_run.py" "$w" "$out"
 python3 "$d/timing_summary.py" "$out" > "$out/timing-summary.txt"
 python3 "$d/challenge_run.py" "$w" "$out"
 python3 "$d/challenge_summary.py" "$out" > "$out/challenge-summary.txt"
fi
