#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
mode="${3:-qualify}"
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2 GOCACHE="${GOCACHE:-$w/../r4c7-cache}" GOPATH="${GOPATH:-$w/../r4c7-gopath}"
unset GOFLAGS SIC_R4C7_SESSION SIC_R4C7_FOCUS SIC_R4C7_MEMORY SIC_R4C6_SESSION SIC_R4C6_FOCUS SIC_R4C6_MEMORY SIC_R4C5_SESSION SIC_R4C5_FOCUS SIC_R4C5_MEMORY SIC_R4C4_SESSION SIC_R4C4_FOCUS SIC_R4C4_MEMORY SIC_R3C2_SESSION SIC_R3C1_SESSION SIC_R4C1_SESSION
export GOFLAGS=-p=1
test "$(go env GOVERSION)" = go1.26.4
stop(){ if [[ "${SIC_R4C7_STOP_AFTER:-}" == "$1" ]];then echo "CHECKPOINT_COMPLETE $1";exit 0;fi; }
if [[ "$mode" == qualify || "$mode" == all ]];then
 if [[ ! -d "$w/work" ]];then bash "$here/setup.sh" "$repo" "$w";fi
 mkdir -p "$w/results"
 log(){ local name="$1";shift;if [[ -e "$w/results/$name" ]];then return;fi
  if [[ -e "$w/results/$name.partial" ]];then mv "$w/results/$name.partial" "$w/results/$name.interrupted.$(date -u +%s)";fi
  "$@" 2>&1 | tee "$w/results/$name.partial";mv "$w/results/$name.partial" "$w/results/$name"
 }
 cd "$w/work"
 log qualification.txt go test -pgo=off ./compiler -run '^TestR4C7' -count=1 -v
 grep -q '^PASS$' "$w/results/qualification.txt"; stop qualification
 if [[ ! -e "$w/results/diagnostics.txt" ]];then
  mkdir -p "$w/meta-original"
  for f in H60_DIAGNOSTIC_REGISTRY.json H61_DIAGNOSTIC_SEMANTICS.json;do
   if [[ ! -e "$w/meta-original/$f" ]];then cp "docs/language-design/$f" "$w/meta-original/$f";else cp "$w/meta-original/$f" "docs/language-design/$f";fi
  done
  log diagnostics.txt python3 "$here/diagnostics.py" .
 fi
 log suite.txt go test -pgo=off ./... -count=1
 if [[ ! -e "$w/results/vet.txt" ]];then go vet ./... > "$w/results/vet.txt.partial";echo 'go vet ./...: PASS' >> "$w/results/vet.txt.partial";mv "$w/results/vet.txt.partial" "$w/results/vet.txt";fi
 stop suite
 if [[ "$(go env GOOS)" == android ]];then echo 'Android race not run' > "$w/results/race.txt"
 else
  if [[ ! -e "$w/racebench" ]];then go test -pgo=off -race -c -o "$w/racebench.partial" ./compiler;mv "$w/racebench.partial" "$w/racebench";fi
  if [[ ! -e "$w/results/racebench-sha256.txt" ]];then sha256sum "$w/racebench"|cut -d' ' -f1 > "$w/results/racebench-sha256.txt";fi
  test "$(sha256sum "$w/racebench"|cut -d' ' -f1)" = "$(cat "$w/results/racebench-sha256.txt")"
  stop race-build
  log race.txt "$w/racebench" -test.run '^TestR4C7' -test.count=1 -test.v
  grep -q '^PASS$' "$w/results/race.txt"
 fi
 stop race
 for defect in unguarded fallback;do
  target="$w/results/negative-$defect.txt"
  if [[ -e "$target" ]];then grep -q 'shared guard defect' "$target";continue;fi
  bad="$(mktemp -d "$w/../r4c7-negative.XXXXXXXX")";cp -a "$w/work/." "$bad/"
  if [[ "$defect" == unguarded ]];then
   python3 - "$bad/compiler/canonical_bridge.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();assert s.count('v != nil && v.eligible(arguments)')==1
p.write_text(s.replace('v != nil && v.eligible(arguments)','v != nil && (v.eligible(arguments) || v.plan == e.runicPreview)'))
PY
  else
   python3 - "$bad/compiler/r4c6_evaluator.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();assert s.count('n, err = left.add(right)')==1
p.write_text(s.replace('n, err = left.add(right)','n, err = left.sub(right)'))
PY
  fi
  if [[ -e "$target.partial" ]];then mv "$target.partial" "$target.interrupted.$(date -u +%s)";fi
  if (cd "$bad";go test -pgo=off ./compiler -run '^TestR4C7Guard$' -count=1 -v) > "$target.partial" 2>&1;then echo "defect escaped: $defect" >&2;exit 1;fi
  grep -q 'shared guard defect' "$target.partial";mv "$target.partial" "$target";rm -rf "$bad"
 done
 if [[ ! -e "$w/bench" ]];then go test -pgo=off -c -o "$w/bench.partial" ./compiler;mv "$w/bench.partial" "$w/bench";fi
 if [[ ! -e "$w/results/bench-sha256.txt" ]];then sha256sum "$w/bench" | cut -d' ' -f1 > "$w/results/bench-sha256.txt";fi
 test "$(sha256sum "$w/bench"|cut -d' ' -f1)" = "$(cat "$w/results/bench-sha256.txt")"
 stop negative
 if [[ ! -e "$w/trace/trace-ready" ]];then
  mkdir -p "$w/trace" "$w/clq";cp -a "$w/work/." "$w/trace/"
  git -C "$repo" archive 693979888207af54635741f94a1405ca23384c01 tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
  clq="$w/clq/tools/benchmarks/clq/clq2b"
  python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
  python3 "$here/trace.py" "$w/trace"
  sed -i -e 's/TestR4C4TracePrefixes/TestR4C7TracePrefixes/g' -e 's/TestR4C4CLQ/TestR4C7CLQ/g' -e 's/r4c4Prep(/r4c7Prep(/g' -e 's/r4c4Routes(/r4c7Routes(/g' "$w/trace/compiler/r4c_trace_test.go"
  (cd "$w/trace";gofmt -w compiler/r4c*.go compiler/runic_preview_evaluator.go compiler/r3c1_evaluator.go compiler/canonical_bridge.go)
  touch "$w/trace/trace-ready"
 fi
 export R4C1_CLQ_ORACLE="$w/clq/oracle.jsonl";cd "$w/trace"
 log trace.txt go test -pgo=off ./compiler -run '^TestR4C7TracePrefixes$' -count=1 -v
 grep -q '^--- PASS: TestR4C7TracePrefixes' "$w/results/trace.txt";stop trace
 log clq.txt go test -pgo=off ./compiler -run '^TestR4C7CLQ$' -count=1 -v
 grep -q '^--- PASS: TestR4C7CLQ' "$w/results/clq.txt";echo QUALIFICATION_COMPLETE
fi
if [[ "$mode" == measure || "$mode" == all ]];then bash "$here/measure.sh" "$w";fi
