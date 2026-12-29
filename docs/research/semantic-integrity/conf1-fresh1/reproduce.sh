#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$1" && pwd)
out="$2"
base=4d7748b59a3b36973155a69b9e769979c104ae1c
test "$(git -C "$repo" rev-parse "$base^{tree}")" = 081c3091acdfac0df599c51605bf41e133902e7b
test "$(go env GOVERSION)" = go1.26.4
(cd "$here"; sha256sum -c SHA256SUMS)
mkdir "$out"; out=$(cd "$out" && pwd)
mkdir "$out/src"
git -C "$repo" archive "$base" | tar -xf - -C "$out/src"
cp "$here/semantic_witness_test.go" "$out/src/compiler/"
export GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOENV=off
export GOCACHE="$out/cache" GOPATH="$out/gopath"
go version
(cd "$out/src"; go test ./compiler -run '^(TestSemanticDesignProtectedResourceWitness|TestMetadataLiveObservationNaturalLegacyRejection|TestMetadataMigrationGenerationResourceComposition|TestMetadataObservationGenerationNoRetroactiveRenewal|TestMetadataObservationGenerationPersistentFailures|TestMetadataObservationGenerationCancellation|TestMetadataObservationGenerationOverflow|TestMetadataGenerationAcquisitionConcurrentReplacement|TestCanonicalResourceBound.*)$' -count=1 -v) | tee "$out/go.log"
grep -o 'SEMANTIC_WITNESS .*' "$out/go.log" > "$out/witness.txt"
cmp "$out/witness.txt" "$here/evidence/witness.txt"
python3 "$here/model.py" | tee "$out/model.txt"
cmp "$out/model.txt" "$here/evidence/model.txt"
printf '%s\n' SEMANTIC_DESIGN_REPRODUCTION_PASS
