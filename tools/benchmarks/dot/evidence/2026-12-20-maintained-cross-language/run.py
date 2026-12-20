import csv
import json
import os
from pathlib import Path
import random
from statistics import median
import subprocess
import sys
import time

here = Path(__file__).resolve().parent
sys.path.insert(0, str(here.parent/"2026-12-19-policy-contract"))
import run as contract

work = Path(sys.argv[1]).resolve(strict=True)
env = {k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_")}
def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)
row_template = (here.parent/"2026-12-19-capacity-policy/scaled.sic.in").read_text()
anchor="    REPEAT WHILE i <= count:\n"
require(row_template.count(anchor)==1, "wrong row template")
row_template=row_template.replace(anchor, anchor+"""        DISCERN i > @ROW_LIMIT@:
            RAISE OMEN "row_work_budget"
        CEASE DISCERN
""")
corpus=contract.h.corpus()
policy={}
for name,(key,limit) in {
    "capacity-512":("large",512), "capacity-8":("small",512),
    "refuse-17":("large",17), "invalid-last":("late-wide-denial",512),
}.items():
    payload=work/(name+".json")
    source=work/(name+".sic")
    data=corpus[key]
    payload.write_text(data)
    source.write_text(row_template.replace("@INPUT@",json.dumps(data)).replace("@ROW_LIMIT@",str(limit)))
    policy[name]=(payload,source,limit,contract.expected(data,limit))

def checksum_expected(n):
    # Independent integer recurrence reduced once rather than after each step.
    value=37
    for i in range(n):
        value=17*value+i
    return f"{value%1000003}\n"

checksum={}
for n in (0,25000):
    source=here.parent/f"2026-12-18-cumulative/sentinels/cases/checksum-{n}.sic"
    checksum[f"checksum-{n}"]=(source,n,checksum_expected(n))

sic=("gate-h","pre-stack","candidate")
groups={}
for case in policy:
    groups[("fresh",case)]=(*sic,"python","go")
    groups[("warm",case)]=tuple(l+"-"+mode for l in sic for mode in ("full","prepared"))+("python","go")
for case in checksum:
    groups[("fresh",case)]=("candidate","python","go","c","node")
    if case!="checksum-0":
        groups[("warm",case)]=("candidate-full","candidate-prepared","python","go","c","node")

def command(phase,case,lane):
    rounds="0" if phase=="fresh" else "7"
    if case in policy:
        payload,source,limit,(status,out)=policy[case]
        if lane=="python":
            cmd=[sys.executable,"-B",str(work/"python-policy.py"),str(payload),str(limit),rounds]
        elif lane=="go":
            cmd=[str(work/"go-policy"),str(payload),str(limit),rounds]
    else:
        source,n,out=checksum[case]
        status="ok"
        match lane:
            case "python": cmd=[sys.executable,"-B",str(here/"checksum.py"),str(n),rounds]
            case "node": cmd=["node",str(here/"checksum.mjs"),str(n),rounds]
            case "go" | "c": cmd=[str(work/(lane+"-checksum")),str(n),rounds]
    if lane not in ("python","go","c","node"):
        if phase=="fresh":
            cmd=[str(work/(lane+"-cli")),"run",str(source)]
        else:
            base,mode=lane.rsplit("-",1)
            cmd=[str(work/(base+"-warm")),str(source),rounds,mode]
    return cmd,status,out

def call(phase,case,lane):
    cmd,status,out=command(phase,case,lane)
    t=time.perf_counter_ns()
    p=subprocess.run(cmd,env=env,text=True,capture_output=True,stdin=subprocess.DEVNULL,timeout=40)
    ns=time.perf_counter_ns()-t
    if phase=="fresh":
        if status=="ok":
            valid=p.returncode==0 and not p.stderr
        elif lane in sic:
            valid=p.returncode==1 and "C1-R008" in p.stderr and status in p.stderr
        else:
            valid=p.returncode==1 and p.stderr.strip()==status
        require(valid and p.stdout==out,(phase,case,lane,p))
        return [ns]
    require(p.returncode==0 and not p.stderr,(phase,case,lane,p))
    measured=json.loads(p.stdout)
    require(measured["output"]==out,(phase,case,lane,measured))
    if case in policy or lane.startswith("candidate-"):
        require(measured["status"]==status,(phase,case,lane,measured))
    if lane not in ("python","go","c","node"):
        require((measured["diagnostic"]=="<nil>")==(status=="ok"),(phase,case,lane,measured))
    values=measured["ns"]
    require(len(values)==7 and all(type(x) is int and x>0 for x in values),(phase,case,lane,measured))
    return values

for (phase,case),lanes in groups.items():
    for lane in lanes:
        call(phase,case,lane)
print("PASS all timed entry points against independent expected results",flush=True)
rng=random.Random(904130)
blocks=21
lookup={}
with (work/"timings.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("block","phase","case","lane",*(f"ns{i+1}" for i in range(7))))
    for i in range(blocks):
        tasks=[(phase,case,lane) for (phase,case),lanes in groups.items() for lane in lanes]
        rng.shuffle(tasks)
        for phase,case,lane in tasks:
            values=call(phase,case,lane)
            writer.writerow((i,phase,case,lane,*values))
            lookup[i,phase,case,lane]=median(values)
        f.flush()
        if (i+1)%7==0:
            print(f"Completed {i+1}/{blocks} shuffled timing blocks",flush=True)
for (phase,case),lanes in groups.items():
    lanevals={l:[lookup[i,phase,case,l] for i in range(blocks)] for l in lanes}
    print(f"{phase} {case}: "+"; ".join(f"{l} {median(x)/1e6:.4f} ms" for l,x in lanevals.items()))
    test="candidate" if phase=="fresh" else "candidate-prepared"
    for against,vals in lanevals.items():
        if against==test:
            continue
        ds=[100*(a/b-1) for a,b in zip(lanevals[test],vals)]
        rr=random.Random(32291)
        k=sorted(median(rr.choices(ds,k=blocks)) for _ in range(10000))
        print(f"  {test} vs {against}: {median(ds):+.2f}% [{k[250]:+.2f}%, {k[9750]:+.2f}%], {sum(x<0 for x in ds)}/{blocks} wins")
