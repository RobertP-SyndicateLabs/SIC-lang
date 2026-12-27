"""Replay the frozen 134 FR.1 cases; change only three COV.1 opt-in outcomes."""
import json, pathlib, subprocess, sys, tempfile
fr=pathlib.Path(sys.argv[1]).resolve(strict=True)
summary="FR1_COMBINED_CLI_DIFFERENTIAL pairs=134 identical=129 intended_fr1=2 intended_cov1=3"
original=(fr/"new-cli-expected.jsonl").read_text().splitlines()
assert len(original)==135 and original[-1]=="FR1_CLI_DIFFERENTIAL 134 exact process comparisons: 132 unchanged; 2 intentional TEXT(FRACTION) admissions"
rows=[json.loads(s) for s in original[:-1]]
# Qualification evidence fixes the exact source/argument and old refusal,
# and independently derives expected values from signed magnitude division.
names={
 "Runic-division-excluded":("division.sic","DIVIDE",-17,5),
 "Runic-division-zero-excluded":("division-zero.sic","DIVIDE",-17,0),
 "Runic-remainder-excluded":("remainder.sic","REMAINDER",-17,5),
}
seen=set()
for r in rows:
    name=r["name"]
    if name not in names:continue
    file,op,a,b=names[name]
    assert r["argv"]==["runic",file,"Compute",str(a),str(b)]
    assert r["baseline"]==r["candidate"]=={"status":1,"stdout":"","stderr":f"[SIC] Runic preview: R.1 unsupported: operator {op}\n"}
    if b==0:
        # Exact qualified canonical zero-divisor location and existing Runic prefix.
        want={"status":1,"stdout":"","stderr":f"[SIC] Runic preview: {file}:7:8: C1-R010: INTEGER division by zero\n"}
    else:
        q=abs(a)//abs(b)
        if (a<0)!=(b<0):q=-q
        n=q if op=="DIVIDE" else a-b*q
        want={"status":0,"stdout":str(n)+"\n","stderr":""}
    r["candidate"]=want
    seen.add(name)
assert seen==set(names)
changed={r["name"] for r in rows if r["baseline"]!=r["candidate"]}
assert changed==set(names)|{"fraction-TEXT-CHECK","fraction-TEXT-run"}
if len(sys.argv)==2:
    for r in rows:print(json.dumps(r))
    print(summary)
    raise SystemExit(0)
base,candidate=(pathlib.Path(p).resolve(strict=True) for p in sys.argv[2:4])
contract=json.loads(pathlib.Path(sys.argv[4]).read_text())
def run(exe,args,cwd):
    pr=subprocess.run([str(exe),*args],cwd=cwd,stdin=subprocess.DEVNULL,capture_output=True,timeout=20)
    return {"status":pr.returncode,"stdout":pr.stdout.decode(),"stderr":pr.stderr.decode()}
with tempfile.TemporaryDirectory() as d:
    d=pathlib.Path(d)
    for p in (fr/"fixtures").glob("*.sic"): (d/p.name).write_bytes(p.read_bytes())
    for case in contract["cases"]:
        file=case["id"]+".sic"
        (d/file).write_text(contract["manuscript_header"]+case["body"]+contract["manuscript_footer"])
    assert len(contract["cases"])==48
    for r in rows:
        snapshots={p:p.read_bytes() for p in d.glob("*.sic")}
        a=run(base,r["argv"],d); c=run(candidate,r["argv"],d)
        actual=dict(name=r["name"],argv=r["argv"],baseline=a,candidate=c)
        print(json.dumps(actual),flush=True)
        assert all(p.read_bytes()==v for p,v in snapshots.items()),r["name"]
        assert actual==r,(r["name"],actual,r)
print(summary)
