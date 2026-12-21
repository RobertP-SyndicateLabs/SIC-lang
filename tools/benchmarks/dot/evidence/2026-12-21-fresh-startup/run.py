import csv, json, os, random, statistics, re, subprocess, sys, time
from pathlib import Path
w = Path(sys.argv[1]).resolve(strict=True)
repo = Path(sys.argv[2]).resolve(strict=True)
cores = list(map(int,sys.argv[3:]))
if len(cores)!=3 or len(set(cores))!=3 or not set(cores)<=os.sched_getaffinity(0):
    raise ValueError("Pass three distinct permitted CPUs")
env={key:val for key,val in os.environ.items() if not key.startswith(("SIC_DOT_","GODEBUG","GOMAXPROCS"))}
env["GOMAXPROCS"]="1"
policy,=(q for q in json.loads((w/"fixtures.json").read_text()) if q["Limit"]==512)
path=w/"held-out-512.sic"
path.write_text(policy["Source"])
launch=repo/"tools/benchmarks/dot/evidence/2026-12-18-cumulative/sentinels/cases/checksum-0.sic"
cases={"http-go":([],b"",0),"empty-go":([],b"",0),"cli-no-args":([],b"usage: sic <command> [args]\n",1),
       "launch-print":(["run",str(launch)],b"37\n",0),
       "policy-512":(["run",str(path)],policy["Output"].encode(),0)}
expected_stages={"cli","read","grammar","signal-start","signal-stop","check","invoke"}
measures={}
with (w/"startup-raw.csv").open("w",newline="") as f:
    out=csv.writer(f)
    out.writerow(["session","cpu","block","case","lane","outer_ns","cli_ns","read_ns","grammar_ns","signal_start_ns","signal_stop_ns","check_ns","invoke_ns"])
    for session,cpu in enumerate(cores,1):
        os.sched_setaffinity(0,{cpu})
        rng=random.Random(491+session)
        jobs=[(case,lane) for case in cases for lane in
              ((case,) if case in {"empty-go","http-go"} else
               ("baseline","stripped","probe") if case in {"launch-print","policy-512"} else ("baseline","stripped"))]
        for block in range(-3,41):
            rng.shuffle(jobs)
            for case,lane in jobs:
                args,want,code=cases[case]
                t=time.perf_counter_ns()
                p=subprocess.run([str(w/lane),*args],env=env,capture_output=True,timeout=10)
                dt=time.perf_counter_ns()-t
                if p.returncode!=code or p.stdout!=want:
                    raise RuntimeError((case,lane,p.returncode,p.stdout,p.stderr))
                stages={}
                for line in p.stderr.decode().splitlines():
                    m=re.fullmatch(r"STAGE ([a-z-]+) (\d+)",line)
                    if lane!="probe" or not m or m[1] in stages:
                        raise RuntimeError((lane,line))
                    stages[m[1]]=int(m[2])
                if lane=="probe" and set(stages)!=expected_stages:
                    raise RuntimeError(stages)
                if block>=0:
                    measures[session,block,case,lane]=(dt,stages)
                    out.writerow([session,cpu,block,case,lane,dt]+[stages.get(x,"") for x in ("cli","read","grammar","signal-start","signal-stop","check","invoke")])
median=statistics.median
rng=random.Random(9160)
for case in cases:
    lanes=(case,) if case in {"empty-go","http-go"} else (("baseline","stripped") if case=="cli-no-args" else ("baseline","stripped","probe"))
    print(case)
    vals={}
    for lane in lanes:
        groups=[[measures[s,b,case,lane][0] for b in range(41)] for s in (1,2,3)]
        vals[lane]=groups
        print(f"  {lane}: medians ms",*(round(median(g)/1e6,4) for g in groups))
    if "stripped" in lanes:
        ratios=[[100*(b/a-1) for a,b in zip(g,h)] for g,h in zip(vals["baseline"],vals["stripped"])]
        reps=sorted(median([median(rng.choices(r,k=len(r))) for r in ratios]) for _ in range(5000))
        print(f"  strip paired: {median(map(median,ratios)):+.2f}% [{reps[125]:+.2f}%, {reps[4874]:+.2f}%]; sessions",*(round(median(r),2) for r in ratios))
    if "probe" in lanes:
        rows=[measures[s,b,case,"probe"] for s in (1,2,3) for b in range(41)]
        print("  probe stages ms:",*(f"{key}={median(row[key] for _,row in rows)/1e6:.4f}" for key in sorted(expected_stages)))
        print(f"  probe outside main ms (paired subtraction): {median(dt-row['cli'] for dt,row in rows)/1e6:.4f}")
