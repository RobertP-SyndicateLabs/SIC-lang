#!/usr/bin/env bash
# Native qualification against pinned trees. Does not change branch refs.
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
gate=391e294fb69601335d55c3451f3d49e74247a17c
gate_tree=650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3
candidate=3b9f461fb686b4bba3503cda0613a3c9285e70c9
candidate_tree=dd64cc70fc7cc3076283b76d47a51b1db859154c
runtime=e3e08e875ad92246891f3215a23a29c47841a495
rehearsal=false
if [[ "${1:-}" == --rehearse-linux ]]; then
    rehearsal=true
    shift
fi
rounds=11
qualify_only=false
while (( $# > 0 )); do
    case "$1" in
        --qualify-only) qualify_only=true; shift ;;
        --rounds)
            if [[ ! "${2:-}" =~ ^([1-9]|[1-4][0-9]|50)$ ]]; then
                printf 'Use --rounds with an integer from 1 to 50.\n' >&2
                exit 2
            fi
            rounds="$2"; shift 2 ;;
        *) printf 'Unknown argument: %s\n' "$1" >&2; exit 2 ;;
    esac
done
for tool in git go python3 tar tee; do
    command -v "$tool" >/dev/null || { echo "Missing required command: $tool" >&2; exit 2; }
done
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
version="$(go env GOVERSION)"
if [[ "$version" != go1.26.4 ]]; then
    printf 'This workflow requires Go 1.26.4; found %s. No toolchain changes made.\n' "$version" >&2
    exit 2
fi
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
if "$rehearsal"; then
    [[ "$host" == linux/* && "$target" == "$host" ]] || { echo 'Rehearsal requires native Linux.' >&2; exit 2; }
else
    [[ "$host" == android/arm64 && "$target" == "$host" && "$(uname -m)" == aarch64 ]] ||
        { printf 'Native Android ARM64 required, found host=%s target=%s.\n' "$host" "$target" >&2; exit 2; }
fi
work="$(mktemp -d "${SIC_H8D_REPORT_ROOT:-$HOME}/sic-h8d.XXXXXX")"
printf 'REPORT: %s/qualification.log\n' "$work"

run() {
    local lane ref
    date -u
    go version
    printf 'Host: %s Target: %s Machine: %s CGO: %s\n' "$host" "$target" "$(uname -m)" "$(go env CGO_ENABLED)"
    python3 --version
    printf 'Gate H: %s %s\nCandidate: %s %s\n' "$gate" "$gate_tree" "$candidate" "$candidate_tree"
    if "$rehearsal"; then echo 'LINUX REHEARSAL ONLY'; fi

    test "$(git -C "$repo" rev-parse "${gate}^{tree}")" = "$gate_tree"
    test "$(git -C "$repo" rev-parse "${candidate}^{tree}")" = "$candidate_tree"
    git -C "$repo" diff --quiet "$runtime" "$candidate" -- canonical compiler cli go.mod
    for lane in gate candidate; do
        ref="$gate"
        if [[ "$lane" == candidate ]]; then ref="$candidate"; fi
        mkdir "$work/$lane"
        git -C "$repo" archive "$ref" | tar -x -C "$work/$lane"
        (cd "$work/$lane" && go build -buildvcs=false -o "$work/sic-$lane" ./cli)
    done

    local opts=(--rounds "$rounds")
    if "$qualify_only"; then opts+=(--qualify-only); fi
    (
        cd "$work"
        GOMAXPROCS=1 python3 -O "$here/../2026-12-19-h8b-runtime/compare_runtime.py" \
            --gate-h "$work/sic-gate" --candidate "$work/sic-candidate" "${opts[@]}"
    )

    (
        cd "$work/candidate"
        echo '== Candidate Go test suite and vet =='
        go test -count=1 ./...
        go vet ./...
        echo '== Candidate H71 differential and H7 interrupt/shutdown =='
        python3 -O tools/h71_differential.py "$work/sic-candidate"
        python3 -O tools/h7_signal.py "$work/sic-candidate"
    )

    if "$qualify_only"; then echo 'Benchmark timing: skipped by request'; fi
    if "$rehearsal"; then
        echo 'H8D_LINUX_REHEARSAL_PASS'
    elif "$qualify_only"; then
        echo 'H8D_ANDROID_ARM64_QUALIFY_ONLY_PASS'
    else
        echo 'H8D_ANDROID_ARM64_FULL_PASS'
    fi
    printf 'REPORT: %s/qualification.log\n' "$work"
    if [[ -f "$work/runtime-raw.csv" ]]; then printf 'RAW: %s/runtime-raw.csv\n' "$work"; fi
}

run 2>&1 | tee "$work/qualification.log"
