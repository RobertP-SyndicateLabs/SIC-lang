#!/usr/bin/env bash
# COV.2a structural call-graph qualification: test-only, no activation.
set -Eeuo pipefail
test "$#" = 2 || { echo "usage: bash reproduce.sh SOURCE_REPO NEW_OUTPUT_DIR" >&2; exit 64; }
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo=$(git -C "$1" rev-parse --show-toplevel)
base=30230221b2756b8c6f06f5acd48bf062596802d5
tree=2f9f266fabee4aeafc204e3889376724c6423269
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$tree"
(cd "$here"; sha256sum -c SHA256SUMS)
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOMAXPROCS=2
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
for name in cov2_representation_test.go cov2_semantics_test.go; do
 cp "$here/overlay/$name.in" "$out/work/compiler/$name"
done
# No tracked baseline files changed. Compare each against the authoritative
# Git blob from the pinned source, including unchanged (non-Go) files.
python3 - "$repo" "$base" "$out/work" <<'PY'
import pathlib,sys,subprocess,hashlib
repo,base,work=sys.argv[1:];r=pathlib.Path(work);seen=set()
data=subprocess.check_output(["git","-C",repo,"ls-tree","-rz",base])
for row in data.split(b"\0"):
 if not row:continue
 hdr,name=row.split(b"\t",1);mode,typ,sha=hdr.split()
 assert typ==b"blob"
 path=name.decode();b=(r/path).read_bytes()
 assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()==sha.decode(),path
 seen.add(path)
files={p.relative_to(r).as_posix() for p in r.rglob("*") if p.is_file()}
assert files-seen=={"compiler/cov2_representation_test.go","compiler/cov2_semantics_test.go"}
print("COV2_BASELINE_FILES_AUTHENTICATED",len(seen),"test_only_additions=2")
PY
cd "$out/work"
export GOCACHE="$out/cache" GOFLAGS=-p=1
SIC_COV2_EVIDENCE="$out/results" go test -buildvcs=false -pgo=off -count=1 -timeout=3m -run '^TestCOV2' -v ./compiler | tee "$out/results/focused.txt"
for f in prefixes argument-prefixes generated; do
 gzip -dc "$here/evidence/$f.jsonl.gz" | cmp "$out/results/$f.jsonl" -
done
go test -buildvcs=false -pgo=off -count=1 ./... | tee "$out/results/full.txt"
go vet -buildvcs=false ./... | tee "$out/results/vet.txt"
go build -buildvcs=false -pgo=off -o "$out/sic" ./cli
cp "$here/evidence/parent.sic" "$out/results/parent.sic"
(cd "$out/results"; "$out/sic" run parent.sic > canonical-cli.txt; test "$(cat canonical-cli.txt)" = 28)
set +e
(cd "$out/results"; "$out/sic" runic parent.sic Parent 5 > preview-out.txt 2> preview-err.txt)
status=$?
set -e
test "$status" -ne 0
test ! -s "$out/results/preview-out.txt"
cmp "$out/results/preview-err.txt" "$here/evidence/preview-err.txt"
go test -race -buildvcs=false -pgo=off -count=1 -timeout=3m -run '^TestCOV2' ./compiler | tee "$out/results/race.txt"
echo COV2_LINUX_REPRESENTATION_AND_CANONICAL_WITNESS_PASS | tee "$out/results/marker.txt"
