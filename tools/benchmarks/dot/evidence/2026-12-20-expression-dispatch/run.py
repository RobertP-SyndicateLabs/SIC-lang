import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w=Path(sys.argv[1]).resolve(strict=True)
cores=[int(arg) for arg in sys.argv[2:]]
if len(cores)!=3 or len(set(cores))!=3 or not set(cores)<=os.sched_getaffinity(0):
    raise ValueError("three distinct permitted CPU IDs required")
clean={k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_")}
lanes={"baseline":("base",None), "plan-only":("plan-only",None), "always":("always",None), "expression":("expression",None)}
jobs={
    "prepared":("BenchmarkDotRowProfile","prepared"),
    "full":("BenchmarkDotRowProfile","full"),
    "checksum-25000":("BenchmarkDotSmallIntSentinel","full"),
    "governed-12000":("BenchmarkDotSmallIntSentinel","full"),
    "check":("BenchmarkDotRowProfile","check"),
}
def run(cpu,lane,args,extra):
    file,flag=lanes[lane]
    env=clean|{"GOMAXPROCS":"1"}|extra
    if flag is not None:
        env["SIC_DOT_ROW_CONTROL"]=flag
    r=subprocess.run(["taskset","-c",str(cpu),str(w/f"{file}.test"),*args],
                     env=env,check=True,text=True,capture_output=True,timeout=40)
    return r.stdout
reference=None
for lane in lanes:
    s=run(cores[0],lane,["-test.run=^TestH8GSourceFingerprints$","-test.v"],{})
    exact=[q for q in s.splitlines() if q.startswith("SOURCE_PARITY ")]
    if len(exact)!=36 or (reference is not None and exact!=reference):
        raise RuntimeError((lane,"fingerprint mismatch",exact))
    reference=exact
print("36 source execution fingerprints match in all four lanes",flush=True)

schedule=cores
for session,cpu in enumerate(schedule,1):
    rng=random.Random(72327+137*session)
    secondary=set(rng.sample(range(21),9))
    with (w/f"session-{session}.csv").open("w",newline="") as f:
        writer=csv.writer(f,lineterminator="\n")
        writer.writerow(("session","cpu","block","workload","lane","iterations","ns/op","B/op","allocs/op"))
        for block in range(-1,21):
            cases=tuple(jobs) if block in secondary or block==-1 else ("prepared",)
            order=[(case,lane) for case in cases for lane in lanes]
            rng.shuffle(order)
            for case,lane in order:
                bench,phase=jobs[case]
                text=run(cpu,lane,["-test.run=^$",f"-test.bench=^{bench}$","-test.benchtime=50ms"],
                         {"SIC_ROW_PROFILE_PHASE":phase,"SIC_ROW_PROFILE_LIMIT":"512","SIC_SMALL_SENTINEL":case})
                pattern=rf"^{bench}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$"
                m=re.search(pattern,text,re.M)
                if not m:
                    raise RuntimeError((session,block,case,lane,text))
                if block>=0:
                    writer.writerow((session,cpu,block,case,lane,*m.groups()))
    print(f"session {session}/3 complete (CPU {cpu})",flush=True)
