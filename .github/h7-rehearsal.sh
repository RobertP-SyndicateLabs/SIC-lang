#!/usr/bin/env bash
set -Eeuo pipefail
export GOFLAGS='' GOWORK=off
baseline=4aa58db11bdd9e7bf59fa70f692fecfb510d8819
target=5c601e524c10dadc1aafc5923538620513ceee75
tree=650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3
test "$(git rev-parse "$target^{tree}")" = "$tree"
baseline_tree=$(git rev-parse "$baseline^{tree}")
printf 'BASE %s %s\nTARGET %s %s\n' "$baseline" "$baseline_tree" "$target" "$tree"
git --version
go version
uname -m
test "$(go env GOHOSTARCH)" = arm64
test "$(go env GOARCH)" = arm64
test "$(go env CGO_ENABLED)" = 1
verify_ref() {
    local ref=$1 expected=$2
    test "$(git rev-parse "refs/remotes/origin/$ref")" = "$expected"
    git merge-base --is-ancestor "$expected" "$target"
    echo "ANCESTOR $ref $expected"
}
verify_ref main "$baseline"
verify_ref develop 8cf60ad1f1a9e8164408a01d2dab64e0704d6b37
verify_ref monday/phase-7d-expression-integrity fad6ef687c8e025ac5bfaaf451a6ac5daf31bdd0
verify_ref gpt/h4-language-convergence 373aaa2aa547183f261a935f890befb2bfd966ef
verify_ref gpt/h6-qualification-queued-cbda361 "$target"
git diff --shortstat "$baseline" "$target"
tmp=$(mktemp -d)
git worktree add --detach "$tmp/target" "$target"
git worktree add --detach "$tmp/trial" "$baseline"
(
    cd "$tmp/target"
    SIC_RACE=1 bash tools/qualify-h7.sh
    echo ARM64_TARGET_PASS
)
cd "$tmp/trial"
export GIT_AUTHOR_NAME='SIC rehearsal' GIT_AUTHOR_EMAIL='rehearsal@example.invalid'
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
verify_tree() {
    test "$(git rev-parse HEAD^{tree})" = "$1"
    test -z "$(git status --porcelain)"
    git log -1 --format='LOCAL_ONLY %H %T %P'
}
verify_tree "$baseline_tree"
git merge --no-ff --quiet -m 'Ephemeral consolidation' "$target"
merge=$(git rev-parse HEAD)
test "$(git show -s --format=%P)" = "$baseline $target"
verify_tree "$tree"
go test -count=1 -timeout=15m ./...
go build ./...
verify_tree "$tree"
echo MERGED_TREE_PASS
git revert --no-edit -m 1 "$merge"
rollback=$(git rev-parse HEAD)
verify_tree "$baseline_tree"
go test -count=1 -timeout=15m ./...
go build ./...
verify_tree "$baseline_tree"
echo ROLLBACK_TREE_PASS
git revert --no-edit "$rollback"
verify_tree "$tree"
go test -count=1 -timeout=15m ./...
verify_tree "$tree"
echo RESTORED_CANDIDATE_PASS
