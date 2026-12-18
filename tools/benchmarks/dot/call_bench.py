from pathlib import Path
import argparse,json,random,subprocess,statistics as s,time
p=argparse.ArgumentParser()
p.add_argument("baseline",type=lambda x:str(Path(x).resolve(strict=True)))
p.add_argument("candidate",type=lambda x:str(Path(x).resolve(strict=True)))
p.add_argument("--rounds",type=int,default=25)
u=p.parse_args()
here=Path(__file__).resolve().parent
cases=Path.cwd()/"dot-work-cases"
cases.mkdir(exist_ok=True)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL CallBench.\nMODE CHANT.\nPROFILE CIVIL.\n'
work={"decision-25000":(here/"cases/decision-25000.sic","50740\n"),"checksum-25000":(here/"cases/checksum-25000.sic","63317\n")}
for n in (0,1,2,4,6):
    names=["p"+str(i) for i in range(n)]
    initial = "WORK Mix"
    if n: initial += " WITH "+", ".join("SIGIL "+x+" AS INTEGER" for x in names)
    initial += " MUST YIELD INTEGER:\n    BESTOW "+(" + ".join(names) if n else "1")+"\nCEASE WORK.\n"
    c="SUMMON WORK Mix"
    if n: c+=" WITH "+", ".join(f"SIGIL {x}" for x in names)
    c+=" TO YIELD SIGIL value"
    fixture=cases/f"arity-{n}.sic"
    bindings="".join(f"    SIGIL {x} BE {j+1}\n" for j,x in enumerate(names))
    fixture.write_text(header+initial+"\nWORK MAIN:\n    SIGIL total BE 0\n    SIGIL i BE 0\n"+bindings+"    REPEAT WHILE i < 10000:\n        "+c+"\n        total BECOMES total + value\n        i BECOMES i + 1\n    CEASE REPEAT\n    SAY: total\nCEASE WORK.\n")
    work[f"arity-{n}"]=(fixture,str(10000*(sum(range(1,n+1)) if n else 1))+"\n")
r=random.Random(135012)
bins=[u.baseline,u.candidate]
def run(bin,case):
    path,output=work[case]
    t=time.perf_counter_ns()
    a=subprocess.run([bin,"run",str(path)],capture_output=True,timeout=12)
    wall=(time.perf_counter_ns()-t)/1e6
    assert (a.returncode,a.stdout.decode(),a.stderr)==(0,output,b""),(case,a)
    return wall
rows=[]
for i in range(-2,u.rounds):
 for case in r.sample(list(work),len(work)):
    order=r.sample((0,1),2)
    ms={x:run(bins[x],case) for x in order}
    if i>=0: rows.append(dict(round=i,case=case,baseline_ms=ms[0],candidate_ms=ms[1],baseline_first=order[0]==0))
Path("work-call-raw.json").write_text(json.dumps(rows,indent=1))
for case in work:
  series=[x for x in rows if x["case"]==case]
  if not series: continue
  delta=[100*(x["candidate_ms"]/x["baseline_ms"]-1) for x in series]
  q=s.quantiles(delta)
  a,b=(s.median(x[k] for x in series) for k in ("baseline_ms","candidate_ms"))
  print(f"{case:18} {a:8.3f}->{b:8.3f} ms {s.median(delta):+6.2f}%  {q[0]:+6.2f}%..{q[2]:+6.2f}%  wins {sum(x<0 for x in delta)}/{len(delta)}")
