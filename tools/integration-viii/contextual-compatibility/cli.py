#!/usr/bin/env python3
"""CLI/CHECK/AIC parity on restored contextual mutation forms."""
import base64, hashlib, itertools, json, pathlib, subprocess, sys, tempfile
sic=pathlib.Path(sys.argv[1]).resolve()
def proc(*args, raw=None):
    return subprocess.run([str(sic),*map(str,args)],input=raw,capture_output=True,timeout=30)
m=proc("aic","capabilities")
assert m.returncode==0 and not m.stderr
manifest=json.loads(m.stdout)
digest=lambda b:hashlib.sha256(b).hexdigest()
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Qualification.\nMODE CHANT.\nPROFILE CIVIL.\n'
def request(src):
    return json.dumps(dict(schema_version=manifest['schema_version'],operation='check',
        baseline_commit=manifest['baseline_commit'],baseline_tree=manifest['baseline_tree'],
        manifest_sha256=digest(m.stdout),source_sha256=digest(src),source_b64=base64.b64encode(src).decode())).encode()
count=0
with tempfile.TemporaryDirectory() as td:
    p=pathlib.Path(td)/"contextual.sic"
    for name,becomes,args,gap,loop in itertools.product(["renewing","Renewing","RENEWING","rEnEwInG"],["BECOMES","becomes","BeCoMeS"],[False,True],["\n","\n\n","\n \n"],[False,True]):
        work="WORK P WITH SIGIL value AS INTEGER:\n SAY: value\nCEASE WORK.\n" if args else "WORK P:\n SAY: 7\nCEASE WORK.\n"
        call=" SUMMON WORK P"+(" WITH SIGIL "+name if args else "")
        body=call+gap+" "+name+" "+becomes+" 8\n"
        if loop: body=" REPEAT WHILE "+name+" IS LESS THAN 8:\n"+body+" CEASE REPEAT\n"
        src=(head+work+"WORK MAIN:\n SIGIL "+name+" BE 7\n"+body+" SAY: "+name+"\nCEASE WORK.\n").encode()
        p.write_bytes(src)
        run=proc("run",p); check=proc("analyze","--canonical",p); aic=proc("aic","check",raw=request(src))
        assert (run.returncode,run.stdout,run.stderr)==(0,b"7\n8\n",b""),(name,args,gap,loop,run)
        assert (check.returncode,check.stdout,check.stderr)==(0,b"canonical analyze OK works=2\n",b"")
        j=json.loads(aic.stdout)
        assert aic.returncode==0 and not aic.stderr and j['status']=='check_passed' and j['work_count']==2 and j['source_sha256']==digest(src) and 'diagnostic' not in j
        count+=1
    # Deliberate malformed same-line clause must remain rejected.
    p.write_text(head+"WORK P:\n SAY: 7\nCEASE WORK.\nWORK MAIN:\n SIGIL renewing BE 7\n SUMMON WORK P renewing BECOMES 8\nCEASE WORK.\n")
    check=proc("analyze","--canonical",p)
    assert check.returncode==1 and b"expected OBSERVATIONS after RENEWING" in check.stderr,check
assert count==144
print("RENEWAL_CONTEXTUAL_CLI_AIC_PASS 144; malformed same-line refused")
