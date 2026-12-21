import csv, json, os, random, statistics as st, subprocess, sys, time
from pathlib import Path

w, src = (Path(x).resolve(strict=True) for x in sys.argv[1:3])
label = sys.argv[3]
cores = list(map(int, sys.argv[4:]))
if label not in ("primary","repeat") or len(cores)!=3 or len(set(cores))!=3 or not set(cores)<=os.sched_getaffinity(0):
    raise ValueError("expected primary/repeat and three different permitted CPUs")
env = {k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_") and k != "GODEBUG"}
env["GOMAXPROCS"] = "1"
policy, = (q for q in json.loads((w/"fixtures.json").read_text()) if q["Limit"]==512)
(w/"policy.sic").write_text(policy["Source"])
first = src/"tools/benchmarks/dot/evidence/2026-12-18-cumulative/sentinels/cases/checksum-0.sic"
cases = {"no-args":([], (1,b"usage: sic <command> [args]\n",b"")),
         "launch-print":(["run",str(first)], (0,b"37\n",b"")),
         "policy-512":(["run",str(w/"policy.sic")], (0,policy["Output"].encode(),b""))}
lanes = ("baseline","nohttp")
m = st.median
samples = {}
with (w/f"{label}.csv").open("x", newline="") as f:
    writer = csv.writer(f,lineterminator="\n")
    writer.writerow(["session","cpu","block","case","lane","ns"])
    for session,cpu in enumerate(cores,1):
        os.sched_setaffinity(0,{cpu})
        rng=random.Random(631 + cpu + (0 if label == "primary" else 2000))
        jobs=[(case,lane) for case in cases for lane in lanes]
        for block in range(-3,41):
            rng.shuffle(jobs)
            for case,lane in jobs:
                args,want=cases[case]
                t=time.perf_counter_ns()
                p=subprocess.run([str(w/lane),*args],env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=15)
                dt=time.perf_counter_ns()-t
                if (p.returncode,p.stdout,p.stderr)!=want:
                    raise RuntimeError((case,lane,p.returncode,p.stdout,p.stderr))
                if block>=0:
                    samples[session,block,case,lane]=dt
                    writer.writerow([session,cpu,block,case,lane,dt])
rng=random.Random(42925)
print(label, "CPUs", cores, len(samples), "samples")
for case in cases:
    baseline=[[samples[s,b,case,"baseline"] for b in range(41)] for s in (1,2,3)]
    control=[[samples[s,b,case,"nohttp"] for b in range(41)] for s in (1,2,3)]
    d=[[100*(y/x-1) for x,y in zip(a,b)] for a,b in zip(baseline,control)]
    ci=sorted(m([m(rng.choices(r,k=len(r))) for r in d]) for _ in range(6000))
    totals=[m(map(m,g))/1e6 for g in (baseline,control)]
    print(f"{case}: {totals[0]:.3f} -> {totals[1]:.3f} ms; {m(map(m,d)):+.2f}% [{ci[150]:+.2f}%, {ci[5849]:+.2f}%], per session "
          + " ".join(f"{m(r):+.2f}%" for r in d))
