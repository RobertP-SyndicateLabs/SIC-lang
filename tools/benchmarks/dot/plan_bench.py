from pathlib import Path
import argparse,json,random,statistics as st,subprocess as sp,time
p=argparse.ArgumentParser()
p.add_argument("before", type=lambda p:str(Path(p).resolve(strict=True)))
p.add_argument("after", type=lambda p:str(Path(p).resolve(strict=True)))
p.add_argument("--rounds",type=int,default=31)
args=p.parse_args()
if args.rounds<4: p.error("at least four rounds are needed")
fixture_dir=Path(__file__).resolve().parent/"cases"
rng=random.Random(728199)
cases={
    "governed-12000":"[REDACTED]\n12000\n",
    "governed-2000":"[REDACTED]\n2000\n",
    "governed-spill":"[REDACTED]\n[REDACTED]\n8000\n",
    "decision-25000":"50740\n",
    "checksum-25000":"63317\n",
    "fraction-12000":"12001/3\n",
    "first-light":"The core is stable.\n35\n",
}
denials={"protected-denial":("before\n","C1-R021"),"checksum-100000":("","C1-R001")}
bins=(args.before,args.after)
def run(binary,name):
    t=time.perf_counter_ns()
    p=sp.run([binary,"run",str(fixture_dir/(name+".sic"))],capture_output=True,timeout=15)
    return (time.perf_counter_ns()-t)/1e6,(p.returncode,p.stdout.decode(),p.stderr.decode())
for name in [*cases,*denials]:
    _, a=run(bins[0],name)
    _, b=run(bins[1],name)
    assert a==b,(name,a,b)
    if name in cases: assert a==(0,cases[name],""),(name,a)
    else: assert a[0]==1 and a[1]==denials[name][0] and denials[name][1] in a[2],(name,a)
    print("EXACT PARITY", name, repr(a),flush=True)

records=[]
for i in range(-2,args.rounds):
    for name in rng.sample(list(cases),len(cases)):
        order = rng.sample((0,1),2)
        observed={j:run(bins[j],name) for j in order}
        assert all(x[1]==(0,cases[name],"") for x in observed.values()),observed
        if i>=0:
            records.append(dict(round=i,case=name,before_ms=observed[0][0],after_ms=observed[1][0],first=order[0]))
Path("dot-plan-raw.json").write_text(json.dumps(records,indent=1))
for name in cases:
    rows=[x for x in records if x["case"]==name]
    delta=[100*(r["after_ms"]/r["before_ms"]-1) for r in rows]
    q=st.quantiles(delta,n=4)
    a,b=(st.median(x[k] for x in rows) for k in ("before_ms","after_ms"))
    wins=sum(x<0 for x in delta)
    print(f"{name:20s} {a:8.3f} -> {b:8.3f} ms; paired median {st.median(delta):+6.2f}%; middle half {q[0]:+6.2f}% to {q[2]:+6.2f}%; wins {wins}/{args.rounds}")
