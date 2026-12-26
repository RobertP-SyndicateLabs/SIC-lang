#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1 PYTHONDONTWRITEBYTECODE=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
p="$d/../clq2b"
ref=8d7df0ee2cc78abe49f4e9bd56e363f1429c01ab
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = d90357ce79cc00dc673d6999584fb00bbac4b63e
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?out directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
python3 "$p/evidence.py" "$p/results" "$w" --decode > "$w/expect.jsonl"
cat "$p"/results/spec-*.txt > "$w/spec.jsonl"
(cd "$w"; grep -E '  (expect|spec)\.jsonl$' "$p/results/SHA256SUMS.txt" | sha256sum -c -)
for obs in 1 0;do
 suffix="";[[ "$obs" == 0 ]] && suffix=-fast
 gcc -O3 -std=c11 -DOBSERVE=$obs "$d/native.c" -lgmp -o "$w/c$suffix"
 g++ -O3 -std=c++17 -x c++ -DOBSERVE=$obs "$d/native.c" -lgmp -o "$w/cpp$suffix"
 for l in c cpp;do python3 "$d/native_driver.py" "$w/spec.jsonl" "$w/$l$suffix" > "$w/$l$suffix.jsonl";done
done
node "$d/node.js" qualify "$w/spec.jsonl" > "$w/node.jsonl"
node "$d/node.js" qualify "$w/spec.jsonl" fast > "$w/node-fast.jsonl"
for mode in skip-mutation skip-false;do
 macro=SKIP_MUTATION;[[ "$mode" == skip-false ]] && macro=SKIP_FALSE
 gcc -O3 -std=c11 -DOBSERVE=1 -D"$macro"=1 "$d/native.c" -lgmp -o "$w/c-$mode"
 python3 "$d/native_driver.py" "$w/spec.jsonl" "$w/c-$mode" > "$w/c-$mode.jsonl"
 node "$d/node.js" qualify "$w/spec.jsonl" "$mode" > "$w/node-$mode.jsonl"
done
python3 "$d/check.py" "$w" "$out" | tee "$out/qualification.txt"
python3 "$d/archive_negative.py" "$w" | tee -a "$out/qualification.txt"
if [[ "${2:-}" == timing ]];then
 bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/timing" timing
 cp "$p/timing_sic.go.txt" "$w/timing/compiler/clq2b_timing_test.go"
 (cd "$w/timing";go test -pgo=off -c -o "$w/sic.test" ./compiler)
 sed 's/func main() {/func qualifyMain() {/' "$p/go.txt" > "$w/extern_timing.go"
 python3 "$p/go_timing_patch.py" "$p/go.txt" > "$w/go_timing_variant.go"
 cp "$p/timing_go.txt" "$w/timing_go.go"
 go build -pgo=off -o "$w/go-timing" "$w/extern_timing.go" "$w/go_timing_variant.go" "$w/timing_go.go"
 python3 "$d/timing_run.py" "$w" "$out"
 python3 "$d/timing_summary.py" "$out" > "$out/timing-summary.txt"
 python3 "$d/timing_summary.py" "$out" scratch > "$out/scratch-summary.txt"
 python3 "$d/split_timing.py" "$out"
fi
