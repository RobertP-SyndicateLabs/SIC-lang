#!/usr/bin/env bash
# Usage: reproduce.sh /path/to/clone-containing-main /path/to/new-results
set -euo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$1" && pwd)"
out="$2"
base=f9963d434850457e7fa5917676a0bee28cb27471
base_tree=061be9dad4c4bc05a8d6c5d84186b3197f8ff57e
test "$(go env GOVERSION)" = go1.26.4
test "$(git -C "$repo" rev-parse "$base^{tree}")" = "$base_tree"
(cd "$here" && sha256sum -c SHA256SUMS)
test ! -e "$out"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
git clone --quiet --no-hardlinks --no-checkout "$repo" "$out/work"
cd "$out/work"
git checkout --detach "$base"
git apply --index "$here/AIC1C.patch"
test "$(git write-tree)" = "$(cat "$here/candidate-tree.txt")"
git diff --cached --name-only | diff - "$here/CHANGED_PATHS"
git -c user.name=Qualification -c user.email=qualification@invalid commit --quiet -m "AIC.1c disposable exact candidate"
test "$(git rev-parse HEAD^{tree})" = "$(cat "$here/candidate-tree.txt")"
export GOPATH="$out/gopath" GOCACHE="$out/gocache"
go version
python3 "$here/refresh_manifest.py" "$PWD" | tee "$out/manifest-maintenance.log"
go test -v -count=1 ./internal/aic | tee "$out/direct-check.log"
go list -deps ./internal/aic > "$out/dependencies.log"
! grep -Fx 'github.com/RobertP-SyndicateLabs/SIC-lang/compiler' "$out/dependencies.log"
go build -pgo=off -o "$out/sic" ./cli
python3 "$here/route-smoke.py" "$out/sic" "$PWD" | tee "$out/route-smoke.log"
python3 "$here/qualify.py" "$out/sic" "$PWD" "$out" | tee "$out/process.log"
python3 "$here/validate-schemas.py" "$out/process-rows.jsonl" "$PWD" | tee "$out/schema-validation.log"
python3 "$here/replay_prior.py" "$here/evidence/historical-process-rows.jsonl.gz" "$out/process-rows.jsonl" | tee "$out/historical-replay.log"
python3 "$here/negative.py" "$PWD" "$out" | tee "$out/negative.log"
gzip -dc "$here/evidence/process-rows.jsonl.gz" | cmp - "$out/process-rows.jsonl"
go test -count=1 ./... | tee "$out/full-regression.log"
go vet ./... > "$out/vet.log" 2>&1
printf 'GO_VET_PASS\n'
if [[ "$(go env GOHOSTOS)" = linux ]]; then
    go test -race -count=1 ./internal/aic | tee "$out/focused-race.log"
else
    printf 'NON_LINUX_RACE_NOT_RUN\n'
fi
test -z "$(git status --porcelain)"
echo AIC1C_REPRODUCTION_PASS
