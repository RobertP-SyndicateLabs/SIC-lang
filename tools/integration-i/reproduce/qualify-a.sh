#!/usr/bin/env bash
# Usage: qualify.sh repo work linux|fold. External script, no tracked source edits.
set -euo pipefail
repo="$(cd "$1" && pwd)"; mkdir -p "$2"; w="$(cd "$2" && pwd)"; mode="${3:-linux}"
base=258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e
source=ef70e8da56827e913befd8228362f090f64dc88d
candidate=dfb99ecd3c046931f5083b6b81a838176f290dc0
[[ "$(git -C "$repo" rev-parse "$base^{tree}")" == 76f83d1434b0755f1ed0cfccfd9c76f417cb41ed ]]
[[ "$(git -C "$repo" rev-parse "$source^{tree}")" == b212c327553c8b877734de411fd02b5c46175e29 ]]
[[ "$(git -C "$repo" rev-parse "$candidate^{tree}")" == 042c67b335d4dc34191307c89abf3ef74e55f604 ]]
[[ "$(git -C "$repo" rev-parse "$candidate^")" == "$base" ]]
git -C "$repo" diff --exit-code "$source" "$candidate" -- canonical compiler docs/language-design/H60_DIAGNOSTIC_REGISTRY.json docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json
git -C "$repo" diff --exit-code "$base" "$candidate" -- . ':!canonical' ':!compiler' ':!docs/language-design/H60_DIAGNOSTIC_REGISTRY.json' ':!docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json'
export GOTOOLCHAIN=local GOWORK=off GOMAXPROCS=4
unset GOFLAGS SIC_DOT_GUARD_PLAN SIC_DOT_PRIVATE_READS SIC_DOT_EXPR_MASK SIC_DOT_COMPOUND SIC_DOT_WRITE_MODE
test "$(go env GOVERSION)" = go1.26.4
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)";target="$(go env GOOS)/$(go env GOARCH)"
case "$mode" in linux) test "$host" = linux/amd64;test "$target" = linux/amd64;; fold) test "$host" = android/arm64;test "$target" = android/arm64;test "$(uname -m)" = aarch64;; *) exit 2;; esac
{
 date -u; uname -a; go version; printf 'host=%s target=%s CGO=%s mode=%s\n' "$host" "$target" "$(go env CGO_ENABLED)" "$mode"
 printf 'base=%s source=%s candidate=%s\n' "$base" "$source" "$candidate"
} | tee "$w/host.txt"
for lane in baseline candidate; do
 mkdir "$w/$lane"; ref="$base"; [[ "$lane" != candidate ]] || ref="$candidate"
 git -C "$repo" archive "$ref" | tar -x -C "$w/$lane"
 (cd "$w/$lane"; go build -pgo=off -buildvcs=false -o "$w/$lane-cli" ./cli
 go test -pgo=off -c -buildvcs=false -o "$w/$lane-canonical.test" ./canonical
 go test -pgo=off -c -buildvcs=false -o "$w/$lane-compiler.test" ./compiler)
done
# This archive is used solely for historical fixture/oracle generation.
# No code or overlay from it is built or injected into either lane.
mkdir "$w/oracle"
git -C "$repo" archive "$source" tools/benchmarks/dot/evidence | tar -x -C "$w/oracle"
o="$w/oracle/tools/benchmarks/dot/evidence"
python3 -B -O "$o/2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
python3 - "$w" <<'PY' | tee "$w/policy-parity.txt"
import json,subprocess,sys,pathlib,os
w=pathlib.Path(sys.argv[1]);specimens=json.loads((w/"fixtures.json").read_text())
assert [f["Limit"] for f in specimens]==[0,17,128,256,511,512]
(w/"policies").mkdir()
for f in specimens:
 path=w/"policies"/f'{f["Limit"]}.sic';path.write_text(f["Source"])
 observed=[]
 for lane in ("baseline","candidate"):
  p=subprocess.run([str(w/f"{lane}-cli"),"run",str(path)],stdin=subprocess.DEVNULL,capture_output=True,timeout=40)
  ok=f["Status"]=="ok"
  assert p.stdout==f["Output"].encode()
  assert (p.returncode==0 and not p.stderr) if ok else (p.returncode==1 and b"C1-R008" in p.stderr and f["Status"].encode() in p.stderr)
  observed.append((p.returncode,p.stdout,p.stderr))
 assert observed[0]==observed[1]
 print("I_A_POLICY_PARITY",f["Limit"],f["Status"])
PY
python3 -B -O "$o/2026-12-19-h8b-runtime/compare_runtime.py" --gate-h "$w/baseline-cli" --candidate "$w/candidate-cli" --qualify-only | tee "$w/cli-fixtures.txt"
(
 cd "$w/candidate"
 go test -pgo=off -count=1 ./...
 go vet ./...
 python3 -B -O tools/h71_differential.py "$w/candidate-cli"
 python3 -B -O tools/h7_signal.py "$w/candidate-cli"
) 2>&1 | tee "$w/candidate-qualification.txt"
if [[ "$mode" == linux ]]; then
 (cd "$w/candidate";go test -pgo=off -race -count=1 ./...) 2>&1 | tee "$w/candidate-race.txt"
else
 echo "Android race detection not run" | tee "$w/candidate-race.txt"
fi
(cd "$w/baseline";go test -pgo=off -count=1 ./...) 2>&1 | tee "$w/baseline-qualification.txt"
sha256sum "$w"/*-cli "$w"/*.test > "$w/binary-hashes.txt"
echo "I_A_${mode}_CORRECTNESS_PASS"
