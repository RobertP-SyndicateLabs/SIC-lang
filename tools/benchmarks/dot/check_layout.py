from pathlib import Path
import json, random, statistics as s, subprocess as sp, time
r=random.Random(371198)
seeds=["default","17","71","1049","4099"]
def run(path,case,out):
 start=time.perf_counter_ns()
 p=sp.run([path,"run",str(Path(__file__).resolve().parent/"cases"/f"{case}.sic")],capture_output=True,timeout=10)
 assert (p.returncode,p.stdout,p.stderr)==(0,out,b""),p
 return (time.perf_counter_ns()-start)/1e6
def pair(seed,case,out):
 a,b=("./before-plan-sic","./current-sic") if seed=="default" else (f"./layout/before-{seed}",f"./layout/after-{seed}")
 order=r.sample([a,b],2)
 times={p:run(p,case,out) for p in order}
 return times[a],times[b],order[0]==a
cases={"checksum-25000":b"63317\n","governed-12000":b"[REDACTED]\n12000\n"}
all=[]
for i in range(-2,19):
 jobs=[(seed,case) for seed in seeds for case in cases]
 r.shuffle(jobs)
 for seed,case in jobs:
  a,b,first=pair(seed,case,cases[case])
  if i>=0:all.append(dict(seed=seed,case=case,before_ms=a,after_ms=b,before_first=first,round=i))
Path("layout-raw.json").write_text(json.dumps(all,indent=1))
for case in cases:
 for seed in seeds:
  rows=[100*(x["after_ms"]/x["before_ms"]-1) for x in all if x["seed"]==seed and x["case"]==case]
  q=s.quantiles(rows)
  print(f"{case:18} {seed:7} {s.median(rows):+6.2f}%  {q[0]:+6.2f}%..{q[2]:+6.2f}%  wins {sum(x < 0 for x in rows)}/{len(rows)}")
