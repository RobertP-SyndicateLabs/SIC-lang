#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "${1:-$here/../../../..}" && pwd)"
w="$(mktemp -d "${TMPDIR:-/tmp}/sic-r4b1.XXXXXXXX")"
base=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
research=a63ac087b7b9556c8e3db5eac81ee346abd33765
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=4
export GOCACHE="$w/cache" GOPATH="$w/gopath"
[[ "$(go version)" = "go version go1.26.4 "* ]]
[[ "$(git -C "$repo" rev-parse "$base^{tree}")" = f78f1296a194f6fb205e61b4d47adcc7d8680825 ]]
[[ "$(git -C "$repo" rev-parse "$research^{tree}")" = 9c4bd56e5ac8ba5c73a487efa4ab373a033cf565 ]]
mkdir "$w/work" "$w/research" "$w/results"
git -C "$repo" archive "$base" | tar -xf - -C "$w/work"
git -C "$repo" archive "$research" tools/benchmarks/runic/r4b | tar -xf - -C "$w/research"
prior="$w/research/tools/benchmarks/runic/r4b"
(cd "$prior"; sha256sum -c SHA256SUMS)
python3 "$prior/overlay.py" "$w/work"
cp "$here/profile.go.txt" "$w/work/compiler/r4b1_profile_test.go"
(cd "$w/work"
 gofmt -w compiler/r4b*.go compiler/runic_preview_codec.go compiler/canonical_bridge.go
 cmp compiler/r4b_evaluator.go "$prior/evaluate.go.txt"
 python3 "$prior/diagnostics.py" "$w/work" | tee "$w/results/diagnostics.txt"
 go test -pgo=off ./compiler -run '^TestR4B(1Precheck|Qualification)$' -v | tee "$w/results/precheck.txt"
 go test -pgo=off -c -o "$w/bench" ./compiler
)
if [[ "${SIC_R4B1_MEASURE:-0}" == 1 ]]; then
 bash "$here/measure.sh" "$w/work" "$w/results"
 python3 "$here/summarize.py" "$w/results" "$w/work/compiler"
fi
echo "Disposable results: $w"
