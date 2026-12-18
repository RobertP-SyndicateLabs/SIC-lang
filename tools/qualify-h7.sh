#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")/.."
export GOFLAGS='' GOWORK=off
rev=$(git rev-parse HEAD)
git log -1 --format='H7 commit=%H tree=%T'
go version
go env GOOS GOARCH CGO_ENABLED
python3 --version
test -z "$(git status --porcelain)"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git ls-files -z -- '*.go' | xargs -0 gofmt -l > "$tmp/format"
if test -s "$tmp/format"; then
    echo H7_FORMAT_DRIFT
    cat "$tmp/format"
fi
go test -count=1 -run '^$' ./...
go build -o "$tmp/sic" ./cli
python3 tools/h71_differential.py "$tmp/sic"
python3 tools/h7_signal.py "$tmp/sic"
python3 - <<'PY'
import json, subprocess
names = """TestH7QueuedPublication TestH6CostManuscripts TestH6DomainManuscriptContract
TestH6CompatibilityCancellation TestH6EffectsHostBoundary TestH6EffectsAltarOwnership
TestCanonicalAltarActivationProduction TestCanonicalAltarActivationCancellation
TestCanonicalRouteExecutionCancellation TestMetadataResourceContinuationPublication
TestMetadataMigrationGroupFailureNaturalConcurrent TestMetadataMigrationGenerationResourceComposition
TestMetadataChoirPublicationAtomicContinuation TestMetadataAltarAssociatedHTTPDelivery""".split()
for cpu in (1, 4):
    cmd = ["go","test","-json","-count=1","-timeout=5m",f"-cpu={cpu}",
           "-run","^("+"|".join(names)+")$","./compiler"]
    run = subprocess.run(cmd, stdout=subprocess.PIPE, text=True)
    events = [json.loads(line) for line in run.stdout.splitlines()]
    passed = {e.get("Test") for e in events if e["Action"] == "pass"}
    missing = sorted(set(names)-passed)
    if run.returncode or missing or any(e["Action"]=="skip" for e in events):
        print("".join(e.get("Output","") for e in events)[-4000:])
        raise SystemExit(f"H7 incomplete cpu={cpu} missing={missing}")
    print(f"H7_INTEGRATED_PASS cpu={cpu} tests={len(names)}")
PY
bash tools/qualify-h6.sh
test ! -s "$tmp/format"
test "$(git rev-parse HEAD)" = "$rev"
test -z "$(git status --porcelain)"
echo "H7_AUTOMATED_PASS revision=$rev race=${SIC_RACE:-0} review=pending"
