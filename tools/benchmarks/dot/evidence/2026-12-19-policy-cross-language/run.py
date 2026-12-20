import csv
import json
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys
import time

d = Path(__file__).resolve().parent
sys.path.insert(0, str(d.parent / "2026-12-19-policy-contract"))
import run as c

w = Path(sys.argv[1]).resolve(strict=True)
h = c.h
template = (d.parent/"2026-12-19-capacity-policy/scaled.sic.in").read_text()
anchor = "    REPEAT WHILE i <= count:\n"
h.require(template.count(anchor) == 1, "missing loop")
template = template.replace(anchor, anchor + '''        DISCERN i > @ROW_LIMIT@:
            RAISE OMEN "row_work_budget"
        CEASE DISCERN
''')
corpus = h.corpus()
jobs = {"8-rows":("small",512),"512-rows":("large",512),
        "refuse-after-17":("large",17),"invalid-last-row":("late-wide-denial",512)}
cases = {}
for key,(case,allowance) in jobs.items():
    raw = corpus[case]
    source = template.replace("@ROW_LIMIT@",str(allowance)).replace("@INPUT@",json.dumps(raw))
    payload, manuscript = w/(key+".json"),w/(key+".sic")
    payload.write_text(raw)
    manuscript.write_text(source)
    cases[key] = (payload, manuscript, allowance, c.expected(raw,allowance))
sic = ("gate-h","stable","plan")
cold = (*sic,"python","go")
warm = tuple(l+"-"+mode for l in sic for mode in ("full","prepared")) + ("python","go")

def command(lane, phase, case):
    payload, source, n, expected = cases[case]
    if lane == "python":
        return [sys.executable,"-B",str(w/"python-policy.py"),str(payload),str(n),"0" if phase=="cold" else "7"]
    if lane == "go":
        return [str(w/"go-policy"),str(payload),str(n),"0" if phase=="cold" else "7"]
    if phase=="cold":
        return [str(w/(lane+"-cli")),"run",str(source)]
    base,kind=lane.rsplit("-",1)
    return [str(w/(base+"-warm")),str(source),"7",kind]

def call(lane,phase,case):
    cmd=command(lane,phase,case)
    expected_status, expected_out = cases[case][3]
    env = os.environ | {"SIC_DOT_GUARD_PLAN": "plan" if lane.startswith("plan") else "off"}
    start=time.perf_counter_ns()
    p=subprocess.run(cmd,env=env,text=True,capture_output=True,timeout=45)
    elapsed=time.perf_counter_ns()-start
    if phase=="cold":
        h.require(p.stdout==expected_out,(lane,case,p.stdout,expected_out))
        if expected_status=="ok":
            h.require(p.returncode==0 and p.stderr=="",(lane,case,p.returncode,p.stderr))
        elif lane in sic:
            h.require(p.returncode!=0 and "C1-R008" in p.stderr and expected_status in p.stderr,(lane,case,p.returncode,p.stderr))
        else:
            h.require(p.returncode==1 and p.stderr.strip()==expected_status,(lane,case,p.returncode,p.stderr))
        return [elapsed]
    h.require(p.returncode==0 and p.stderr=="",(lane,case,p.returncode,p.stderr))
    data=json.loads(p.stdout)
    h.require((data["status"],data["output"])==(expected_status,expected_out),(lane,case,data))
    h.require(len(data["ns"])==7 and all(type(t) is int and t>0 for t in data["ns"]),(lane,case,data))
    if lane not in ("go","python"):
        h.require((data["diagnostic"]=="<nil>")==(expected_status=="ok"),(lane,case,data))
    return data["ns"]

for phase,lanes in (("cold",cold),("warm",warm)):
    for key in jobs:
        for lane in lanes:
            call(lane,phase,key)
print("PASS all timed entry points, all four exact-result/refusal cases",flush=True)
blocks=21
rng=random.Random(905031)
raw=[]
for b in range(blocks):
    order=[(phase,k,l) for phase,lanes in (("cold",cold),("warm",warm))
           for k in jobs for l in lanes]
    rng.shuffle(order)
    for phase,k,l in order:
        ns=call(l,phase,k)
        raw.append((b,phase,k,l,*ns))
with (w/"raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("block","phase","case","lane",*(f"ns{i+1}" for i in range(7))))
    writer.writerows(raw)
lookup={r[:4]: median(r[4:]) for r in raw}
for phase,lanes in (("cold",cold),("warm",warm)):
    for key in jobs:
        def med(l): return median(lookup[b,phase,key,l] for b in range(blocks))/1e6
        print(f"{phase} {key} ({cases[key][3][0]}): "+"; ".join(f"{l} {med(l):.3f} ms" for l in lanes))
        pairs=(("plan","stable"),("plan","python"),("plan","go")) if phase=="cold" else (
             ("plan-full","stable-full"),("plan-prepared","stable-prepared"),("plan-prepared","python"),("plan-prepared","go"))
        for first, second in pairs:
            ratios=[100*(lookup[b,phase,key,first]/lookup[b,phase,key,second]-1) for b in range(blocks)]
            rr=random.Random(62578)
            boot=sorted(median(rr.choices(ratios,k=blocks)) for _ in range(10000))
            print(f"  {first} vs {second}: {median(ratios):+.2f}% [{boot[250]:+.2f}%, {boot[9750]:+.2f}%], {sum(x<0 for x in ratios)}/{blocks} wins")
