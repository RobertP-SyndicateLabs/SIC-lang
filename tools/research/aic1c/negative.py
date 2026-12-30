#!/usr/bin/env python3
"""Defect sensitivity of strict source and exact key binding; no SIC execution."""
import base64,hashlib,json,os,pathlib,subprocess,sys
repo=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]).resolve();out.mkdir(parents=True,exist_ok=True)
srcpath=repo/"internal/aic/aic.go"
original=srcpath.read_bytes()
manifest=(repo/"internal/aic/capabilities.json").read_bytes()
cap=json.loads(manifest);sha=lambda b:hashlib.sha256(b).hexdigest()
src=b"@"
q=dict(schema_version=cap["schema_version"],operation="check",baseline_commit=cap["baseline_commit"],baseline_tree=cap["baseline_tree"],manifest_sha256=sha(manifest),source_sha256=sha(src),source_b64=base64.b64encode(src).decode("ascii"))
encode=lambda v:json.dumps(v,separators=(",",":")).encode()
cases=[
 ("omitted-source-binding",b'if sum(src) != req["source_sha256"] {',b'if false {',encode(dict(q,source_sha256="0"*64)),"source_digest_mismatch"),
 ("omitted-duplicate-field",b'if _, ok := out[k]; ok {',b'if _, ok := out[k]; ok && false {',b'{"operation":"check",'+encode(q)[1:],"duplicate_field"),
 ("omitted-manifest-binding",b'req["manifest_sha256"] != sum(manifest)',b'false',encode(dict(q,manifest_sha256="0"*64)),"stale_capabilities"),
]
binary=out/"mutant-sic"
try:
    for label,old,new,raw,reason in cases:
        assert original.count(old)==1,(label,old)
        srcpath.write_bytes(original.replace(old,new))
        subprocess.run(["go","build","-pgo=off","-o",str(binary),"./cli"],cwd=repo,check=True,capture_output=True)
        p=subprocess.run([str(binary),"aic","check"],input=raw,capture_output=True,timeout=30)
        reply=json.loads(p.stdout)
        assert not p.stderr
        assert p.returncode==1 and reply["status"]=="check_refused", (label,p.returncode,reply)
        assert reply.get("reason")!=reason
        print("AIC1C_MUTANT_CAUGHT",label)
finally:
    srcpath.write_bytes(original)
    binary.unlink(missing_ok=True)
# Maintained test catches changed pinned authority, not just manifest consistency.
authority=repo/"canonical/SEMANTIC_CONTRACT.md"
before=authority.read_bytes()
try:
    authority.write_bytes(before+b"\nModified authority negative witness.\n")
    proc=subprocess.run(["go","test","-count=1","-run","^TestAICManifestAuthority$","./internal/aic"],cwd=repo,capture_output=True,timeout=90)
    assert proc.returncode!=0 and b"authority changed; requalify capabilities" in proc.stdout
    print("AIC1C_MUTANT_CAUGHT stale-authority")
finally:
    authority.write_bytes(before)
print("AIC1C_NEGATIVE_CONTROLS_PASS 4")
