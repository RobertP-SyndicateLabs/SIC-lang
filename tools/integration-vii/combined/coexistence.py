#!/usr/bin/env python3
"""Actual CLI witnesses that retain distinct explicit selection boundaries."""
import base64,hashlib,json,pathlib,subprocess,sys
sic,source=map(lambda p:pathlib.Path(p).resolve(),sys.argv[1:])
def call(args,data=None):
 return subprocess.run([str(sic),*map(str,args)],input=data,capture_output=True,timeout=30)
def require(label,args,code,stdout,stderr=None):
 p=call(args,b"");assert p.returncode==code and p.stdout==stdout,(label,p)
 if stderr is None:assert p.stderr==b"",p
 else:assert stderr.lower() in p.stderr.lower(),(label,p.stderr)
 print(json.dumps(dict(case=label,status=code,stdout=p.stdout.decode(),stderr_contains=None if stderr is None else stderr.decode()),sort_keys=True))
require("canonical",["run",source],0,b"6\n8\n")
require("canonical-check",["analyze","--canonical",source],0,b"canonical analyze OK works=4\n")
require("nested-selected",["runic-nested",source,"Parent","12","4"],0,b"8\n")
require("nested-short-circuit",["runic-nested",source,"Parent","12","0"],0,b"0\n")
require("single-compound-refusal",["runic",source,"CheckCapacity","12","4"],1,b"",b"unsupported")
require("single-collection-refusal",["runic",source,"Collect"],1,b"",b"unsupported")
require("nested-collection-refusal",["runic-nested",source,"Collect"],1,b"",b"unsupported")
require("stream-profile-refusal",["stream",source],1,b"",b"excludes")
cap=call(["aic","capabilities"]);assert cap.returncode==0 and not cap.stderr
m=json.loads(cap.stdout);raw=source.read_bytes();sha=lambda v:hashlib.sha256(v).hexdigest()
q=dict(schema_version=m["schema_version"],operation="check",baseline_commit=m["baseline_commit"],baseline_tree=m["baseline_tree"],manifest_sha256=sha(cap.stdout),source_sha256=sha(raw),source_b64=base64.b64encode(raw).decode())
done=call(["aic","check"],json.dumps(q).encode("ascii"))
j=json.loads(done.stdout)
assert done.returncode==0 and not done.stderr and j["status"]=="check_passed" and j["work_count"]==4 and j["source_sha256"]==sha(raw)
assert j["manifest_sha256"]==sha(cap.stdout)
print(json.dumps(dict(case="aic-static-only",status=0,response=j),sort_keys=True))
print("INTEGRATION_VII_COEXISTENCE_PASS",9)
