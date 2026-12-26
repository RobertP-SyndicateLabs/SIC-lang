"""External I-A public CLI and common Go test benchmark noninferiority.
No source injection; the two binaries were built from exact clean archives.
"""
import csv,json,os,pathlib,random,re,statistics as st,subprocess,sys,time
w=pathlib.Path(sys.argv[1]).resolve(strict=True)
session=int(sys.argv[2]);cpu=int(sys.argv[3]);assert session in (1,2)
focus=len(sys.argv)>4 and sys.argv[4]=="focus"
os.sched_setaffinity(0,{cpu})
env={k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_") and k!="GOFLAGS"}
env.update(GOMAXPROCS="1",GOTOOLCHAIN="local",GOWORK="off")
root=w/"oracle/tools/benchmarks/dot/evidence/2026-12-18-cumulative"
def checksum(alternates):
 x=37
 for i in range(25000):x=(x*(13 if alternates and i%2 else 17)+i)%1000003
 return str(x)+"\n"
cases={
 "launch+print":("sentinels/cases/checksum-0.sic","37\n"),
 "checksum25k":("sentinels/cases/checksum-25000.sic",checksum(False)),
 "branch+call25k":("sentinels/cases/decision-25000.sic",checksum(True)),
 "exact12k":("sentinels/cases/exact-12000.sic","12001/3\n"),
 "governed12k":("sentinels/cases/governed-12000.sic","[REDACTED]\n12000\n"),
 "governed-spill":("sentinels/cases/governed-spill.sic","[REDACTED]\n[REDACTED]\n8000\n"),
 "json8k":("sentinels/cases/json-8000.sic","56000\n"),
 "wide128":("combined/wide-128.sic","12000\n"),
 "wide1024":("combined/wide-1024.sic","12000\n"),
 "wide4096":("combined/wide-4096.sic","12000\n"),
}
policy=json.loads((w/"fixtures.json").read_text())[-1];assert policy["Limit"]==512 and policy["Status"]=="ok"
cli_cases={k:(root/p,want) for k,(p,want) in cases.items()};cli_cases["policy512"]=(w/"policies/512.sic",policy["Output"])
go_cases={
 "lex":("canonical","BenchmarkCanonicalFirstLightLexer"),
 "parse":("canonical","BenchmarkCanonicalFirstLightParser"),
 "check":("canonical","BenchmarkCanonicalFirstLightCheck"),
 "firstlight":("compiler","BenchmarkCanonicalFirstLightExecution"),
 "harmony":("compiler","BenchmarkCanonicalHarmonyExecution"),
 "convergence":("compiler","BenchmarkCanonicalConvergenceExecution"),
 "typed-outcome":("compiler","BenchmarkInvocationOutcomeConvergence"),
}
work=[("cli",k) for k in cli_cases]+[("go",k) for k in go_cases]
noise=[("go","firstlight"),("cli","checksum25k")]
if focus:
 # Predefined response to uncertain adverse primary screen; retain original results.
 rows=list(csv.DictReader((w/"noninferiority.csv").open()))
 selected={(r["kind"],r["workload"]) for r in rows if r["stage"]=="main" and (r["classification"]=="regression" or (r["classification"]=="inconclusive" and float(r["candidate_over_base"])>1.05))}
 work=[v for v in work if v in selected]
 noise=list(work)
 if not work:
  print("No adverse primary focus cells")
  sys.exit(0)
rng=random.Random(20261226+session);rng.shuffle(work)
lanes=["baseline","candidate"]
def call(kind,key,lane):
 if kind=="cli":
  path,expected=cli_cases[key]
  t=time.perf_counter_ns()
  p=subprocess.run([str(w/f"{lane}-cli"),"run",str(path)],stdin=subprocess.DEVNULL,capture_output=True,timeout=60,env=env)
  ns=time.perf_counter_ns()-t
  if (p.returncode,p.stdout,p.stderr)!=(0,expected.encode(),b""):raise RuntimeError((kind,key,lane,p.returncode,p.stdout,p.stderr))
  return ns,"","",1
 package,name=go_cases[key]
 p=subprocess.run([str(w/f"{lane}-{package}.test"),"-test.run=^$","-test.bench=^"+name+"$","-test.benchmem","-test.benchtime=250ms" if focus else "-test.benchtime=100ms","-test.count=1"],cwd=w/lane/package,capture_output=True,text=True,timeout=120,env=env)
 if p.returncode:raise RuntimeError((kind,key,lane,p.stdout,p.stderr))
 rows=[x.split() for x in p.stdout.splitlines() if x.startswith(name) and " ns/op" in x]
 if len(rows)!=1:raise RuntimeError(("unexpected benchmark row",key,rows,p.stdout))
 r=rows[0]
 metric=lambda unit: r[r.index(unit)-1]
 return float(metric("ns/op")),int(metric("B/op")),int(metric("allocs/op")),int(r[1])
out=w/f"{'focus' if focus else 'timing'}-session-{session}.csv"
with out.open("w",newline="") as f:
 c=csv.writer(f,lineterminator="\n");c.writerow(["session","cpu","stage","kind","workload","block","position","label","actual","ns_op","B_op","allocs_op","iterations"])
 for stage,items in (("main",work),("noise",noise)):
  for kind,key in items:
   for block in range(9):
    order=[0,1] if (block+session)%2==0 else [1,0]
    for pos,l in enumerate(order):
     actual=lanes[l] if stage=="main" else "baseline"
     v=call(kind,key,actual);c.writerow([session,cpu,stage,kind,key,block,pos,lanes[l],actual,*v]);f.flush()
   print("I_A_TIMED",session,stage,kind,key,flush=True)
