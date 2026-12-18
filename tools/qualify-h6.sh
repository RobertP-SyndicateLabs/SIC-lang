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
import json, pathlib
root = pathlib.Path("docs/language-design")
def read(name):
    return json.loads((root / name).read_text())
def validate(policy):
    if policy["schema"] != 1 or policy["decision"] != "retain":
        raise ValueError("unexpected retirement decision")
    if set(policy["surfaces"]) != {"logic","division","json","time","cli"}:
        raise ValueError("retirement inventory drift")
    requirements = policy["requirements"]
    if len(set(requirements)) != 6 or not all(isinstance(s,str) and s.strip() for s in [*requirements,*policy["surfaces"].values()]):
        raise ValueError("missing retirement evidence criteria")
policy = read("H67_LEGACY_RETIREMENT.json")
validate(policy)
try:
    validate(dict(policy,decision="remove"))
except ValueError:
    print("H67_UNAUTHORIZED_REMOVAL_DETECTED")
else:
    raise SystemExit("negative control escaped")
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
for prefix,n in [('TestDiagnostic',4),('TestH6Domain',4),('TestH6Cost',3),('TestH6Compatibility',4),('TestH6Effects',4),('TestH6CLI',2)]:
    group=[r for r in records if r.get('Test','').startswith(prefix)]
    passed={r['Test'] for r in group if r['Action']=='pass' and '/' not in r['Test']}
    if len(passed)<n or any(r['Action']=='skip' for r in group):
        raise SystemExit('incomplete suite: '+prefix)
    print(prefix,len(passed),'passed')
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
