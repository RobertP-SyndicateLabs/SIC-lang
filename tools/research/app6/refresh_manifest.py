#!/usr/bin/env python3
"""Explicit maintenance helper; default checks only, never qualifies semantics.

Before writing, independently review and edit descriptive capability/exclusion
claims and obtain the exact source snapshot identity. This helper regenerates
commitments to checked bytes. It does not decide what SIC supports.
"""
import argparse,hashlib,json,pathlib,re,subprocess,sys
p=argparse.ArgumentParser(description=__doc__)
p.add_argument("repo",type=pathlib.Path)
p.add_argument("--write",action="store_true")
p.add_argument("--baseline-commit")
p.add_argument("--baseline-tree")
args=p.parse_args()
root=args.repo.resolve()
manifest_file=root/"internal/aic/capabilities.json"
code_file=root/"internal/aic/aic.go"
old_bytes=manifest_file.read_bytes()
m=json.loads(old_bytes)
sha=lambda b:hashlib.sha256(b).hexdigest()
def digest(name):
    path=(root/name).resolve()
    assert path.is_relative_to(root) and path.is_file(),name
    return sha(path.read_bytes())
# The previous serialized schema retains the old digest even if the
# maintainer has edited descriptive claims in the manifest before review.
old_digest=json.loads((root/"docs/aic/schemas/check-request.schema.json").read_bytes())["properties"]["manifest_sha256"]["const"]
assert re.fullmatch(r"[0-9a-f]{64}",old_digest)
old_commit,old_tree=m["baseline_commit"],m["baseline_tree"]
if args.write and (not args.baseline_commit or not args.baseline_tree):
    p.error("--write requires explicit reviewed --baseline-commit and --baseline-tree")
if bool(args.baseline_commit)!=bool(args.baseline_tree):
    p.error("supply both baseline identity fields or neither")
commit=args.baseline_commit or old_commit
tree=args.baseline_tree or old_tree
assert re.fullmatch(r"[0-9a-f]{40}",commit) and re.fullmatch(r"[0-9a-f]{40}",tree)
assert subprocess.check_output(["git","-C",str(root),"rev-parse",commit+"^{tree}"],text=True).strip()==tree
m["baseline_commit"],m["baseline_tree"]=commit,tree
rg=m["diagnostic_registry"]
registry=json.loads((root/rg["path"]).read_bytes())
assert digest("docs/language-design/H60_DIAGNOSTIC_REGISTRY.json")==registry["source_registry_sha256"]
for n,d in registry["source_sha256"].items():
    assert digest(n)==d,("diagnostic registry must first be independently requalified",n)
rg.update(sha256=digest(rg["path"]),status=registry["status"],
          source_registry_sha256=registry["source_registry_sha256"],
          source_fingerprint_count=len(registry["source_sha256"]),identity_count=len(registry["identities"]))
m["check_diagnostics"]=[dict(code=d["code"],phase=d["family"],meaning=d["meaning"])
                        for d in registry["identities"] if d["family"] in ("lexical","structural","semantic")]
b=m["language_capability_boundary"]
names=set(b["authority_sha256"])
names.update(str(q.relative_to(root)) for d in ("canonical","compiler","cli") for q in (root/d).glob("*.go") if not q.name.endswith("_test.go"))
b["authority_sha256"]={n:digest(n) for n in sorted(names)}
new_bytes=(json.dumps(m,ensure_ascii=True,indent=2)+"\n").encode("ascii")
new_digest=sha(new_bytes)
outputs={manifest_file:new_bytes}
def constants(path, pairs):
    s=path.read_text()
    for old,new in pairs:
        assert old in s,("prior commitment absent",path.name,old)
        s=s.replace(old,new)
    outputs[path]=s.encode()
constants(code_file,[(old_commit,commit),(old_tree,tree)])
for f in sorted((root/"docs/aic/schemas").glob("*.json")):
    constants(f,[(old_commit,commit),(old_tree,tree),(old_digest,new_digest)])
changed=[path.relative_to(root).as_posix() for path,b in outputs.items() if path.read_bytes()!=b]
print("AIC_MANIFEST_CHECK",len(names),"authorities",len(m["check_diagnostics"]),"static identities",new_digest)
if not changed:
    print("AIC_MANIFEST_ALREADY_EXACT")
elif not args.write:
    print("AIC_MANIFEST_STALE",*changed)
    sys.exit(1)
else:
    for path,b in outputs.items():path.write_bytes(b)
    print("AIC_MANIFEST_COMMITMENTS_REGENERATED_REQUALIFICATION_REQUIRED",*changed)
