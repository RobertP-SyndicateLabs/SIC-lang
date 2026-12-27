#!/usr/bin/env bash
# Repeat the E.1a research correctness gates; do not change the checkout.
set -euo pipefail
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
    echo "Usage: bash fold.sh <exact-research-commit> [fold|linux]" >&2
    exit 2
fi
pin="$1"
mode="${2:-fold}"
case "$pin" in
    [0-9a-f]*) [[ "$pin" =~ ^[0-9a-f]{40}$ ]] || exit 2 ;;
    *) exit 2 ;;
esac
BASE=e8c118f2e8ffba2c1f664214bd94b00d08883cb2
TREE=f78f1296a194f6fb205e61b4d47adcc7d8680825
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
repo="$(git -C "$here" rev-parse --show-toplevel)"
rel="examples/research/fleet-reserve-audit"
test "$here" = "$repo/$rel"
test "$(git -C "$repo" rev-parse HEAD)" = "$pin"
test "$(git -C "$repo" rev-parse "$BASE^{tree}")" = "$TREE"
test -z "$(git -C "$repo" status --porcelain -- "$rel")"
(cd "$here"; sha256sum -c SHA256SUMS)
export GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off GOFLAGS='' GOMAXPROCS=2
test "$(go env GOVERSION)" = "go1.26.4"
case "$mode" in
    fold)
        test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = android/arm64
        test "$(go env GOOS)/$(go env GOARCH)" = android/arm64
        export CGO_ENABLED=1
        ;;
    linux)
        test "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64
        test "$(go env GOOS)/$(go env GOARCH)" = linux/amd64
        export CGO_ENABLED=0
        ;;
    *) echo "Unknown qualification mode: $mode" >&2; exit 2 ;;
esac
W="$(mktemp -d "$HOME/sic-fleet-e1a-$mode.XXXXXXXX")"
echo "Evidence workspace: $W"
run_all() {
    date -u
    go version
    go env GOOS GOARCH CGO_ENABLED
    python3 --version
    printf "research=%s\nbaseline=%s\nbase_tree=%s\nmode=%s\n" "$pin" "$BASE" "$TREE" "$mode"
    mkdir "$W/work" "$W/evidence"
    cp -a "$here/deliverable" "$W/deliverable"
    cp "$here/SHA256SUMS" "$W/research-manifest.txt"
    git -C "$repo" archive "$BASE" | tar -xf - -C "$W/work"
    cd "$W/work"
    go build -buildvcs=false -pgo=off -o "$W/sic" ./cli
    sha256sum "$W/sic" > "$W/evidence/binary-sha256.txt"
    python3 "$W/deliverable/qualify.py" --binary "$W/sic" --out "$W/evidence" | tee "$W/evidence/cli-qualification.txt"
    # Run the three authored manuscripts directly and a single manual-policy
    # edit. The source bytes are checked against the independently qualified
    # generated fixtures; stdout/stderr/status are compared exactly.
    python3 - "$W" <<'PY'
import json,pathlib,subprocess,sys
w=pathlib.Path(sys.argv[1])
d=w/'deliverable'
e=w/'evidence'
records={r['id']:r for r in json.loads((e/'cli-records.json').read_text())}
cases=[
    ('normal',d/'FleetReserveAudit.sic'),
    ('reserve-equality',d/'FleetReserveAuditBoundary.sic'),
    ('late-invalid-zero-amount',d/'FleetReserveAuditLateInvalid.sic'),
]
source=(d/'FleetReserveAudit.sic').read_text()
old=r'\"reserve_cents\":20000'
new=r'\"reserve_cents\":30000'
assert source.count(old)==1
edited=e/'direct-reserve-edit.sic'
edited.write_text(source.replace(old,new),encoding='ascii')
cases.append(('changed-reserve-30000',edited))
direct=[]
for id,path in cases:
    assert path.read_bytes()==(e/'generated'/(id+'.sic')).read_bytes()
    p=subprocess.run([str(w/'sic'),'run',path.name],cwd=path.parent,capture_output=True,timeout=30)
    actual=[p.returncode,p.stdout.decode(),p.stderr.decode()]
    expected=records[id]['expected'][:]
    expected[2]=expected[2].replace(id+'.sic',path.name)
    assert actual==expected,(id,expected,actual)
    direct.append({'id':id,'file':path.name,'expected':expected,'actual':actual})
    print("DIRECT_CLI_PASS",id)
(e/'direct-cli-records.json').write_text(json.dumps(direct,indent=2)+'\n')
print("DIRECT_RESERVE_EDIT_PASS", "end_cents=69999")
PY
    cp "$W/deliverable/fleet_e1a_qualification_test.go.in" compiler/fleet_e1a_qualification_test.go
    export SIC_FLEET_E1A_DIR="$W/evidence"
    go test -buildvcs=false -pgo=off ./compiler -run '^TestFleetE1a' -count=1 -v | tee "$W/evidence/executor-qualification.txt"
    go test -buildvcs=false -pgo=off ./... -count=1 | tee "$W/evidence/full-regression.txt"
    go vet -buildvcs=false ./... | tee "$W/evidence/vet.txt"
    echo "RACE_NOT_RUN (this script is ordinary correctness only)"
    printf "go=%s\nmode=%s\n" "$(go env GOVERSION)" "$mode" > "$W/evidence/mode.txt"
    sha256sum -c "$W/evidence/binary-sha256.txt"
    test "$(git -C "$repo" rev-parse HEAD)" = "$pin"
    test -z "$(git -C "$repo" status --porcelain -- "$rel")"
    (cd "$here"; sha256sum -c SHA256SUMS >/dev/null)
    # Raw evidence and exact generated witnesses remain local for review.
    (cd "$W"; find evidence -type f -print0 | sort -z | xargs -0 sha256sum > EVIDENCE_SHA256SUMS)
    echo "SIC_FLEET_E1A_${mode}_CORRECTNESS_PASS"
    echo "Evidence workspace: $W"
}
run_all 2>&1 | tee "$W/report.txt"
