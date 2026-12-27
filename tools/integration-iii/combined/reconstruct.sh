#!/usr/bin/env bash
# Reconstruct two independently qualified common-parent trees and their exact union.
# Operate solely on a caller-created disposable clean git checkout of the base.
set -Eeuo pipefail
test "$#" = 3 || { echo 'usage: reconstruct.sh DISPOSABLE_REPO FR1_PACKET COV1_PACKET' >&2; exit 64; }
repo="$(git -C "$1" rev-parse --show-toplevel)"
fr="$(cd "$2" && pwd -P)"
cov="$(cd "$3" && pwd -P)"
here="$(cd "$(dirname "$0")" && pwd -P)"
base=30230221b2756b8c6f06f5acd48bf062596802d5
bt=2f9f266fabee4aeafc204e3889376724c6423269
ft=1fa68decff73cd8cb98781de52943d3103348fb7
ct=4553684569eef609f65f02329392fa81b768e3e7
metadata=docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json
(cd "$fr"; sha256sum -c SHA256SUMS >/dev/null)
(cd "$cov"; sha256sum -c SHA256SUMS >/dev/null)
cd "$repo"
test "$(git rev-parse HEAD)" = "$base"
test "$(git rev-parse HEAD^{tree})" = "$bt"
test -z "$(git status --porcelain)"
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
cov_add() {
    cp -a "$cov/additions/." .
    git add -f compiler/runic_preview_cov1_test.go compiler/testdata/cov1
}
git apply --index "$fr/FR1-INTEGRATION.patch"
test "$(git write-tree)" = "$ft"
sha256sum -c "$fr/CANDIDATE_CHANGED_PATHS.sha256" >/dev/null
sha256sum -c "$fr/PR3_UNCHANGED_PATHS.sha256" >/dev/null
git show "$ft:$metadata" > "$tmp/fr"
git show "$bt:$metadata" > "$tmp/base"
echo "FR1_EXACT_TREE_REPRODUCED $ft"
git reset --hard "$base" >/dev/null
test -z "$(git status --porcelain)"
git apply --index "$cov/COV1-INTEGRATION.patch"
cov_add
test "$(git write-tree)" = "$ct"
sha256sum -c "$cov/CANDIDATE_CHANGED_FILES.sha256" >/dev/null
git show "$ct:$metadata" > "$tmp/cov"
echo "COV1_EXACT_TREE_REPRODUCED $ct"
git reset --hard "$base" >/dev/null
test -z "$(git status --porcelain)"
# Runtime paths are disjoint. Merge only the shared diagnostic metadata.
git apply --index "$fr/FR1-INTEGRATION.patch"
git apply --index --exclude="$metadata" "$cov/COV1-INTEGRATION.patch"
cov_add
git merge-file -p "$tmp/fr" "$tmp/base" "$tmp/cov" > "$tmp/combined"
cat "$tmp/combined" > "$metadata"
git add "$metadata"
tree="$(git write-tree)"
python3 -B "$here/verify-union.py" "$bt" "$ft" "$ct" "$tree"
git diff --cached --check
echo "COMBINED_TREE $tree"
