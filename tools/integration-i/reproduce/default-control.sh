#!/usr/bin/env bash
# A -> B default path: run identical benchmark/oracles in the same fresh layout.
set -euo pipefail
a="$(cd "$1" && pwd)"; b="$(cd "$2" && pwd)"; mkdir -p "$3"; w="$(cd "$3" && pwd)"
ln -s "$a/candidate" "$w/baseline"
ln -s "$b/repo" "$w/candidate"
ln -s "$a/oracle" "$w/oracle"
ln -s "$a/fixtures.json" "$w/fixtures.json"
ln -s "$a/policies" "$w/policies"
ln -s "$a/candidate-cli" "$w/baseline-cli"
ln -s "$a/candidate-canonical.test" "$w/baseline-canonical.test"
ln -s "$a/candidate-compiler.test" "$w/baseline-compiler.test"
ln -s "$b/sic" "$w/candidate-cli"
ln -s "$b/canonical.test" "$w/candidate-canonical.test"
ln -s "$b/preview.test" "$w/candidate-compiler.test"
sha256sum "$w"/*-cli "$w"/*.test > "$w/binary-hashes.txt"
