#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=1
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
ref=3fab5584f4cf554949fe0a6bb6cc66700261d123
test "$(git -C "$repo" rev-parse "$ref^{tree}")" = 74dca5e14a51df328dcc18d534c30e4faefe0c29
test "$(go env GOVERSION)" = go1.26.4
out="$(mkdir -p "${1:?output directory}" && cd "$1" && pwd)"
w="$(mktemp -d)"
trap 'rm -rf "$w"' EXIT
python3 "$d/fixtures.py" > "$w/input.tsv"
cut -f1,5,6 "$w/input.tsv" > "$w/expected.tsv"
python3 "$d/python.py" < "$w/input.tsv" > "$w/python.tsv"
node "$d/node.js" < "$w/input.tsv" > "$w/node.tsv"
cp "$d/external.go.txt" "$w/external.go"
go build -pgo=off -o "$w/go" "$w/external.go"
"$w/go" < "$w/input.tsv" > "$w/go.tsv"
gcc -O3 -std=c11 "$d/native.c" -lgmp -o "$w/c"
"$w/c" < "$w/input.tsv" > "$w/c.tsv"
g++ -O3 -std=c++17 -x c++ "$d/native.c" -lgmp -o "$w/cpp"
"$w/cpp" < "$w/input.tsv" > "$w/cpp.tsv"
bash "$repo/tools/benchmarks/runic/r3b1a/setup.sh" "$w/overlay" trace
cp "$d/sic.go.txt" "$w/overlay/compiler/clq1b_test.go"
(cd "$w/overlay"; CLQ_FIXTURES="$w/input.tsv" CLQ_SIC_OUTPUT="$w/sic.tsv" go test -pgo=off -count=1 -run '^TestCLQ1BNumeric$' -v ./compiler)
for lane in python node go c cpp sic; do
 cmp "$w/expected.tsv" "$w/$lane.tsv"
 echo "$lane: $(wc -l < "$w/$lane.tsv") exact state/result/refusal outcomes match"
done
sha256sum "$w/input.tsv" "$w/expected.tsv" "$w"/{python,node,go,c,cpp,sic}.tsv | sed "s|$w/||" > "$out/SHA256SUMS.txt"
python3 - "$w/input.tsv" > "$out/cases.tsv" <<'PY2'
import sys,hashlib
sys.set_int_max_str_digits(0)
print("id\top\ta_bits\tb_bits\tstatus\tlast_state_bits\tlast_state_sha256")
for line in open(sys.argv[1]):
 i,o,a,b,s,x=line.rstrip("\n").split("\t")
 print(i,o,int(a).bit_length(),int(b).bit_length(),s,int(x).bit_length(),hashlib.sha256(x.encode()).hexdigest(),sep="\t")
PY2
