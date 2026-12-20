#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
# The tested material is pinned separately from this runner's own revision.
gate=391e294fb69601335d55c3451f3d49e74247a17c
gate_tree=650ba5d48eb86e1d8ee86ca8fac9fbdd9213eae3
candidate=865b08b08d39360c80a99bdea8baa302f7decc39
candidate_tree=55e9f4c1bdd5dfa68c6df14cce820be9e3828f9a
linux=false
rounds=13
quick=false
while (( $# > 0 )); do
    case "$1" in
        --rehearse-linux) linux=true; shift ;;
        --qualify-only) quick=true; shift ;;
        --rounds) [[ "${2:-}" =~ ^([1-9]|[1-4][0-9]|50)$ ]] || { echo 'Rounds must be 1..50.' >&2; exit 2; }
                  rounds="$2"; shift 2 ;;
        *) printf 'Unknown option: %s\n' "$1" >&2; exit 2 ;;
    esac
done
for tool in git go python3 tar tee; do command -v "$tool" >/dev/null || { echo "Missing $tool" >&2; exit 2; }; done
test "$(go env GOVERSION)" = go1.26.4 || { echo 'Go 1.26.4 is required; no packages were changed.' >&2; exit 2; }
host="$(go env GOHOSTOS)/$(go env GOHOSTARCH)"
target="$(go env GOOS)/$(go env GOARCH)"
if "$linux"; then
    [[ "$host" == linux/* && "$target" == "$host" ]] || { echo 'Expected native Linux.' >&2; exit 2; }
else
    [[ "$host" == android/arm64 && "$target" == "$host" && "$(uname -m)" == aarch64 ]] ||
      { printf 'Native Android ARM64 required. Host=%s Target=%s.\n' "$host" "$target" >&2; exit 2; }
fi
here="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
w="$(mktemp -d "${SIC_STACK_REPORT_ROOT:-$HOME}/sic-fold-stack.XXXXXX")"
printf 'REPORT: %s/qualification.log\n' "$w"
run() {
    date -u
    go version; python3 --version
    printf 'Host: %s Target: %s Machine: %s CGO: %s\n' "$host" "$target" "$(uname -m)" "$(go env CGO_ENABLED)"
    printf 'Gate H: %s %s\nStack source: %s %s\n' "$gate" "$gate_tree" "$candidate" "$candidate_tree"
    test "$(git -C "$repo" rev-parse "${gate}^{tree}")" = "$gate_tree"
    test "$(git -C "$repo" rev-parse "${candidate}^{tree}")" = "$candidate_tree"
    export GOMAXPROCS="${SIC_STACK_BUILD_PROCS:-4}"
    for lane in gate-h maintained overlay audit; do
        ref="$candidate"; if [[ "$lane" == gate-h ]]; then ref="$gate"; fi
        mkdir "$w/$lane"
        git -C "$repo" archive "$ref" | tar -x -C "$w/$lane"
        if [[ "$lane" == gate-h || "$lane" == maintained ]]; then
            python3 -B -O "$here/../2026-12-19-operand-cost/prepare.py" "$w/$lane" clean
        else
            python3 -B -O "$here/../2026-12-20-expression-routes/prepare.py" "$w/$lane" "$lane"
        fi
        (
          cd "$w/$lane"
          go test -c -buildvcs=false -o "$w/$lane.test" ./compiler
          if [[ "$lane" != audit ]]; then go build -buildvcs=false -o "$w/$lane.sic-cli" ./cli; fi
        )
    done
    python3 -B -O "$here/../2026-12-19-policy-row-profile/fixtures.py" "$w/fixtures.json"
    export SIC_CAPACITY_PROFILE_ROOT="$w/maintained" SIC_ROW_PROFILE_FIXTURES="$w/fixtures.json"
    export SIC_DOT_GUARD_PLAN=plan SIC_DOT_PRIVATE_READS=1 SIC_DOT_EXPR_MASK=1 SIC_DOT_WRITE_MODE=off
    echo '== Maintained full repository tests and diagnostic inventory =='
    (cd "$w/maintained"; go test -count=1 ./...)
    echo '== Scratch overlay behavior, vet, and host boundary checks =='
    (
      cd "$w/overlay"
      go test -count=1 ./canonical ./cli ./compiler
      go vet ./...
      python3 -B -O tools/h71_differential.py "$w/overlay.sic-cli"
      python3 -B -O tools/h7_signal.py "$w/overlay.sic-cli"
    )
    echo '== Report the scratch-only static diagnostic inventory separately =='
    if (cd "$w/overlay"; go test -count=1 ./tools/diagnostic_registry) >"$w/scratch-registry.txt" 2>&1; then
        cat "$w/scratch-registry.txt"
        echo 'Scratch overlay diagnostic inventory passed.'
    else
        cat "$w/scratch-registry.txt"
        grep -Fq 'diagnostic registry source drift' "$w/scratch-registry.txt"
        grep -Fq 'identity or source mapping changed: C1-R021' "$w/scratch-registry.txt"
        test "$(grep -c '^--- FAIL:' "$w/scratch-registry.txt")" = 2
        echo 'SCRATCH_DIAGNOSTIC_INVENTORY_DRIFT: not production-adoptable; maintained inventory tested separately'
    fi
    "$w/audit.test" -test.run '^TestDot(ExpressionRouteCounts|RouteAuditNegativeControls|ExpressionRouteLiveRefusals)$' -test.v
    for mask in 0 1; do
        SIC_DOT_EXPR_MASK="$mask" "$w/overlay.test" -test.run '^TestDotExpressionRouteFingerprint$' -test.v |
            grep '^ROUTE_PARITY' >"$w/route-$mask.txt"
        test "$(wc -l <"$w/route-$mask.txt")" = 36
    done
    cmp "$w/route-0.txt" "$w/route-1.txt"
    echo '36 exact route-off/on cancellation, diagnostic and output fingerprints matched.'
    opts=(--rounds "$rounds")
    if "$quick"; then opts+=(--qualify-only); fi
    GOMAXPROCS=1 python3 -B -O "$here/run.py" "$w" "${opts[@]}"
    if "$linux"; then
        echo 'DOT_COMBINED_LINUX_REHEARSAL_PASS'
    elif "$quick"; then
        echo 'DOT_COMBINED_ANDROID_ARM64_PARITY_PASS'
    else
        echo 'DOT_COMBINED_ANDROID_ARM64_FULL_PASS'
    fi
    printf 'REPORT: %s/qualification.log\n' "$w"
    if ! "$quick"; then printf 'RAW: %s/stack-raw.csv\n' "$w"; fi
}
run 2>&1 | tee "$w/qualification.log"
