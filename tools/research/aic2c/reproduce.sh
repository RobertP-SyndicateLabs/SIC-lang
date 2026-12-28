#!/usr/bin/env bash
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(realpath "$1")"; go="$(realpath "$2")"; spec="$(realpath "$3")"; deps="$(realpath "$4")"; out="$(realpath -m "$5")"
test ! -e "$out"
test "$(git -C "$repo" rev-parse 5799f03faa4d7e4491b0a76b1af3b824d3070f25^{tree})" = a8d0c3141fdcef23e1568e30e0c44c27472c588a
test "$(git -C "$spec" rev-parse HEAD)" = 83021e2be457a9b6679148719c1f6074f0ad975e
test "$(git -C "$spec" status --porcelain)" = ''
test "$("$go" env GOVERSION)" = go1.26.4
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOCACHE="$out/cache" PYTHONPATH="$deps:$spec/skills-ref/src"
mkdir -p "$out/src" "$out/aic"
git -C "$repo" archive 5799f03faa4d7e4491b0a76b1af3b824d3070f25 | tar -xf - -C "$out/src"
python3 "$here/verify-baseline.py" "$repo" "$out/src"
git -C "$repo" archive a1adec02c86fb7fe3d9723e441f98ab58bb7fcd7 tools/research/aic1b | tar -xf - -C "$out/aic"
aic="$out/aic/tools/research/aic1b"
(cd "$aic"; sha256sum -c SHA256SUMS >/dev/null)
cd "$out/src"
"$go" build -buildvcs=false -pgo=off -o "$out/sic" ./cli
"$go" test -pgo=off -count=1 ./... > "$out/regression.log"
"$go" vet ./... > "$out/vet.log"
mkdir -p tools/research/aic1prototype
cp "$aic/prototype/main.go.in" tools/research/aic1prototype/main.go
cp "$aic/prototype/capabilities.json" tools/research/aic1prototype/
"$go" build -buildvcs=false -pgo=off -o "$out/aic-check" ./tools/research/aic1prototype
python3 "$here/qualify.py" "$out/src" "$out/sic" "$out/aic-check" | tee "$out/qualification.log"
cmp "$out/qualification.log" "$here/evidence/qualification.log"
python3 "$here/verify-baseline.py" "$repo" "$out/src"
echo AIC2C_REPRODUCTION_PASS
