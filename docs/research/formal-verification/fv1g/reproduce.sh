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
base=b7e080f0e00a842ed3f044d5045fb80a47498fb8
test "$(git -C "$repo" rev-parse "$base^{tree}")" = bacfb164c2b359230796e18a3aff9630d65ecaa2
mkdir "$out/src" "$out/model" "$out/evidence"
git -C "$repo" archive "$base" | tar xf - -C "$out/src"
(cd "$out/src"; git init -q; git add -f .; test "$(git write-tree)" = bacfb164c2b359230796e18a3aff9630d65ecaa2)
cp "$here/fv1g_test.go.in" "$out/src/compiler/fv1g_test.go"
cp "$here/FV1f.lean" "$here/FV1g.lean" "$here/Bridge.lean" "$out/model/"
export PATH="$leanbin:$gobin:$PATH" GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 LEAN_NUM_THREADS=1 GOCACHE="$out/cache" GOPATH="$out/gopath"
test "$(go env GOVERSION)" = go1.26.4
lean --version | grep -F 'version 4.37.0, x86_64-unknown-linux-gnu, commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d'
e="$out/evidence"; export FV1G_RECORDS="$e/records.jsonl" FV1G_OUTCOMES="$e/outcomes.jsonl"
(cd "$out/src"; go test -buildvcs=false -pgo=off -count=1 -run '^TestFV1gWitness$' -v ./compiler)
python3 "$here/check.py" "$e"
cp "$e/Specs.lean" "$out/model/"
(
 cd "$out/model"; export LEAN_PATH=.
 lean -o FV1f.olean FV1f.lean
 lean -o FV1g.olean FV1g.lean
 lean -o Specs.olean Specs.lean
 leanchecker -v FV1g
 leanexport FV1g -- SIC.FV1g.body_correspondence SIC.FV1g.invocation_correspondence SIC.FV1g.failed_child_no_tail > "$e/export.ndjson"
 lean4lean --import "$e/export.ndjson"
 lean --run Bridge.lean "$e/model-input.tsv" "$e/lean-output.tsv"
 cmp "$e/model-input.tsv" "$e/lean-output.tsv"
 for k in post capture swap; do
 case "$k" in
 post) sed '/^def recordBody /,/^theorem body_correspondence/{s/bindRun (poll (some s)) fun _ =>/bindRun (pureRun ()) fun _ =>/;}' FV1g.lean > Broken.lean;;
 capture) sed '/^def recordBody /,/^theorem body_correspondence/{s/recordBody cap a v tail/recordBody cap a b tail/;}' FV1g.lean > Broken.lean;;
 swap) sed '/^def recordBody /,/^theorem body_correspondence/{s/recordBody cap l r child/recordBody cap r l child/;}' FV1g.lean > Broken.lean;;
 esac
 if lean Broken.lean > "$e/negative-$k.log" 2>&1; then exit 1; fi
 grep -q 'error:' "$e/negative-$k.log"
 done
)
if test -f "$here/evidence/DECODED.sha256"; then (cd "$e";sha256sum -c "$here/evidence/DECODED.sha256");else echo 'NO_FROZEN_EVIDENCE_HASHES';exit 2;fi
echo FV1G_REPRODUCTION_PASS
