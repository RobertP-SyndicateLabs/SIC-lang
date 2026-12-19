from fractions import Fraction
from pathlib import Path
import json,math,random,statistics as stats,subprocess,sys
U=27720
def exact(case):
    d=json.loads(Path("fixtures",case+".json").read_text())
    total=0
    for cap,num,den,*_ in d[1:d[0]+1]:
        ask=num*(U//den)
        if cap*U-ask >= 3*U//2 and total+ask<=320*U:total+=ask
    g=math.gcd(total,U)
    return f"{total//g}/{U//g}\n"
cases=("small","medium","large")
langs={"SIC baseline":["./warm-base-bin"],"SIC candidate":["./warm-num-bin"],"Go":["./warm-go-bin"],"Python":[sys.executable,"warm_python.py"]}
r=random.Random(69837)
out=[]
for block in range(11):
    jobs=[(k,l) for k in cases for l in langs]
    r.shuffle(jobs)
    for k,l in jobs:
        file=str(Path("fixtures",k+(".sic" if l.startswith("SIC") else ".json")))
        p=subprocess.run([*langs[l],file,exact(k),"12"],capture_output=True,check=True,timeout=25)
        values=json.loads(p.stdout)
        assert len(values)==12
        out.extend(dict(case=k,runtime=l,block=block,ns=ns) for ns in values)
Path("policy-warm-raw.json").write_text(json.dumps(out,indent=1))
for k in cases:
    parts=[]
    for l in langs:
        ms=[x["ns"]/1e6 for x in out if x["case"]==k and x["runtime"]==l]
        q=stats.quantiles(ms,n=4)
        parts.append(f"{l}: {stats.median(ms):.3f} ms (middle half {q[0]:.3f}–{q[2]:.3f})")
    print(k,"; ".join(parts))
