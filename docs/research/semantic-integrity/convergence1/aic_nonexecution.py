#!/usr/bin/env python3
import base64,hashlib,json,pathlib,subprocess,sys
b=str(pathlib.Path(sys.argv[1]).resolve());cap=subprocess.check_output([b,'aic','capabilities'])
m=json.loads(cap)
q=dict(schema_version=m['schema_version'],operation='renewal-convergence-research',baseline_commit=m['baseline_commit'],baseline_tree=m['baseline_tree'],manifest_sha256=hashlib.sha256(cap).hexdigest(),source_sha256=hashlib.sha256(b'').hexdigest(),source_b64='')
for args,data in ((['aic','renewal-convergence-research'],None),(['aic','check'],json.dumps(q).encode())):
 p=subprocess.run([b,*args],input=data,capture_output=True);r=json.loads(p.stdout)
 assert p.returncode==3 and r['status']=='unsupported_request' and r['reason']=='unsupported_operation',(p.returncode,r)
print('CONVERGENCE_AIC_NO_EXECUTION_PASS 2')
