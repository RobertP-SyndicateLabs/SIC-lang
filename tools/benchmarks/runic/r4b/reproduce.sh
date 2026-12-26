#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "${1:-$here/../../../..}" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-r4b.XXXXXXXX")"
echo "Disposable results: $w"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
prior=3587268746a07ce6a481b511980490dcb7b20348
r4a=693979888207af54635741f94a1405ca23384c01
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
unset SIC_R4B_SESSION SIC_R4B_MEMORY SIC_R4B_FOCUS || true
export GOCACHE="$w/cache" GOPATH="$w/gopath" GOMAXPROCS=4
[[ "$(go version)" == "go version go1.26.4 "* ]] || { echo 'Pinned Go 1.26.4 required'; exit 1; }
git -C "$repo" cat-file -e "$prior^{commit}"
git -C "$repo" cat-file -e "$base^{commit}"
git -C "$repo" cat-file -e "$r4a^{commit}"
mkdir "$w/work" "$w/trace" "$w/clq" "$w/results"
for target in work trace; do
    git -C "$repo" archive "$base" | tar -xf - -C "$w/$target"
    python3 "$here/overlay.py" "$w/$target"
    (cd "$w/$target"; gofmt -w compiler/r4b*.go compiler/runic_preview_codec.go compiler/canonical_bridge.go)
    cmp "$here/evaluate.go.txt" "$w/$target/compiler/r4b_evaluator.go"
done
# Correctness and trace-free candidate.
(cd "$w/work"
  go test -pgo=off ./compiler -run '^TestR4B' -count=1 -v | tee "$w/results/qualification.txt"
  python3 "$here/diagnostics.py" "$w/work" | tee "$w/results/diagnostics.txt"
  go test -pgo=off ./... -count=1 | tee "$w/results/suite.txt"
  go vet ./... > "$w/results/vet.txt"
  go test -pgo=off -race ./compiler -run '^TestR4B' -count=1 -v | tee "$w/results/race.txt"
  go test -pgo=off -c -o "$w/bench" ./compiler
)
git -C "$repo" archive "$r4a" tools/benchmarks/clq/clq2b | tar -xf - -C "$w/clq"
clq="$w/clq/tools/benchmarks/clq/clq2b"
python3 "$clq/evidence.py" "$clq/results" "$w/clq/unused" --decode > "$w/clq/oracle.jsonl"
export R4B_CLQ_ORACLE="$w/clq/oracle.jsonl"
python3 "$here/trace.py" "$w/trace"
(cd "$w/trace"
  gofmt -w compiler/r4b*.go compiler/runic_preview_evaluator.go compiler/canonical_bridge.go
  go test -pgo=off ./compiler -run '^TestR4B(Trace|CLQ|Dynamic|AllTags)' -count=1 -v | tee "$w/results/trace.txt"
)
python3 "$here/negative.py" "$w/trace" > "$w/results/negative-runtime.txt"
# Timing is opt-in and sequential; no other heavy jobs should share this host.
if [[ "${SIC_R4B_MEASURE:-0}" == 1 ]]; then
   export GOMAXPROCS=1
   for session in 1 2; do
      cpu=$((session-1))
      (cd "$w/work"; SIC_R4B_SESSION="$session" taskset -c "$cpu" "$w/bench" -test.run '^TestR4BTiming$' -test.v -test.benchtime=15ms -test.count=1) | tee "$w/results/timing-session-$session.txt"
   done
   for session in 1 2; do
      cpu=$((session-1))
      (cd "$w/work"; SIC_R4B_SESSION="$session" SIC_R4B_FOCUS=1 taskset -c "$cpu" "$w/bench" -test.run '^TestR4BTiming$' -test.v -test.benchtime=60ms -test.count=1) | tee "$w/results/focus-session-$session.txt"
   done
   (cd "$w/work"; SIC_R4B_MEMORY=1 taskset -c 0 "$w/bench" -test.run '^TestR4BRetention$' -test.v -test.count=1) | tee "$w/results/memory.txt"
   python3 "$here/summarize.py" "$w/results"
   python3 "$here/summarize.py" "$w/results" focus
fi
