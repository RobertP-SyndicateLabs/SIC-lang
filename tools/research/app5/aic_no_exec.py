#!/usr/bin/env python3
import sys,json,hashlib,base64,subprocess
sic=sys.argv[1]
cap=subprocess.check_output([sic,"aic","capabilities"])
m=json.loads(cap)
assert not m["operations"].get("stream-data-preview",{}).get("implemented",False)
r={"schema_version":m["schema_version"],"operation":"stream-data-preview","baseline_commit":m["baseline_commit"],"baseline_tree":m["baseline_tree"],"manifest_sha256":hashlib.sha256(cap).hexdigest(),"source_sha256":hashlib.sha256(b"").hexdigest(),"source_b64":base64.b64encode(b"").decode()}
for args,wire in [(["stream-data-preview"],None),(["check"],json.dumps(r).encode())]:
 p=subprocess.run([sic,"aic",*args],input=wire,capture_output=True)
 v=json.loads(p.stdout)
 assert p.returncode==3 and not p.stderr and v["status"]=="unsupported_request" and v["reason"]=="unsupported_operation"
print("APP5_AIC_NO_EXECUTION_PASS 2")
