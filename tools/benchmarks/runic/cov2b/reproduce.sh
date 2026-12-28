#!/usr/bin/env bash
# COV.2b: isolated, test-only numeric call representations.
set -Eeuo pipefail
test "$#" = 2 || { echo "usage: bash reproduce.sh SOURCE_REPO NEW_OUTPUT_DIR" >&2; exit 64; }
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo=$(git -C "$1" rev-parse --show-toplevel)
base=5799f03faa4d7e4491b0a76b1af3b824d3070f25
base_tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a
old=434769d2b242c17d0a38646eadae9dc8a4c79942
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$base_tree"
(cd "$here"; sha256sum -c SHA256SUMS)
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2
unset GOFLAGS
test "$(go env GOVERSION)" = go1.26.4
test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
out=$(python3 - "$2" "$repo" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]).resolve();r=pathlib.Path(sys.argv[2]).resolve()
if p.exists() or p==r or r in p.parents: raise SystemExit("new output outside source required")
print(p)
PY
)
umask 077
mkdir -p "$out/work" "$out/results"
git -C "$repo" archive "$base" | tar -xf - -C "$out/work"
for name in cov2_representation_test.go cov2_semantics_test.go cov2b_qualification_test.go cov2b_records_test.go cov2b_source_test.go; do
 test ! -e "$out/work/compiler/$name"
 cp "$here/overlay/$name.in" "$out/work/compiler/$name"
done
for name in cov2_representation_test.go cov2_semantics_test.go; do
 git -C "$repo" show "$old:tools/benchmarks/runic/cov2/overlay/$name.in" | cmp - "$here/overlay/$name.in"
done
python3 - "$repo" "$base" "$out/work" <<'PY'
import pathlib,sys,subprocess,hashlib
repo,base,work=sys.argv[1:];r=pathlib.Path(work);seen=set()
for row in subprocess.check_output(["git","-C",repo,"ls-tree","-rz",base]).split(b"\0"):
 if not row:continue
 hdr,name=row.split(b"\t",1);mode,typ,sha=hdr.split();assert typ==b"blob"
 path=name.decode();b=(r/path).read_bytes();assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()==sha.decode(),path
 seen.add(path)
files={p.relative_to(r).as_posix() for p in r.rglob("*") if p.is_file()}
assert files-seen=={"compiler/"+n for n in ("cov2_representation_test.go","cov2_semantics_test.go","cov2b_qualification_test.go","cov2b_records_test.go","cov2b_source_test.go")}
print("COV2B_BASELINE_FILES_AUTHENTICATED",len(seen),"test_only_additions=5")
PY
cd "$out/work"
git init -q
git add -f -- .
test "$(git write-tree)" = "$(cat "$here/evidence/candidate-tree.txt")"
echo "COV2B_CANDIDATE_TREE_REPRODUCED $(git write-tree)"
export SIC_COV2_EVIDENCE="$out/results"
go test -buildvcs=false -pgo=off -count=1 -timeout=3m -run '^TestCOV2' -v ./compiler | tee "$out/results/focused.txt"
for f in prefixes argument-prefixes generated executable-generated executable-prefixes; do
 gzip -dc "$here/evidence/$f.jsonl.gz" | cmp "$out/results/$f.jsonl" -
done
for f in prefixes argument-prefixes generated; do
 git -C "$repo" show "$old:tools/benchmarks/runic/cov2/evidence/$f.jsonl.gz" | gzip -dc | cmp "$out/results/$f.jsonl" -
done
echo COV2B_ALL_FIVE_DETERMINISTIC_STREAMS_MATCH
go test -buildvcs=false -pgo=off -count=1 ./... | tee "$out/results/full.txt"
go vet -buildvcs=false ./... | tee "$out/results/vet.txt"
echo VET_PASS | tee -a "$out/results/vet.txt"
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
echo BUILD_PASS | tee "$out/results/build.txt"
cp "$here/evidence/parent.sic" "$out/results/parent.sic"
(cd "$out/results"; "$out/sic" run parent.sic > canonical-cli.txt; test "$(cat canonical-cli.txt)" = 28)
set +e
(cd "$out/results"; "$out/sic" runic parent.sic Parent 5 > preview-out.txt 2> preview-err.txt)
status=$?
set -e
test "$status" -eq 1
test ! -s "$out/results/preview-out.txt"
cmp "$out/results/preview-err.txt" "$here/evidence/preview-err.txt"
echo "canonical=28; explicit Runic status=1, stdout=0 bytes, exact historical refusal"
go test -race -buildvcs=false -pgo=off -count=1 -timeout=3m -run '^TestCOV2' ./compiler | tee "$out/results/race.txt"
echo COV2B_LINUX_RECORD_REPRESENTATION_ONLY_PASS | tee "$out/results/final-marker.txt"
