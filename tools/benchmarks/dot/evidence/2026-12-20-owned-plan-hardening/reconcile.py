"""Review-limited source location/fingerprint carry-forward for this exact overlay."""
from collections import Counter
from hashlib import sha256
import json
from pathlib import Path
import subprocess,sys

root=Path(sys.argv[1])
where=root/"docs/language-design"
rp=where/"H60_DIAGNOSTIC_REGISTRY.json"
cp=where/"H61_DIAGNOSTIC_SEMANTICS.json"
old=json.loads(rp.read_bytes())
contract=json.loads(cp.read_bytes())
data=subprocess.check_output(["go","run","./tools/diagnostic_registry"],cwd=root)
new=json.loads(data)
def identities(x):
    return [(i["code"],i["family"],Counter((r["file"],r.get("constant")) for r in i["source_references"]))
            for i in x["identities"]]
if identities(old)!=identities(new) or len(new["identities"])!=53:
    raise RuntimeError("not location-only inventory drift")
changed=[a["code"] for a,b in zip(old["identities"],new["identities"]) if a!=b]
if not changed:raise RuntimeError("expected reviewed line movement")
known={"canonical/ast.go","canonical/validate.go","compiler/canonical_bridge.go","compiler/canonical_consequence_admission.go"}
added={"canonical/dot_guard_plan.go","canonical/dot_consequence_route.go"}
prior=contract["source_sha256"]
def h(p):return sha256(p.read_bytes()).hexdigest()
actual={p:h(root/p) for p in prior}
if {p for p in prior if actual[p]!=prior[p]}!=known:
    raise RuntimeError("unexpected changed diagnostic source fingerprints")
for p in sorted(added):actual[p]=h(root/p)
for i in contract["identities"]:
    if i["source_reference_count"]!=next(len(n["source_references"]) for n in new["identities"] if n["code"]==i["code"]):
        raise RuntimeError("reviewed diagnostic reference count changed")
contract["source_registry_sha256"]=sha256(data).hexdigest()
contract["source_sha256"]=dict(sorted(actual.items()))
rp.write_bytes(data)
cp.write_text(json.dumps(contract,indent=2,ensure_ascii=False)+"\n")
print("53 diagnostic codes, families, reference counts and source files unchanged.")
print("Source coordinates changed for:",", ".join(changed))
print("Updated four changed fingerprints and added fingerprints for two new planner files.")
