"""Independent exact tree union check; only H61 metadata may differ from both parents."""
import copy, hashlib, json, pathlib, subprocess, sys
base, fr, cov, combined=sys.argv[1:]
meta="docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json"
def go(*args):return subprocess.check_output(["git",*args])
def changed(a,b):return set(go("diff","--name-only","-z",a,b).decode().rstrip("\0").split("\0"))
def b(t,p):return go("show",f"{t}:{p}")
f=changed(base,fr); c=changed(base,cov); z=changed(base,combined)
assert f&c=={meta} and f|c==z, (f&c,(f|c)^z)
for paths,t in [(f,fr),(c,cov)]:
 for path in sorted(paths-{meta}):
    assert b(t,path)==b(combined,path),path
v0,vf,vc,vz=[json.loads(b(t,meta)) for t in (base,fr,cov,combined)]
# The source-semantic metadata union must contain precisely the two existing
# branch changes; independent structured reconciliation (not line merge).
expect=copy.deepcopy(vf)
key="compiler/runic_preview_evaluator.go"
assert set(vc["source_sha256"])==set(v0["source_sha256"])
assert vc["source_sha256"][key]!=v0["source_sha256"][key]
vcheck=copy.deepcopy(v0)
vcheck["source_sha256"][key]=vc["source_sha256"][key]
assert vcheck==vc
expect["source_sha256"][key]=vc["source_sha256"][key]
assert expect==vz
registry="docs/language-design/H60_DIAGNOSTIC_REGISTRY.json"
assert vz["source_registry_sha256"]==hashlib.sha256(b(combined,registry)).hexdigest()
for path,sha in vz["source_sha256"].items():assert hashlib.sha256(b(combined,path)).hexdigest()==sha,path
r0=json.loads(b(base,registry))["identities"];rz=json.loads(b(combined,registry))["identities"]
assert len(r0)==len(rz)==53 and {x["code"] for x in r0}=={x["code"] for x in rz}
print("COMBINED_UNION_EXACT paths=%d fr1=%d cov1=%d overlap=%s"%(len(z),len(f),len(c),meta))
print("COMBINED_H61_STRUCTURED_UNION_AND_HASHES_PASS identities=53")
