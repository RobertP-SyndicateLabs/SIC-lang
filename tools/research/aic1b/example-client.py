#!/usr/bin/env python3
"""Local adapter, not an AI prompt. Reads explicitly named input only."""
import base64, hashlib, json, pathlib, subprocess, sys

if len(sys.argv)!=3:
    raise SystemExit("usage: python3 example-client.py /path/to/aic-check source.sic")
tool=pathlib.Path(sys.argv[1]).resolve()
src=pathlib.Path(sys.argv[2]).read_bytes()
sha=lambda b:hashlib.sha256(b).hexdigest()
cap=subprocess.run([str(tool),"capabilities"],capture_output=True,check=True,timeout=10).stdout
assert len(cap)<=65536
m=json.loads(cap)
q={k:m[k] for k in ("schema_version","baseline_commit","baseline_tree")}
q.update(operation="check",manifest_sha256=sha(cap),source_sha256=sha(src),source_b64=base64.b64encode(src).decode("ascii"))
p=subprocess.run([str(tool),"check"],input=json.dumps(q).encode("ascii"),capture_output=True,timeout=30)
# Caller can handle valid refusal and request failure separately. Do not run SIC.
if p.stderr or len(p.stdout)>65536:raise SystemExit("unrecognized tool output")
r=json.loads(p.stdout)
assert r["manifest_sha256"]==sha(cap) and r["baseline_commit"]==m["baseline_commit"] and r["baseline_tree"]==m["baseline_tree"]
if p.returncode in (0,1):assert r["source_sha256"]==sha(src)
assert m["statuses"][r["status"]]==p.returncode
print(json.dumps(r,indent=2))
sys.exit(p.returncode)
