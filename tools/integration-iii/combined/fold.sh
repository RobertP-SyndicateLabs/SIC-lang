#!/usr/bin/env bash
# Physical Android ARM64 correctness qualification only.
set -Eeuo pipefail
test "$#" = 3 || { echo 'usage: fold.sh SOURCE_REPO EXACT_REVIEW_PIN NEW_OUTPUT' >&2; exit 64; }
here="$(cd "$(dirname "$0")" && pwd -P)"
(cd "$1"; sha256sum -c "$here/INPUT_MANIFESTS.sha256")
bash "$here/reproduce.sh" "$@" fold
grep -Fxq 'INTEGRATION_III_COMBINED_ANDROID_ARM64_CORRECTNESS_PASS tree=a8d0c3141fdcef23e1568e30e0c44c27472c588a (race not run)' "$3/report.txt"

(cd "$3"; sha256sum -c evidence/binary-hashes.txt)
python3 "$here/coexistence.py" "$3/baseline-cli" "$3/candidate-cli" | tee "$3/evidence/coexistence.txt"
(cd "$3"; find evidence -type f -print0 | sort -z | xargs -0 sha256sum > EVIDENCE_SHA256SUMS)
echo "INTEGRATION_III_COMBINED_FOLD_PROCEDURE_COMPLETE (race not run)"
