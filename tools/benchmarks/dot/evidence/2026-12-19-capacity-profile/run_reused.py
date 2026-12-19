import argparse
import json
import math
from pathlib import Path
import random
import statistics
import subprocess
import sys
import time

D = Path(__file__).resolve().parent.parent/"2026-12-19-capacity-policy"
OLD = D.parent/"2026-12-18-cumulative"
sys.dont_write_bytecode = True
sys.path.insert(0,str(OLD))
from policy import release, Refused

U = 27720
MODES = ("sic-old","sic-scaled","go-rat","go-scaled","py-rat","py-scaled")
TIMED = ("small","medium","large","late-wide-denial")

def noninteger(token):
    raise ValueError(token)

def parse(raw):
    return json.loads(raw,parse_constant=noninteger,parse_float=noninteger)

def ints(z,n):
    return type(z) is list and len(z)>=n and all(type(x) is int for x in z[:n])

def policy_units(batch):
    if not ints(batch,1): raise Refused("input_shape")
    count=batch[0]
    if not 0<=count<=512: raise Refused("batch_budget")
    committed=0
    for i in range(1,count+1):
        if i>=len(batch) or not ints(batch[i],3): raise Refused("input_shape")
        cap,num,den=batch[i][:3]
        if not (0<=cap<=512 and 0<=num<=6144 and 1<=den<=12): raise Refused("row_range")
        ask=num*(U//den)
        if cap*U-ask>=41580 and committed+ask<=8870400: committed+=ask
    return committed

def oracle(raw):
    try: batch=parse(raw)
    except ValueError: return ("invalid_json","")
    try: total=policy_units(batch)
    except Refused as exc: return (str(exc),"")
    common=math.gcd(total,U)
    return ("ok",f"{total//common}/{U//common}\n")

def python_result(mode,raw):
    try: batch=parse(raw)
    except ValueError: return ("invalid_json","")
    try:
        if mode=="py-rat":
            v=release(batch)
            return ("ok",f"{v.numerator}/{v.denominator}\n")
        v=policy_units(batch)
        g=math.gcd(v,U)
        return ("ok",f"{v//g}/{U//g}\n")
    except Refused as exc: return (str(exc),"")

def corpus():
    r=random.Random(205331815)
    raws={p.stem:p.read_text().strip() for p in sorted((OLD/"fixtures").glob("*.json"))}
    def encode(z): return json.dumps(z,separators=(",",":"))
    for i in range(64):
        n=r.choice((1,3,7,17,96,128,320,512))
        z=[n]+[[r.randrange(513),r.randrange(6145),r.randrange(1,13)] for _ in range(n)]
        if i%4!=0: z[-1]=r.choice(([3,5,0],[2,3,13],None,[2,"3",3],[2,3.0,3]))
        raws[f"holdout-{i:02d}"]=encode(z)
    raws["late-wide-denial"]=encode([512]+[[64,1,12]]*511+[[7,1,0]])
    raws["zero-negative-lexeme"]='[-0]'
    raws["ignored-tail"]='[1,[128,3,11],["ignored"]]'
    raws["reserve-exact"]='[1,[3,3,2]]'
    raws["quota-exact"]='[3,[512,319,1],[8,3,2],[8,2,2]]'
    raws["decimal-token"]='[1,[8,1.0,3]]'
    raws["exponent-token"]='[1,[8,1e0,3]]'
    return raws

def go_call(probe,mode,cases,samples=0):
    p=subprocess.run([probe],input=json.dumps(dict(Mode=mode,Cases=cases,Samples=samples)),
                     text=True,capture_output=True,check=True,timeout=60)
    return json.loads(p.stdout)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--exe",required=True)
    p.add_argument("--reuse-template",type=Path)
    p.add_argument("--blocks",type=int,default=13)
    p.add_argument("--qualify-only",action="store_true")
    a=p.parse_args()
    probe=str(Path(a.exe).resolve(strict=True))
    raws=corpus()
    oracle_map={name:oracle(raw) for name,raw in raws.items()}
    assert oracle_map["reserve-exact"]==("ok","3/2\n")
    assert oracle_map["quota-exact"]==("ok","320/1\n")
    assert oracle_map["late-wide-denial"]==("row_range","")
    templates={"sic-old":(OLD/"policy.sic.in").read_text(),"sic-scaled":(D/"scaled.sic.in").read_text()}
    if a.reuse_template:
        templates["sic-old"]=templates["sic-scaled"]
        templates["sic-scaled"]=a.reuse_template.read_text()
    def case(name, mode, cancel=False, poll=0):
        raw=raws[name]
        source=templates[mode].replace("@INPUT@",json.dumps(raw)) if mode in templates else ""
        return {"Name":name,"Raw":raw,"Source":source,"Cancel":cancel,"Poll":poll}
    def check(name,mode,status,out):
        assert (status,out)==oracle_map[name],(name,mode,(status,out),oracle_map[name])
    full={}
    for mode in MODES:
        if mode.startswith("py"):
            for name,raw in raws.items(): check(name,mode,*python_result(mode,raw))
        else:
            tests=[case(n,mode) for n in raws]
            got=go_call(probe,mode,tests)
            assert len(got)==len(tests)
            for n,row in zip(raws,got):
                check(n,mode,row["Status"],row["Output"])
                if mode in templates:
                    assert (not row["Diagnostic"])==(row["Status"]=="ok"),(mode,n,row)
            if mode in templates:
                denial=go_call(probe,mode,[case("large",mode,True)])[0]
                assert denial["Status"]=="canceled" and not denial["Output"],(mode,denial)
                full[mode]={n:row["Diagnostic"] for n,row in zip(raws,got) if row["Diagnostic"]}
                for poll in (3500,9000):
                    fault=go_call(probe,mode,[case("large",mode,poll=poll)])[0]
                    assert fault["Status"]=="canceled" and not fault["Output"] and "C1-R018" in fault["Diagnostic"],(mode,poll,fault)
                    full[mode][f"cancellation-poll-{poll}"]=fault["Diagnostic"]
    successes=sum(v[0]=="ok" for v in oracle_map.values())
    print(f"PASS {len(raws)} cases x {len(MODES)} lanes: {successes} successful, {len(raws)-successes} refusals per lane; 6 SIC host-cancellation checks",flush=True)
    Path("capacity-diagnostics.json").write_text(json.dumps(full,indent=1)+"\n")
    if a.qualify_only:return
    data=[]
    r=random.Random(20261219657)
    for block in range(a.blocks):
        jobs=[(n,m) for n in TIMED for m in MODES];r.shuffle(jobs)
        for name,mode in jobs:
            if mode.startswith("py"):
                actual=[]
                for i in range(-2,7):
                    start=time.perf_counter_ns()
                    result=python_result(mode,raws[name])
                    ns=time.perf_counter_ns()-start
                    check(name,mode,*result)
                    if i>=0:actual.append(ns)
            else:
                row=go_call(probe,mode,[case(name,mode)],7)[0]
                check(name,mode,row["Status"],row["Output"])
                actual=row["Ns"]
            assert len(actual)==7 and all(ns>0 for ns in actual)
            data.extend((name,mode,block,ns) for ns in actual)
    Path("capacity-raw.json").write_text(json.dumps({"columns":["case_index","mode_index","block","ns"],"cases":TIMED,"modes":MODES,"rows":[(TIMED.index(n),MODES.index(m),i,ns) for n,m,i,ns in data]},separators=(",",":"))+"\n")
    for name in TIMED:
        def dt(mode,block=None):
            return statistics.median(ns for n,m,i,ns in data if n==name and m==mode and (block is None or i==block))
        print(name,"; ".join(f"{m}: {dt(m)/1e6:.3f} ms" for m in MODES))
        for mode,base in (("sic-scaled","sic-old"),("sic-scaled","go-scaled"),("sic-scaled","py-scaled")):
            v=[100*(dt(mode,i)/dt(base,i)-1) for i in range(a.blocks)]
            print(f"  {mode} vs {base}: {statistics.median(v):+.2f}% paired, {sum(x<0 for x in v)}/{len(v)} wins")
if __name__=="__main__":
    main()
