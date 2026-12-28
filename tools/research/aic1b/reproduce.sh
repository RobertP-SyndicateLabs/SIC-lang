#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -ne 2 ]; then echo 'usage: bash reproduce.sh /path/to/git-repo /new/output-directory' >&2; exit 2; fi
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
mkdir "$2"
out="$(cd "$2" && pwd)"
repo_pin=5799f03faa4d7e4491b0a76b1af3b824d3070f25
tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOPROXY=off GOSUMDB=off
unset GOFLAGS
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(git -C "$repo" rev-parse "$repo_pin^{tree}")" = "$tree"
old=30230221b2756b8c6f06f5acd48bf062596802d5
publication=bb6e4fdc11b0abb1c700208544fb4efa44720302
test "$(git -C "$repo" rev-parse "$old^{tree}")" = 2f9f266fabee4aeafc204e3889376724c6423269
git -C "$repo" show "$publication:tools/research/aic1/evidence/process-rows.jsonl.gz" | cmp - "$here/evidence/aic1-prior-process-rows.jsonl.gz"
# The prior executable implementation changes only identity constants;
# this checks the whole source byte-for-byte after rebinding.
git -C "$repo" show "$publication:tools/research/aic1/prototype/main.go.in" |
 sed "s/$old/$repo_pin/g;s/2f9f266fabee4aeafc204e3889376724c6423269/$tree/g" |
 cmp - "$here/prototype/main.go.in"
git -C "$repo" diff --name-status "$old" "$repo_pin" | cmp - "$here/evidence/baseline-diff.tsv"
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out/work" "$out/evidence"
git -C "$repo" archive "$repo_pin" | tar -xf - -C "$out/work"
# Confirm every extracted baseline tracked blob against pinned Git SHA1.
python3 - "$repo" "$repo_pin" "$out/work" <<'PY'
import hashlib,pathlib,subprocess,sys
repo,pin,w=sys.argv[1:];w=pathlib.Path(w)
ls=subprocess.check_output(["git","-C",repo,"ls-tree","-rz",pin])
n=0
for entry in ls.split(b"\0"):
    if not entry:continue
    meta,name=entry.split(b"\t",1);mode,kind,digest=meta.split()
    assert kind==b"blob" and mode in (b"100644",b"100755")
    data=(w/name.decode()).read_bytes()
    actual=hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest().encode()
    assert actual==digest
    n+=1
assert n == 550
print("AIC1B_PINNED_SOURCE_BLOBS",n)
PY
mkdir -p "$out/work/tools/research/aic1prototype"
cp "$here/prototype/main.go.in" "$out/work/tools/research/aic1prototype/main.go"
cp "$here/prototype/main_test.go.in" "$out/work/tools/research/aic1prototype/main_test.go"
cp "$here/prototype/capabilities.json" "$out/work/tools/research/aic1prototype/"
cd "$out/work"
go list -buildvcs=false -deps ./tools/research/aic1prototype | grep '^github.com/RobertP-SyndicateLabs/SIC-lang/' > "$out/evidence/dependencies.log"
cmp "$out/evidence/dependencies.log" "$here/evidence/dependencies.log"
go build -pgo=off -buildvcs=false -o "$out/aic-check" ./tools/research/aic1prototype
go build -pgo=off -buildvcs=false -o "$out/sic" ./cli
go test -pgo=off -buildvcs=false -count=1 -v ./tools/research/aic1prototype | tee "$out/evidence/direct-check.log"
python3 "$here/qualify.py" "$out/aic-check" "$out/sic" "$out/work" "$out/evidence" | tee "$out/evidence/process.log"
gzip -dc "$here/evidence/process-rows.jsonl.gz" | cmp - "$out/evidence/process-rows.jsonl"
echo AIC1B_EXACT_PROCESS_EVIDENCE_REPRODUCED
python3 "$here/compare-prior.py" "$here/evidence/aic1-prior-process-rows.jsonl.gz" "$out/evidence/process-rows.jsonl" | tee "$out/evidence/historical-replay.log"
# Optional independent shape validation; no dependency installation.
if python3 -c 'import jsonschema' 2>/dev/null; then
 python3 "$here/validate-schemas.py" "$out/evidence/process-rows.jsonl" | tee "$out/evidence/schema-validation.log"
else
 echo AIC1B_OPTIONAL_SCHEMA_VALIDATOR_UNAVAILABLE
fi
python3 "$here/example-client.py" "$out/aic-check" "$out/work/conformance/canonical/valid/FirstLight.sic" | tee "$out/evidence/example-client.json"
cmp "$out/evidence/example-client.json" "$here/evidence/example-client.json"
go test -pgo=off -buildvcs=false -count=1 ./... | tee "$out/evidence/full-regression.log"
go vet ./...
echo AIC1B_VET_PASS | tee "$out/evidence/vet.log"
go test -race -pgo=off -buildvcs=false -count=1 -v ./tools/research/aic1prototype | tee "$out/evidence/focused-race.log"
# Verify the original baseline's 550 blobs are still identical after
# tool addition, builds and qualification; all authorizations remain separate.
python3 - "$repo" "$repo_pin" "$out/work" <<'EOF_BLOBS'
import hashlib,pathlib,subprocess,sys
repo,pin,w=sys.argv[1:];w=pathlib.Path(w)
rows=subprocess.check_output(["git","-C",repo,"ls-tree","-rz",pin])
names=set()
for entry in rows.split(b"\0"):
    if not entry:continue
    meta,name=entry.split(b"\t",1)
    data=(w/name.decode()).read_bytes()
    assert hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest().encode()==meta.split()[2]
    names.add(name.decode())
actual={str(p.relative_to(w)) for p in w.rglob("*") if p.is_file() and not p.is_symlink()}
assert actual-names=={"tools/research/aic1prototype/main.go","tools/research/aic1prototype/main_test.go","tools/research/aic1prototype/capabilities.json"},actual-names
assert len(names)==550 and not names-actual
print("AIC1B_BASELINE_550_UNCHANGED_THREE_RESEARCH_ADDITIONS")
EOF_BLOBS
echo "AIC1B_ISOLATED_REPRODUCTION_PASS linux/amd64"
