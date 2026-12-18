#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off GOFLAGS=''
revision=$(git rev-parse HEAD)
clean_checkout() {
    test "$(git rev-parse HEAD)" = "$revision"
    if [[ -n "$(git status --porcelain)" ]]; then
        echo "Qualification requires a clean checkout" >&2
        git status --short
        exit 1
    fi
}
clean_checkout
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git log -1 --format='commit=%H tree=%T'
go version
go env GOOS GOARCH CGO_ENABLED
python3 --version
python3 - <<'PY'
import hashlib, json, pathlib
root = pathlib.Path("docs/language-design")
def read(name):
    return json.loads((root / name).read_text())
def validate(policy):
    if policy["schema"] != 1 or policy["decision"] != "retain":
        raise ValueError("unexpected retirement decision")
    if set(policy["surfaces"]) != {"logic","division","json","time","cli"}:
        raise ValueError("retirement inventory drift")
    requirements = policy["requirements"]
    if not isinstance(requirements, list) or len(requirements) != 6:
        raise ValueError("retirement requirements drift")
    if not all(isinstance(s,str) and s.strip() for s in [*requirements,*policy["surfaces"].values()]):
        raise ValueError("missing retirement evidence criteria")
    if len(set(requirements)) != 6:
        raise ValueError("duplicate requirement")
    # Pin the reviewed content while allowing whitespace and object key reordering.
    if hashlib.sha256(json.dumps(policy, sort_keys=True).encode()).hexdigest() != "c5feee8bed96d9fba31638c7cdcf75b7bc31bf10ccdd618200c530fac7e021cf":
        raise ValueError("retirement policy needs explicit review")
policy = read("H67_LEGACY_RETIREMENT.json")
validate(policy)
rules = policy["requirements"]
for label, change in [
    ("UNAUTHORIZED_REMOVAL", {"decision":"remove"}),
    ("DUPLICATE", {"requirements":rules + rules[:1]}),
    ("REPLACEMENT", {"requirements":rules[:-1] + ["No approval needed."]}),
]:
    try:
        validate(dict(policy, **change))
    except ValueError:
        print("H67_" + label + "_DETECTED")
    else:
        raise SystemExit("negative control escaped: " + label)
for name,key,count in [("H62_DOMAIN_CONTRACT","cases",48),("H63_LOGICAL_COST","cases",25),("H64_COMPATIBILITY","logic",8),("H64_COMPATIBILITY","json",8),("H64_COMPATIBILITY","time",6),("H65_EFFECTS","cases",16)]:
    rows=read(name+".json")[key]
    if len(rows)!=count or len({r["id"] for r in rows})!=count:
        raise SystemExit("corpus drift: "+name+"/"+key)
print("H67_RETAIN_ALL / H68_CORPUS_INVENTORY_PASS")
PY
go run ./tools/diagnostic_registry -root . -check > "$tmp/registry"
go test -count=1 -timeout=15m -json -run '^Test(Diagnostic|H6)' ./... > "$tmp/tests" || { tail -100 "$tmp/tests"; exit 1; }
python3 - "$tmp/tests" <<'PY'
import json,sys
records=[json.loads(line) for line in open(sys.argv[1])]
inventory = {
    "cli": [
        "TestH6CLIStages",
        "TestH6CLIInspectionBoundary"
    ],
    "compiler": [
        "TestH6DomainManuscriptContract",
        "TestH6DomainIdentityAndAuthoritySeparation",
        "TestH6DomainStructuredOwnershipAndRoundTrip",
        "TestH6DomainProvisionalRepresentationCeilings",
        "TestH6CostManuscripts",
        "TestH6CostChargePrecedence",
        "TestH6CostDepthBoundary",
        "TestH6CompatibilityEvaluation",
        "TestH6CompatibilityJSON",
        "TestH6CompatibilityTime",
        "TestH6CompatibilityCancellation",
        "TestH6EffectsManuscripts",
        "TestH6EffectsHostBoundary",
        "TestH6EffectsCoordination",
        "TestH6EffectsAltarOwnership"
    ],
    "tools/diagnostic_registry": [
        "TestDiagnosticSemanticContractCoverage",
        "TestDiagnosticContractFrontendExecution",
        "TestDiagnosticContractRuntimeExecution",
        "TestDiagnosticContractHostBoundary"
    ]
}
required = {("github.com/RobertP-SyndicateLabs/SIC-lang/"+pkg, name)
            for pkg, names in inventory.items() for name in names}
def missing(events):
    return required - {(r["Package"],r["Test"]) for r in events
                       if r["Action"]=="pass" and r.get("Test")}
absent = missing(records)
if absent or any(r["Action"]=="skip" for r in records):
    raise SystemExit(f"incomplete contract suite: {sorted(absent)} or skipped tests")
decoys = [dict(r, Test=r.get("Test","")+"Decoy") for r in records]
if missing(decoys) != required:
    raise SystemExit("substitute tests escaped")
print("H68_NAMED_CONTRACTS_PASS",len(required),"DECOYS_REJECTED")

PY
go test -count=1 -timeout=20m ./...
go vet ./...
go build ./...
go build -o "$tmp/sic" ./cli
python3 tools/h66_cli_conformance.py "$tmp/sic"
case "${SIC_RACE:-0}" in
    1) go test -race -count=1 -timeout=25m ./... ;;
    0) echo "RACE NOT REQUESTED" ;;
    *) echo "SIC_RACE must be 0 or 1" >&2; exit 1 ;;
esac
clean_checkout
echo "H68_QUALIFICATION_PASS commit=$revision race=${SIC_RACE:-0}"
