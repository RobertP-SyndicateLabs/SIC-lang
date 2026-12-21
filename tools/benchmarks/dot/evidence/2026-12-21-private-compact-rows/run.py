import csv, os, random, re, statistics, subprocess, sys
from pathlib import Path

w = Path(sys.argv[1]).resolve(strict=True)
root = Path(sys.argv[2]).resolve(strict=True)
cpus = list(map(int,sys.argv[3:]))
if len(cpus)!=3 or len(set(cpus))!=3 or not set(cpus)<=os.sched_getaffinity(0):
    raise ValueError("provide three allowed, distinct CPU IDs")
env = {k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_") and k!="GODEBUG"}
env.update(GOMAXPROCS="1", SIC_ROW_PROFILE_FIXTURES=str(w/"fixtures.json"), SIC_CAPACITY_PROFILE_ROOT=str(root))
lanes = ("base","layout","private")
cases = {"policy-512":("BenchmarkDotRowProfile",{"SIC_ROW_PROFILE_LIMIT":"512","SIC_ROW_PROFILE_PHASE":"prepared"}),
         "policy-128-stop":("BenchmarkDotRowProfile",{"SIC_ROW_PROFILE_LIMIT":"128","SIC_ROW_PROFILE_PHASE":"prepared"}),
         "checksum-25000":("BenchmarkDotSmallIntSentinel",{"SIC_SMALL_SENTINEL":"checksum-25000"}),
         "governed-12000":("BenchmarkDotSmallIntSentinel",{"SIC_SMALL_SENTINEL":"governed-12000"})}
med = statistics.median
rows = {}
with (w/"raw.csv").open("x",newline="") as f:
    out = csv.writer(f,lineterminator="\n")
    out.writerow(["session","cpu","block","case","lane","n","ns_op","bytes_op","allocs_op"])
    for session,cpu in enumerate(cpus,1):
        os.sched_setaffinity(0,{cpu})
        rng = random.Random(622731+cpu)
        jobs = [(case,lane) for case in cases for lane in lanes]
        for block in range(-1,13):
            rng.shuffle(jobs)
            for case,lane in jobs:
                bench,extra=cases[case]
                p=subprocess.run([str(w/f"{lane}.test"),"-test.run=^$",
                    f"-test.bench=^{bench}$","-test.benchtime=75ms"],env=env|extra,capture_output=True,text=True,timeout=30,check=True)
                m=re.search(rf"^{bench}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$", p.stdout,re.M)
                if not m:
                    raise RuntimeError((lane,case,p.stdout,p.stderr))
                if block>=0:
                    n,ns,b,a=m.groups()
                    rows[session,block,case,lane]=(float(ns),int(b),int(a))
                    out.writerow([session,cpu,block,case,lane,n,ns,b,a])
        print(f"Session {session}: CPU {cpu}; 13 blocks", flush=True)

print(f"{len(rows)} samples")
rng=random.Random(64123)
for case in cases:
    print(case)
    for lane in lanes:
        v=[rows[s,b,case,lane] for s in (1,2,3) for b in range(13)]
        print(f"  {lane}: {med(x[0] for x in v)/1e6:.4f} ms; {med(x[1] for x in v)} B/op; {med(x[2] for x in v)} allocs/op")
    for test,base in (("layout","base"),("private","base"),("private","layout")):
        d=[[100*(rows[s,b,case,test][0]/rows[s,b,case,base][0]-1) for b in range(13)] for s in (1,2,3)]
        ci=sorted(med([med(rng.choices(g,k=len(g))) for g in d]) for _ in range(5000))
        print(f"  {test} vs {base}: {med(map(med,d)):+.2f}% [{ci[125]:+.2f}%, {ci[4874]:+.2f}%]; session medians "
              + " ".join(f"{med(g):+.2f}%" for g in d))
