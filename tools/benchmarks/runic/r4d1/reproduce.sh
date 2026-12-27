#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)";repo="$(cd "$1" && pwd)"
mkdir -p "$2";w="$(cd "$2" && pwd)";mode="${3:-qualify}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2
unset GOFLAGS SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C2_MEMORY SIC_R3C1_SESSION SIC_R4C1_SESSION SIC_R4D1_SESSION SIC_R4D1_MEMORY
test "$(go env GOVERSION)" = go1.26.4
pin=53ad8c6da465849d6908f65bc61ec2f9c1a097a0;r4c4=5f8ac0350dc000e0e49c982abc4118a8469951d2
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = ad8807bc66ec492ac86f55e043d319b9e033c33e
test "$(git -C "$repo" rev-parse "$r4c4^{tree}")" = 4d7804d4277ab21450a64b6329b6ef64e3fa5141
mkdir -p "$w/results";archive="$w/r4c4-pinned";prior="$archive/tools/benchmarks/runic/r4c4"
setup(){
 test ! -e "$w/base"
 mkdir -p "$archive";git -C "$repo" archive "$r4c4" tools/benchmarks/runic/r4c4 | tar -xf - -C "$archive"
 (cd "$prior";sha256sum -c SHA256SUMS >/dev/null)
 bash "$prior/setup.sh" "$repo" "$w/base"
 python3 "$here/overlay.py" "$w/base/work" "$prior"
 (cd "$w/base/work";gofmt -w compiler/r4d1*.go)
 cmp "$here/reuse.go.txt" "$w/base/work/compiler/r4d1_reuse_test.go"
 cmp "$here/timing.go.txt" "$w/base/work/compiler/r4d1_timing_test.go"
 cp "$w/base/work/compiler/canonical_bridge.go" "$w/guarded.go"
 sha256sum "$w/base/work/compiler/r4d1_reuse_test.go" "$w/base/work/compiler/canonical_bridge.go" | sed 's|  .*/|  |' > "$w/results/qualified-source.txt"
}
gate(){
 local label="$1";local target="$w/results/$1.txt";shift
 if [[ -e "$target" ]] && grep -q '^R4D1_GATE_PASS$' "$target";then return;fi
 if [[ -e "$target.partial" ]];then mv "$target.partial" "$target.interrupted.$(date -u +%s)";fi
 "$@" 2>&1 | tee "$target.partial"
 echo R4D1_GATE_PASS >> "$target.partial";mv "$target.partial" "$target"
 if [[ "${SIC_R4D1_SINGLE_GATE:-0}" == 1 ]];then echo "R4D1_GATE_COMPLETE $label";exit 0;fi
}
restore(){ cp "$here/reuse.go.txt" "$w/base/work/compiler/r4d1_reuse_test.go";cp "$w/guarded.go" "$w/base/work/compiler/canonical_bridge.go"; }
negative(){
 local kind="$1" match="$2" testname="$3";local target="$w/results/negative-$kind.txt"
 if [[ -e "$target" ]] && grep -q '^R4D1_NEGATIVE_CAUGHT$' "$target";then return;fi
 restore;python3 "$here/negative.py" "$w/base/work" "$kind"
 if [[ -e "$target.partial" ]];then mv "$target.partial" "$target.interrupted.$(date -u +%s)";fi
 rc=0;go test -p=1 -pgo=off ./compiler -run "^$testname$" -count=1 -v > "$target.partial" 2>&1 || rc=$?
 restore;test "$rc" != 0 && grep -q "$match" "$target.partial"
 echo R4D1_NEGATIVE_CAUGHT >> "$target.partial";mv "$target.partial" "$target"
 if [[ "${SIC_R4D1_SINGLE_GATE:-0}" == 1 ]];then echo "R4D1_GATE_COMPLETE negative-$kind";exit 0;fi
}
if [[ "$mode" == setup ]];then setup;exit 0;fi
if [[ "$mode" == qualify || "$mode" == all ]];then
 if [[ ! -e "$w/guarded.go" ]];then setup;fi
 cd "$w/base/work";restore;trap restore EXIT
 gate qualification go test -p=1 -pgo=off ./compiler -run '^TestR4(C4|D1)' -count=1 -v
 gate diagnostics python3 "$prior/diagnostics.py" .
 gate suite go test -p=1 -pgo=off ./... -count=1
 gate vet go vet -p=1 ./...
 if [[ "$(go env GOOS)" == android ]];then echo 'Android race not run; ordinary native qualification required' > "$w/results/race.txt";else gate race go test -p=1 -pgo=off -race ./compiler -run '^TestR4(C4|D1)' -count=1 -v;fi
 negative guard 'reuse fingerprint' TestR4D1Boundaries
 negative exact-source 'identity alias' TestR4D1Identity
 negative exact-domain 'identity alias' TestR4D1Identity
 negative generation 'panic: R4d1 invalid release' TestR4D1Identity
 restore
 if [[ ! -e "$w/bench" ]];then go test -p=1 -pgo=off -c -o "$w/bench.partial" ./compiler;mv "$w/bench.partial" "$w/bench";fi
 sha256sum "$w/bench" | cut -d' ' -f1 > "$w/results/benchmark-hash.txt"
 if [[ ! -e "$w/trace-ready" ]];then
  if [[ -e "$w/trace" ]];then mv "$w/trace" "$w/trace-interrupted.$(date -u +%s)";fi
  mkdir "$w/trace";cp -a "$w/base/work/." "$w/trace";python3 "$here/trace.py" "$w/trace" "$prior"
  (cd "$w/trace";gofmt -w compiler/r4c*.go compiler/r4d1*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go)
  touch "$w/trace-ready"
 fi
 if [[ ! -e "$w/clq/oracle.jsonl" ]];then
  mkdir -p "$w/clq";git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
  clq="$w/clq/tools/benchmarks/clq/clq2b";python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl.partial";mv "$w/clq/oracle.jsonl.partial" "$w/clq/oracle.jsonl"
 fi
 export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl"
 cd "$w/trace"
 gate trace go test -p=1 -pgo=off ./compiler -run '^TestR4(C4|D1)TracePrefixes$' -count=1 -v
 gate clq go test -p=1 -pgo=off ./compiler -run '^TestR4(C4|D1)CLQ$' -count=1 -v
 cd "$w/base/work";restore;trap - EXIT
 echo R4D1_QUALIFICATION_COMPLETE
fi
if [[ "$mode" == measure || "$mode" == all ]];then
 for gate in qualification trace clq;do grep -q '^R4D1_GATE_PASS$' "$w/results/$gate.txt";done
 test "$(sha256sum "$w/bench"|cut -d' ' -f1)" = "$(cat "$w/results/benchmark-hash.txt")"
 bash "$here/measure.sh" "$w"
fi
