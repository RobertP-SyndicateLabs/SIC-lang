#!/usr/bin/env python3
"""Actual process tests: no external actions, actual host memory, explicit preview only."""
import base64,hashlib,json,pathlib,re,subprocess,sys,tempfile
base,candidate=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:])
def run(sic,args,stdin=None):
    return subprocess.run([str(sic),*map(str,args)],input=stdin,capture_output=True,timeout=40)
def aic(sic,source,expected):
    p=run(sic,["aic","capabilities"]);assert p.returncode==0 and not p.stderr
    m=json.loads(p.stdout)
    q=dict(schema_version=m["schema_version"],operation="check",baseline_commit=m["baseline_commit"],baseline_tree=m["baseline_tree"],manifest_sha256=hashlib.sha256(p.stdout).hexdigest(),source_sha256=hashlib.sha256(source).hexdigest(),source_b64=base64.b64encode(source).decode())
    r=run(sic,["aic","check"],json.dumps(q).encode())
    assert r.returncode==(0 if expected else 1),r.stdout
    assert json.loads(r.stdout)["status"]==("check_passed" if expected else "check_refused")
source=(pathlib.Path(__file__).parent/"monitor.sic").read_text().replace('    OTHERWISE:\n        SAY: "NOT ENOUGH MEMORY"\n','')
assert "OTHERWISE" not in source
with tempfile.TemporaryDirectory() as d:
    p=pathlib.Path(d)/"one-sided.sic"
    for name,threshold,wait,visible in [("true",0,0,True),("false",10**50,0,False),("after-expiry",10**50,6,False)]:
        src=source.replace("threshold BE 300000",f"threshold BE {threshold}").replace("AWAIT 1 SECONDS",f"AWAIT {wait} SECONDS")
        p.write_text(src)
        a=run(base,["analyze","--canonical",p]); assert a.returncode==1 and b"OTHERWISE" in a.stderr
        b=run(candidate,["analyze","--canonical",p]); assert b.returncode==0 and not b.stderr
        aic(base,p.read_bytes(),False);aic(candidate,p.read_bytes(),True)
        q=run(candidate,["renewal-preview",p]); assert q.returncode==0 and not q.stderr,q.stderr
        r=json.loads(q.stdout)
        assert r["steps"]==97 and r["generations"]==4
        rows=r["events"]
        assert len(rows)==(8 if visible else 5),rows
        assert rows[-1]["text"]=="DONE" and rows[-1]["deadline"] is None
        assert sum(e["text"]=="STARTING BIG JOB" for e in rows)==(3 if visible else 0)
        assert 'NOT ENOUGH MEMORY' not in q.stdout.decode()
        for e in rows[:-1]:
            assert e["deadline"] is not None and e["accepted"]<e["deadline"],e
        samples=[int(e["text"].split(": ")[1]) for e in rows if e["text"].startswith("free memory (kB): ")]
        assert len(samples)==4 and all((x>threshold)==visible for x in samples[1:])
        for cmd in [["run",p],["stream",p],["runic",p,"Reassess",str(threshold)],["runic-nested",p,"Reassess",str(threshold)]]:
            q=run(candidate,cmd,b"{}\n")
            assert q.returncode!=0 and not q.stdout and b"renewal manuscript" in q.stderr,(cmd,q.returncode,q.stdout,q.stderr)
        print("FRESH8_CLI_PASS",name,"steps=97 generations=4 events="+str(len(rows)),"four_routes_refused")
    p.write_text('LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Ordinary.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n SIGIL x BE 0\n DISCERN x IS GREATER THAN 1:\n  SAY: 1 / 0\n CEASE DISCERN\n SAY: "DONE"\nCEASE WORK.\n')
    a,b=[run(sic,["run",p]) for sic in (base,candidate)]
    assert (a.returncode,a.stdout,a.stderr)==(b.returncode,b.stdout,b.stderr)==(0,b"DONE\n",b"")
    print("FRESH8_ORDINARY_UNCHANGED")
