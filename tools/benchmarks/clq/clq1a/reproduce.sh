#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
test "$(go version | awk '{print $3}')" = go1.26.4
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
git clone -q --no-hardlinks "$repo" "$w/repo"
git -C "$w/repo" checkout -q --detach "$ref"
bash "$w/repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/overlay" timing
cp "$d/sic.go.txt" "$w/overlay/compiler/clq_test.go"
mkdir "$w/bin"
(cd "$w/overlay"; go test -pgo=off -c ./compiler -o "$w/bin/sic.test")
cp "$d/external-pilot.go.txt" "$w/external.go"
go build -pgo=off -o "$w/bin/go" "$w/external.go"
gcc -O3 -std=c11 "$d/native.c" -lgmp -o "$w/bin/c"
g++ -O3 -std=c++17 -x c++ "$d/native.c" -lgmp -o "$w/bin/cpp"
python3 "$d/run.py" "$w/bin" "$out/pilot-raw"
cp "$d/external-final.go.txt" "$w/external.go"
go build -pgo=off -o "$w/bin/go" "$w/external.go"
gcc -O3 -std=c11 "$d/native-final.c" -lgmp -o "$w/bin/c"
g++ -O3 -std=c++17 -x c++ "$d/native-final.c" -lgmp -o "$w/bin/cpp"
python3 "$d/run-primary.py" "$w/bin" "$out/primary-raw"
python3 "$d/run-ceiling-paired.py" "$w/bin" "$out/ceiling-raw"
python3 "$d/run-ceiling-hoisted.py" "$w/bin" "$out/ceiling-hoisted-raw"
for s in pilot primary ceiling ceiling-hoisted; do python3 "$d/summarize.py" "$out/$s-raw" > "$out/$s-summary.csv"; done
python3 "$d/check.py" "$out"
python3 "$d/report_tables.py" "$out" > "$out/TABLES.md"
