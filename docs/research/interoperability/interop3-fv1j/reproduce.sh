#!/usr/bin/env bash
set -euo pipefail
umask 077
test "$#" -eq 2
P=$(cd "$(dirname "$0")";pwd)
R=$(cd "$1";pwd)
test ! -e "$2"; mkdir "$2"; W=$(cd "$2";pwd)
case "$W/" in "$R/"*) exit 2;; esac
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
export GOCACHE="${GOCACHE:-$W/cache}" GOPATH="${GOPATH:-$W/gopath}"
test "$(go env GOVERSION)" = go1.26.4
BASE=614f54126fe32f0f36cdc6933395a2702ff63637
TREE=0ba90bf28df4f0129e211b371dc56841a6611012
PRIOR=661f69044af23adbce6ae0a46e6d290f61efbc86
(cd "$P";sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$BASE^{tree}")" = "$TREE"
git -C "$R" show "$PRIOR:docs/research/formal-verification/fv1i/FV1f.lean" | cmp - "$P/FV1f.lean"
git clone --no-hardlinks --no-checkout "$R" "$W/src"
git -C "$W/src" checkout --detach "$BASE"
test "$(git -C "$W/src" rev-parse HEAD^{tree})" = "$TREE"
python3 - "$W" "$P" <<'PY'
import json,pathlib,sys
w,p=map(pathlib.Path,sys.argv[1:])
(w/'overlay.json').write_text(json.dumps({'Replace':{str(w/'src/compiler/interop3_test.go'):str(p/'witness_test.go.in')}}))
PY
RACE=0
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1;then RACE=1;fi
for study in evidence heldout; do
 D="$W/$study";mkdir "$D"
 if test "$study" = evidence; then python3 "$P/fixtures.py" > "$D/specs.jsonl"; else python3 "$P/heldout.py" > "$D/specs.jsonl"; fi
 export INTEROP3_SPECS="$D/specs.jsonl" INTEROP3_BUNDLES="$D/bundles.jsonl" INTEROP3_ROWS="$D/rows.jsonl"
 (cd "$W/src";go test -overlay "$W/overlay.json" -buildvcs=false -pgo=off -count=1 -run '^TestInterop3$' -v ./compiler) | tee "$D/witness.log"
 if test "$RACE" = 1; then
  INTEROP3_BUNDLES="$D/bundles-race.jsonl" INTEROP3_ROWS="$D/rows-race.jsonl" bash -c 'cd "$1";go test -race -overlay "$2" -buildvcs=false -pgo=off -count=1 -run "^TestInterop3$" -v ./compiler' _ "$W/src" "$W/overlay.json" | tee "$D/witness-race.log"
  cmp "$D/bundles.jsonl" "$D/bundles-race.jsonl";cmp "$D/rows.jsonl" "$D/rows-race.jsonl"
  rm "$D/bundles-race.jsonl" "$D/rows-race.jsonl"
 fi
 if test "$study" = evidence; then python3 "$P/qualify.py" "$D" | tee "$D/foreign.log"
 else python3 "$P/qualify.py" "$D" --heldout | tee "$D/foreign.log"
  python3 "$P/supplemental.py" "$D" | tee "$D/supplemental.log"
 fi
 grep -Fx INTEROP3_QUALIFICATION_PASS "$D/foreign.log"
 if test "$RACE" = 1 && test "$(go env GOHOSTARCH)" = amd64; then
  "$P/proofs.sh" "$D" "$W/$study-model" | tee "$D/proofs.log"
  cp "$W/$study-model/Certificates.lean" "$D/Certificates.lean"
 else python3 "$P/certificates.py" "$D/bundles.jsonl" "$D/Certificates.lean";fi
done
unset INTEROP3_SPECS INTEROP3_BUNDLES INTEROP3_ROWS
(cd "$W/src";SIC_RACE=$RACE bash tools/qualify-h7.sh) | tee "$W/h7.log"
grep -F "H7_AUTOMATED_PASS revision=$BASE race=$RACE" "$W/h7.log"
grep -F "H68_QUALIFICATION_PASS commit=$BASE race=$RACE" "$W/h7.log"
(cd "$W/src";go vet ./...;go build -buildvcs=false -pgo=off -o "$W/sic" ./cli;test -z "$(git status --porcelain)")
for study in evidence heldout;do
 python3 "$P/cli.py" "$W/sic" "$W/$study" > "$W/$study/cli.jsonl" 2> "$W/$study/cli.log"
 cat "$W/$study/cli.log"
done
(cd "$W";sha256sum -c "$P/evidence/DECODED.sha256")
if test "$RACE" = 0;then echo NON_LINUX_RACE_AND_LEAN_NOT_RUN;fi
echo INTEROP3_FV1J_REPRODUCTION_PASS
