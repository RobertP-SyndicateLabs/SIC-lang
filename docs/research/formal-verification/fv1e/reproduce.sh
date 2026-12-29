#!/usr/bin/env bash
# reproduce.sh REPOSITORY LEAN_BIN GO_BIN NEW_OUTPUT
set -euo pipefail
test "$#" -eq 4
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
leanbin="$(cd "$2" && pwd)"
gobin="$(cd "$3" && pwd)"
test ! -e "$4"; mkdir "$4"; out="$(cd "$4" && pwd)"
case "$out/" in "$repo/"*) exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
pin=4d7748b59a3b36973155a69b9e769979c104ae1c
test "$(git -C "$repo" rev-parse "$pin^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
prior=44e32c3c1595a5f722892b158345a1998de6e943
mkdir "$out/src" "$out/model" "$out/evidence"
git -C "$repo" archive "$pin" | tar xf - -C "$out/src"
for f in FV1a FV1bSource FV1bWire FV1c FV1d; do
 git -C "$repo" show "$prior:docs/research/formal-verification/fv1d/$f.lean" > "$out/model/$f.lean"
done
cp "$here/FV1e.lean" "$here/Bridge.lean" "$out/model/"
cp "$here/fv1e_test.go.in" "$out/src/compiler/fv1e_test.go"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 LEAN_NUM_THREADS=1 GOCACHE="$out/cache" GOPATH="$out/gopath"
export FV1E_RECORDS="$out/evidence/records.jsonl" FV1E_OUTCOMES="$out/evidence/outcomes.jsonl"
test "$(go env GOVERSION)" = go1.26.4
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
(cd "$out/src"; go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1eWitness$' -v ./compiler)
python3 "$here/check.py" "$out/evidence"
cp "$out/evidence/Specs.lean" "$out/model/"
(
 cd "$out/model"; export LEAN_PATH=.
 for f in FV1a FV1bSource FV1bWire FV1c FV1d FV1e Specs; do lean -o "$f.olean" "$f.lean"; done
 leanchecker -v FV1e
 lean --run Bridge.lean "$out/evidence/model-input.tsv" "$out/evidence/lean-output.tsv"
 cmp "$out/evidence/model-input.tsv" "$out/evidence/lean-output.tsv"
 for m in reversed omitted; do
  case "$m" in
    reversed) sed 's/recordReturn cap x y c.childReturn/recordReturn cap y x c.childReturn/' FV1e.lean > Broken.lean ;;
    omitted) sed '/^def recordCall /,/^theorem expression_segment/{s/bindRun (poll (some c.call)) fun _ =>/bindRun (pureRun ()) fun _ =>/;}' FV1e.lean > Broken.lean ;;
  esac
  if lean Broken.lean > "$out/evidence/negative-$m.log" 2>&1; then exit 1; fi
  grep -q 'error:' "$out/evidence/negative-$m.log"
 done
)
(cd "$out/evidence"; sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1E_REPRODUCTION_PASS
