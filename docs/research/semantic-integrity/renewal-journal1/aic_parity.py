#!/usr/bin/env python3
import base64,hashlib,json,pathlib,subprocess,sys
candidate,reference,rows=map(pathlib.Path,sys.argv[1:])
def norm(p):
    a=[]
    for line in p.read_text().splitlines():
        d=json.loads(line)
        for name in ("baseline_commit","baseline_tree","manifest_sha256"):del d["response"][name]
        a.append(d)
    return a
a,b=norm(reference),norm(rows)
assert a==b,(len(a),len(b))
print("JOURNAL_AIC_BASE_PARITY",len(a))
cap=subprocess.check_output([candidate,"aic","capabilities"])
m=json.loads(cap)
assert not m["operations"].get("renewal-journal-preview",{}).get("implemented",False)
src=b""
req={"schema_version":m["schema_version"],"operation":"renewal-journal-preview",
     "baseline_commit":m["baseline_commit"],"baseline_tree":m["baseline_tree"],"manifest_sha256":hashlib.sha256(cap).hexdigest(),
     "source_sha256":hashlib.sha256(src).hexdigest(),"source_b64":base64.b64encode(src).decode()}
for args,data in ((["aic","renewal-journal-preview"],None),(["aic","check"],json.dumps(req).encode())):
    p=subprocess.run([candidate,*args],input=data,capture_output=True)
    r=json.loads(p.stdout)
    assert p.returncode==3 and r["status"]=="unsupported_request" and r["reason"]=="unsupported_operation",(p.returncode,r)
print("JOURNAL_AIC_NO_EXECUTION_PASS 2")
