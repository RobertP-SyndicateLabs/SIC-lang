from pathlib import Path
from statistics import median
import csv, hashlib, json, os, random, re, subprocess, sys, time

w,d = (Path(v).resolve(strict=True) for v in sys.argv[1:3])
managed=sys.argv[3:]==["android-managed"]
if managed:
    cores=[None]*3
else:
    cores=list(map(int,sys.argv[3:]))
    if len(cores)!=3 or len(set(cores))!=3 or not set(cores)<=os.sched_getaffinity(0):
        raise ValueError("provide three distinct allowed CPUs, or android-managed")

env = {k:v for k,v in os.environ.items() if not k.startswith(("SIC_DOT_","R0_")) and k not in ("GODEBUG","GOFLAGS")}
fixtures=w/"fixtures"
env.update(GOMAXPROCS="1",R0_FIXTURES=str(fixtures))
oracle=json.loads((fixtures/"oracle.json").read_text())
if oracle != json.loads((d/"fixture-lock.json").read_text()):
    raise RuntimeError("fixture inventory/digest/oracle differs from lock")
stderr=(d/"policy-128-stop.stderr.txt").read_bytes()
fresh=("checksum-0","policy-512","policy-128-stop")
warm=("policy-512","policy-128-stop","checksum-25000","decision-25000","exact-12000",
      "governed-12000","wide-4096","capture-12000")
jobs=[("fresh",name) for name in fresh]+[("prepared",name) for name in warm]+[("check","policy-512"),("full","policy-512")]

def sample(phase,name):
    if phase=="fresh":
        want=oracle[name]
        t=time.perf_counter_ns()
        p=subprocess.run([str(w/"sic-canonical"),"run",f"{name}.sic"],env=env,cwd=fixtures,
                         stdin=subprocess.DEVNULL,capture_output=True,timeout=15)
        ns=time.perf_counter_ns()-t
        expected=(0,want["output"].encode(),b"") if want["status"]=="ok" else (1,b"",stderr)
        if (p.returncode,p.stdout,p.stderr)!=expected:
            raise RuntimeError((name,p.returncode,p.stdout,p.stderr))
        return (1,ns,"","")
    result=subprocess.check_output([str(w/"canonical.test"),"-test.run=^$",
                       "-test.bench=^BenchmarkRunicR0$","-test.benchtime=85ms"],
                       env=env|{"R0_CASE":name,"R0_PHASE":phase},text=True,timeout=25)
    m=re.search(r"^BenchmarkRunicR0(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$",result,re.M)
    if not m:
        raise RuntimeError((name,phase,result))
    return m.groups()

for name,want in oracle.items():
    if hashlib.sha256((fixtures/f"{name}.sic").read_bytes()).hexdigest()!=want["source_sha256"]:
        raise RuntimeError(f"fixture drift: {name}")
rows={}
with (w/"r0-raw.csv").open("x",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(["session","cpu","block","phase","workload","n","ns_op","bytes_op","allocs_op"])
    for session,cpu in enumerate(cores,1):
        if cpu is not None:
            os.sched_setaffinity(0,{cpu})
        print(f"Session {session} allowed CPUs: {sorted(os.sched_getaffinity(0))}",flush=True)
        rng=random.Random(811529+session)
        for block in range(-2,11):
            rng.shuffle(jobs)
            for phase,name in jobs:
                n,ns,b,a=sample(phase,name)
                if block>=0:
                    rows[phase,name,session,block]=(float(ns),b,a)
                    writer.writerow([session,cpu if cpu is not None else "android-managed",block,phase,name,n,ns,b,a])
print(f"{len(rows)} samples; 3 sessions x 11 blocks; canonical only; PGO disabled")
for phase,name in sorted(jobs):
    groups=[[rows[phase,name,s,b] for b in range(11)] for s in (1,2,3)]
    times=[median(x[0] for x in group)/1e6 for group in groups]
    allocs="" if phase=="fresh" else (
        f"; {median(int(x[1]) for g in groups for x in g):.0f} B/op"
        f"; {median(int(x[2]) for g in groups for x in g):.0f} allocs/op")
    print(f"{phase}/{name}: {median(times):.4f} ms; sessions "
          + " / ".join(f"{x:.4f}" for x in times) + allocs)
