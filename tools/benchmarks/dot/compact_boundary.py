from pathlib import Path
import json, random, statistics as S, subprocess as P, time,sys
r=random.Random(352759)
fixtures=Path(sys.argv[3]) if len(sys.argv)>3 else Path(__file__).resolve().parent/"cases"
bins=[str(Path(a).resolve(strict=True)) for a in sys.argv[1:3]]
jobs={"compact-spill":"30000\n","compact-hidden":"20000\n","compact-chamber":"20000\n"}
def read(l,name):
    t=time.perf_counter_ns()
    v=P.run([l,"run",str(fixtures/(name+".sic"))],capture_output=True,timeout=10)
    return (time.perf_counter_ns()-t)/1e6, (v.returncode,v.stdout.decode(),v.stderr.decode())
records=[]
for i in range(-2,25):
    for name in r.sample(list(jobs),len(jobs)):
        order=r.sample(bins,2)
        v={l:read(l,name) for l in order}
        assert all(x[1]==(0,jobs[name],'') for x in v.values()),(name,v)
        if i>=0:records.append(dict(round=i,case=name,before_ms=v[bins[0]][0],after_ms=v[bins[1]][0],before_first=order[0]==bins[0]))
Path("compact-boundary-raw.json").write_text(json.dumps(records,indent=1))
for name in jobs:
    d=[100*(x["after_ms"]/x["before_ms"]-1) for x in records if x["case"]==name]
    q=S.quantiles(d)
    print(f"{name:16} paired median {S.median(d):+.2f}%, middle half {q[0]:+.2f}%..{q[2]:+.2f}%; wins {sum(x<0 for x in d)}/{len(d)}")
