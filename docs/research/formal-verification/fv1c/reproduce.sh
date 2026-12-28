#!/usr/bin/env bash
# Usage: bash reproduce.sh REPO LEAN_BIN GO_BIN NEW_OUTPUT
set -euo pipefail
test "$#" -eq 4
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"; leanbin="$(cd "$2" && pwd)"; gobin="$(cd "$3" && pwd)"
test ! -e "$4"; mkdir "$4"; out="$(cd "$4" && pwd)"
case "$out/" in "$repo/"*) exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
pin=5799f03faa4d7e4491b0a76b1af3b824d3070f25
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = a8d0c3141fdcef23e1568e30e0c44c27472c588a
prior=3ef25cb82f56cecd6e312eae6b006bef8761720f
for f in FV1a.lean FV1bSource.lean FirstLight.sic; do
 git -C "$repo" show "$prior:docs/research/formal-verification/fv1b/$f" | cmp - "$here/$f"
done
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 GOFLAGS=-p=1 LEAN_NUM_THREADS=1
export GOCACHE="$out/gocache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
mkdir "$out/model" "$out/src" "$out/evidence"; e="$out/evidence"
cp "$here/"*.lean "$out/model/"
git -C "$repo" archive "$pin" | tar xf - -C "$out/src"
python3 "$here/generate.py" > "$e/fixtures.jsonl"
cp "$here/fv1c_bridge_test.go.in" "$out/src/compiler/fv1c_bridge_test.go"
export FV1C_FIXTURES="$e/fixtures.jsonl" FV1C_GO_ADMISSION="$e/actual.tsv" FV1C_GO_RUN="$e/go-run.tsv"
(
 cd "$out/src"
 gofmt -w compiler/fv1c_bridge_test.go
 go test -buildvcs=false -pgo=off -count=1 ./... | tee "$e/regression.log"
 go vet ./...
 go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
 { "$out/sic" run conformance/canonical/valid/FirstLight.sic; "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85; } | tee "$e/cli.txt"
 FV1C_GO_ADMISSION="$e/race-actual.tsv" FV1C_GO_RUN="$e/race-run.tsv" go test -race -buildvcs=false -pgo=off -count=1 -run '^TestFV1cActualCheck$' -v ./compiler | tee "$e/race.log"
 cmp "$e/race-actual.tsv" "$e/actual.tsv"; cmp "$e/race-run.tsv" "$e/go-run.tsv"
)
(
 cd "$out/model"; export LEAN_PATH=.
 lean -o FV1a.olean FV1a.lean
 lean -o FV1bSource.olean FV1bSource.lean
 lean -o FV1bWire.olean FV1bWire.lean
 lean -o FV1c.olean FV1c.lean | tee "$e/kernel.log"
 test "$(grep -c "^'SIC.FV1c." "$e/kernel.log")" = 8
 ! grep -q sorryAx "$e/kernel.log"
 leanchecker -v FV1c
 mapfile -t decls < <(grep '^theorem ' FV1c.lean | sed -E 's/^theorem ([A-Za-z0-9_]+).*/SIC.FV1c.\1/')
 leanexport FV1c -- "${decls[@]}" > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean --run FV1cBridge.lean "$e/actual.tsv" "$e/go-run.tsv" "$e/lean-run.tsv"
 cmp "$e/go-run.tsv" "$e/lean-run.tsv"
 sed 's/| .sub => 16/| .sub => 15/' FV1c.lean > BrokenMinus.lean
 if lean BrokenMinus.lean > "$e/negative-minus.txt" 2>&1; then exit 1; fi
 sed 's/\[simple 1 s\] ++ emitExpr x ++ \[simple 14 s\]/emitExpr x ++ [simple 14 s]/' FV1c.lean > BrokenCharge.lean
 if lean BrokenCharge.lean > "$e/negative-charge.txt" 2>&1; then exit 1; fi
 sed 's/src = source x ∧ w = work x ∧ records = number (emitWork w) 0)/w = work x ∧ records = number (emitWork w) 0)/' FV1c.lean > BrokenSource.lean
 if lean BrokenSource.lean > "$e/negative-source.txt" 2>&1; then exit 1; fi
)
(cd "$e"; sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1C_REPRODUCTION_PASS
