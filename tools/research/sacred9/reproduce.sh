#!/usr/bin/env bash
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOMAXPROCS=2 PYTHONDONTWRITEBYTECODE=1
P="$(cd "$(dirname "$0")";pwd)"
R="$(cd "$1";pwd)"
test ! -e "$2";mkdir "$2";W="$(cd "$2";pwd)"
PUB=c57120c9c5b59e10d9263ff07fd4a3747aaa78bb
BASE=5e346d7125f367e3ea2890ce1bf01167160fb0c1
COMB=1219ab135e218d38c89d2ed1af4ebe0a98c3bf57
CT=b64d9d16487605540f2cf6ecbf97bcee15797261
test "$(go env GOVERSION)" = go1.26.4
(cd "$P";sha256sum -c SHA256SUMS)
test "$(git -C "$R" rev-parse "$PUB^{tree}")" = 33f74b785416223568376951ad2e3af3be1f268d
mkdir "$W/prior"
git -C "$R" archive "$PUB" tools/research/combined9 | tar -x -C "$W/prior"
C="$W/prior/tools/research/combined9"
(cd "$C";sha256sum -c SHA256SUMS)
git clone --no-hardlinks --no-checkout "$R" "$W/work"
cd "$W/work";git checkout --detach "$BASE"
git apply --index "$C/prebind.patch"
test "$(git write-tree)" = "$(sed -n '2p' "$C/prebind.txt")"
PRE=$(head -1 "$C/prebind.txt")
test "$(git hash-object -w -t commit "$C/prebind.commit")" = "$PRE"
git reset --hard "$PRE"
git apply --index "$C/binding.patch"
test "$(git write-tree)" = "$CT"
test "$(git hash-object -w -t commit "$C/candidate.commit")" = "$COMB"
git reset --hard "$COMB"
git clone --shared --no-checkout "$W/work" "$W/base"
git -C "$W/base" checkout --detach "$COMB"
git apply --index "$P/SACRED9.patch"
test "$(git write-tree)" = "$(cat "$P/candidate-tree.txt")"
python3 - "$W" <<'PY'
import pathlib,json,sys
w=pathlib.Path(sys.argv[1])
(w/'base-overlay.json').write_text(json.dumps({'Replace':{str(w/'base/compiler/grammar9_research_test.go'):str(w/'work/compiler/grammar9_research_test.go')}}))
PY
(cd "$W/base";go test -count=1 -v -overlay "$W/base-overlay.json" -run '^(TestGrammar9Names|TestGrammar9SacredExtraction)$' ./compiler) | tee "$W/base-names.log"
go test -count=1 -v -run '^(TestGrammar9|TestCombinedCapability)' ./compiler | tee "$W/focused.log"
grep -q 'GRAMMAR9_PARITY pairs=49 prefixes=886' "$W/focused.log"
grep -q 'GRAMMAR9_PROTECTED 32 refusals' "$W/focused.log"
grep -q "SACRED_BOUNDARIES 20" "$W/focused.log"
grep -q "SACRED_PROVENANCE 8 protected, 1 stale refused" "$W/focused.log"
grep -q "SACRED_EXTRACT_DRAW_SHED 6" "$W/base-names.log"
go vet ./...
go test -count=1 ./canonical ./compiler | tee "$W/regression.log"
if test "$(go env GOHOSTOS)" = linux && test "$(go env CGO_ENABLED)" = 1; then
  go test -race -count=1 -v -run '^(TestGrammar9|TestCombinedCapability)' ./compiler | tee "$W/race.log"
else
  echo NON_LINUX_FOCUSED_RACE_NOT_RUN
fi
test "$(git write-tree)" = "$(cat "$P/candidate-tree.txt")"
test "$(git -C "$W/base" rev-parse HEAD^{tree})" = "$CT"
echo SACRED9_REPRODUCTION_PASS
