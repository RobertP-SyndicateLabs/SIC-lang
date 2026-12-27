#!/usr/bin/env bash
# Native Android ARM64 correctness only.
set -Eeuo pipefail
test "$#" -eq 3 || { echo "Usage: fold.sh SOURCE_REPO EXACT_PUBLICATION_SHA NEW_OUTPUT" >&2; exit 2; }
here="$(cd "$(dirname "$0")" && pwd)"
bash "$here/reproduce.sh" "$1" "$2" "$3" fold
