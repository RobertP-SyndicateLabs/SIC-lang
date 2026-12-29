#!/usr/bin/env bash
set -euo pipefail
test "$#" -eq 4
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
leanbin=$(cd "$2" && pwd)
gobin=$(cd "$3" && pwd)
test ! -e "$4"; mkdir "$4"; out=$(cd "$4" && pwd)
case "$out/" in "$repo/"*) exit 2;; esac
(cd "$here"; sha256sum -c SHA256SUMS)
base=4d7748b59a3b36973155a69b9e769979c104ae1c
pin=f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
mkdir "$out/src" "$out/model" "$out/evidence"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
git -C "$repo" show "$pin:tools/research/cov3a/COV3A.patch" > "$out/candidate.patch"
(cd "$out/src"; git init -q; git add -f .; test "$(git write-tree)" = 081c3091acdfac0df599c51605bf41e133902e7b; git apply --index "$out/candidate.patch"; test "$(git write-tree)" = af6974531132ebf69d360a2ae5f1893f6043f4da)
cp "$here/fv1f_test.go.in" "$out/src/compiler/fv1f_test.go"
cp "$here/FV1f.lean" "$here/Bridge.lean" "$out/model/"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 LEAN_NUM_THREADS=1 GOCACHE="$out/cache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
e="$out/evidence"; export FV1F_RECORDS="$e/records.jsonl" FV1F_OUTCOMES="$e/outcomes.jsonl"
(cd "$out/src"; go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1fWitness$' -v ./compiler)
python3 "$here/check.py" "$e"
cp "$e/Specs.lean" "$out/model/"
(
 cd "$out/model"; export LEAN_PATH=.
 lean -o FV1f.olean FV1f.lean
 lean -o Specs.olean Specs.lean
 leanchecker -v FV1f
 mapfile -t decls < <(grep '^theorem ' FV1f.lean | sed -E 's/^theorem ([A-Za-z0-9_]+).*/SIC.FV1f.\1/')
 leanexport FV1f -- "${decls[@]}" > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean --run Bridge.lean "$e/model-input.tsv" "$e/lean-output.tsv"
 cmp "$e/model-input.tsv" "$e/lean-output.tsv"
 for k in swap omitted zero; do
 case "$k" in
 swap) sed 's/checkedBinaryPush cap r.source .quo x y rest/checkedBinaryPush cap r.source .quo y x rest/' FV1f.lean > Broken.lean ;;
 omitted) sed '/^def recordCall /,/^theorem expression_segment/{s/bindRun (poll (some c.call)) fun _ =>/bindRun (pureRun ()) fun _ =>/;}' FV1f.lean > Broken.lean ;;
 zero) sed 's/if (op = .quo ∨ op = .rem) ∧ y = 0 then/if False then/' FV1f.lean > Broken.lean ;;
 esac
 if lean Broken.lean > "$e/negative-$k.log" 2>&1; then exit 1; fi
 grep -q 'error:' "$e/negative-$k.log"
 echo "NEGATIVE_CAUGHT $k"
 done
)
(cd "$e"; sha256sum -c "$here/evidence/DECODED.sha256")
echo FV1F_REPRODUCTION_PASS
