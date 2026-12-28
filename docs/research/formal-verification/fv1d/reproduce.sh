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
prior=815c3f128c2e8df5cf777b4375d1295809319f9d
for f in FV1a.lean FV1bSource.lean FV1bWire.lean FV1c.lean FirstLight.sic; do
 git -C "$repo" show "$prior:docs/research/formal-verification/fv1c/$f" | cmp - "$here/$f"
done
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 GOFLAGS=-p=1 LEAN_NUM_THREADS=1
export GOCACHE="$out/gocache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
mkdir "$out/model" "$out/src" "$out/evidence"; e="$out/evidence"
cp "$here/"*.lean "$out/model/"
git -C "$repo" archive "$pin" | tar xf - -C "$out/src"
python3 "$here/generate-d.py" > "$e/fixtures.jsonl"
cp "$here/fv1d_bridge_test.go.in" "$out/src/compiler/fv1d_bridge_test.go"
export FV1C_FIXTURES="$e/fixtures.jsonl" FV1C_GO_ADMISSION="$e/actual.tsv" FV1C_GO_RUN="$e/go-run.tsv"
(
 cd "$out/src"
 gofmt -w compiler/fv1d_bridge_test.go
 go test -buildvcs=false -pgo=off -count=1 ./... | tee "$e/regression.log"
 go vet ./...
 go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
 { "$out/sic" run conformance/canonical/valid/FirstLight.sic; "$out/sic" runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85; } | tee "$e/cli.txt"
 FV1C_GO_ADMISSION="$e/race-actual.tsv" FV1C_GO_RUN="$e/race-run.tsv" go test -race -buildvcs=false -pgo=off -count=1 -run '^TestFV1dActualCheck$' -v ./compiler | tee "$e/race.log"
 cmp "$e/race-actual.tsv" "$e/actual.tsv"; cmp "$e/race-run.tsv" "$e/go-run.tsv"
)
(
 cd "$out/model"; export LEAN_PATH=.
 lean -o FV1a.olean FV1a.lean
 lean -o FV1bSource.olean FV1bSource.lean
 lean -o FV1bWire.olean FV1bWire.lean
 lean -o FV1c.olean FV1c.lean
 lean -o FV1d.olean FV1d.lean | tee "$e/kernel.log"
 test "$(grep -c "^'SIC.FV1d." "$e/kernel.log")" = 6
 ! grep -q sorryAx "$e/kernel.log"
 leanchecker -v FV1d
 mapfile -t decls < <(grep '^theorem ' FV1d.lean | sed -E 's/^theorem ([A-Za-z0-9_]+).*/SIC.FV1d.\1/')
 leanexport FV1d -- "${decls[@]}" > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean --run FV1dBridge.lean "$e/actual.tsv" "$e/go-run.tsv" "$e/lean-run.tsv"
 cmp "$e/go-run.tsv" "$e/lean-run.tsv"
 for k in minus omit-poll unchecked; do
 case "$k" in
 minus) sed 's/(x-y) rest/(x+y) rest/' FV1d.lean > Broken.lean ;;
 omit-poll) sed 's/| 2, _ | 3, _ => bindRun (poll (some r.source)) fun _ => pureRun xs/| 2, _ | 3, _ => pureRun xs/' FV1d.lean > Broken.lean ;;
 unchecked) sed 's/bindRun (checked cap s v) fun z => pureRun (z::xs)/pureRun (v::xs)/' FV1d.lean > Broken.lean ;;
 esac
 if lean Broken.lean > "$e/negative-$k.log" 2>&1; then echo "NEGATIVE SURVIVED $k"; exit 1; fi
 done
)
(cd "$e"; sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1D_REPRODUCTION_PASS
