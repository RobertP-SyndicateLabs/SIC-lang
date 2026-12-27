#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)";mkdir -p "$2";w="$(cd "$2" && pwd)"
parent="$(mktemp -d "$w/../r4c7-prior.XXXXXXXX")";trap 'rm -rf "$parent"' EXIT
git -C "$repo" archive 50216e56a589b23ef85a651471781a3d512737cf tools/benchmarks/runic/r4c6 | tar -xf - -C "$parent"
git -C "$repo" archive a9d299cd33fa050d9916a9ea5e04ec93299c4175 tools/benchmarks/runic/r4c5 | tar -xf - -C "$parent"
git -C "$repo" archive 5f8ac0350dc000e0e49c982abc4118a8469951d2 tools/benchmarks/runic/r4c4 | tar -xf - -C "$parent"
git -C "$repo" archive 0f4971643805caa2a686eb032a1a1c70df77afcc tools/benchmarks/runic/r4c2 | tar -xf - -C "$parent"
git -C "$repo" archive 3aea7c3b7302ee37345fd9366bcda3e24024c9f5 tools/benchmarks/runic/r3c2 | tar -xf - -C "$parent"
git -C "$repo" archive 3587268746a07ce6a481b511980490dcb7b20348 tools/benchmarks/runic/r3c1a | tar -xf - -C "$parent"
prior="$parent/tools/benchmarks/runic"
for name in r4c6 r4c5 r4c4 r4c2 r3c2 r3c1a;do (cd "$prior/$name";sha256sum -c SHA256SUMS >/dev/null);done
bash "$prior/r4c6/setup.sh" "$repo" "$w"
python3 "$here/overlay.py" "$w/work" "$prior"
(cd "$w/work";gofmt -w compiler/r4c5*.go compiler/r4c7*.go)
cmp "$w/work/compiler/r4c5_admit_test.go" "$prior/r4c5/admission-generated.go.txt"
cmp "$w/work/compiler/r4c2_direct.go" "$prior/r4c2/direct.go.txt"
cmp "$w/work/compiler/r4c4_evaluator.go" "$prior/r4c4/evaluate.go.txt"
cmp "$w/work/compiler/r4c6_evaluator.go" "$prior/r4c6/fallback.go.txt"
for f in admit records tags;do if [[ -f "$here/$f-generated.go.txt" ]];then cmp "$here/$f-generated.go.txt" "$w/work/compiler/r4c7_${f}_test.go";fi;done
