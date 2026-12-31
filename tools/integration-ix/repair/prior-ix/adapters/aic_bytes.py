#!/usr/bin/env python3
import base64,hashlib,json,pathlib,subprocess,sys
from translate import convert
sic=pathlib.Path(sys.argv[1]).resolve()
cap=subprocess.check_output([sic,'aic','capabilities'])
m=json.loads(cap)
sha=lambda b:hashlib.sha256(b).hexdigest()
head=b'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Sys.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'
cases=[
 ((pathlib.Path(__file__).parent/'binary-record.sic').read_bytes(),True),
 (head+b'SAY: HEXTEXT(PACKU8(256))\nCEASE WORK.\n',True), # no execution: runtime would refuse
 (head+b'SAY: BYTECOUNT(OCTETS("PRIVATE_SENTINEL"))\nCEASE WORK.\n',True),
 (head+b'SAY: OCTETS("00")\nCEASE WORK.\n',False),
 (head+b'SAY: BYTECOUNT(1)\nCEASE WORK.\n',False),
 (head+b'SAY: HEXTEXT(TAKEBYTES(OCTETS("00")))\nCEASE WORK.\n',False),
]
for src,want in cases:
 src=convert(src.decode()).encode()
 q=dict(schema_version=m['schema_version'],operation='check',baseline_commit=m['baseline_commit'],baseline_tree=m['baseline_tree'],manifest_sha256=sha(cap),source_sha256=sha(src),source_b64=base64.b64encode(src).decode())
 p=subprocess.run([sic,'aic','check'],input=json.dumps(q).encode(),capture_output=True)
 j=json.loads(p.stdout)
 assert (j['status']=='check_passed')==want and not p.stderr and b'PRIVATE_SENTINEL' not in p.stdout
 assert (p.returncode==0)==want
print('SYS1_AIC_STATIC_NO_EXECUTION_PASS',len(cases))
