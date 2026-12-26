"""Predeclared 5% noninferiority screen; two-session paired median bootstrap."""
import csv,pathlib,statistics as st,random,sys
w=pathlib.Path(sys.argv[1]);rows=[]
focus=len(sys.argv)>2 and sys.argv[2]=="focus"; prefix="focus" if focus else "timing"
for session in (1,2):
 rows+=list(csv.DictReader((w/f"{prefix}-session-{session}.csv").open()))
idx={(int(x["session"]),x["stage"],x["kind"],x["workload"],int(x["block"]),x["label"]):x for x in rows}
assert len(idx)==len(rows)
cases=sorted({(x["stage"],x["kind"],x["workload"]) for x in rows})
assert len(cases)==20 if not focus else len(cases)>0 and len(cases)%2==0
expected={(s,stage,k,n,b,l) for stage,k,n in cases for s in (1,2) for b in range(9) for l in ("baseline","candidate")};assert set(idx)==expected
counts={}
with (w/("focus-noninferiority.csv" if focus else "noninferiority.csv")).open("w",newline="") as f:
 c=csv.writer(f,lineterminator="\n"); c.writerow(["stage","kind","workload","base_ns","candidate_ns","candidate_over_base","lo95","hi95","session1","session2","base_B","candidate_B","base_allocs","candidate_allocs","classification"])
 for stage,k,n in cases:
  for s in (1,2):
   assert sum(idx[s,stage,k,n,b,"baseline"]["position"]=="0" for b in range(1,9))==4
  a,b=zip(*[(idx[s,stage,k,n,i,"baseline"],idx[s,stage,k,n,i,"candidate"]) for s in (1,2) for i in range(1,9)])
  med=lambda v,key: st.median(float(x[key]) for x in v) if v[0][key] else ""
  r=[float(y["ns_op"])/float(x["ns_op"]) for x,y in zip(a,b)]
  rng=random.Random(20261226);boot=sorted(st.median(rng.choices(r[:8],k=8)+rng.choices(r[8:],k=8)) for _ in range(4000))
  lo,hi=boot[100],boot[3899]
  cls="noninferior" if hi<=1.05 else ("regression" if lo>1.05 else "inconclusive")
  counts[(stage,cls)]=counts.get((stage,cls),0)+1
  c.writerow([stage,k,n,med(a,"ns_op"),med(b,"ns_op"),st.median(r),lo,hi,st.median(r[:8]),st.median(r[8:]),med(a,"B_op"),med(b,"B_op"),med(a,"allocs_op"),med(b,"allocs_op"),cls])
print("I_A_TIMING_VALIDATED",len(rows),counts)
