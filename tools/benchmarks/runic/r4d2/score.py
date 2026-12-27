#!/usr/bin/env python3
"""Independent paired heldout scoring; never changes frozen predictions."""
import collections,csv,gzip,hashlib,json,math,pathlib,statistics,sys
LANES=("C","D","C-noise","D-noise")
MARGIN=.05
med=statistics.median
mean=statistics.mean
def sha(b):return hashlib.sha256(b).hexdigest()
def req(ok,msg):
 if not ok:raise ValueError(msg)
def write(path,rows):
 with path.open("w",newline="") as f:
  w=csv.DictWriter(f,fieldnames=list(rows[0]),lineterminator="\n");w.writeheader()
  for row in rows:w.writerow({k:(f"{v:.9f}" if isinstance(v,float) else v) for k,v in row.items()})
def main(here,out):
 out.mkdir(parents=True,exist_ok=True)
 r=here/"results";p=json.loads((here/"predictions.json").read_text());c=json.loads((here/"corpus.json").read_text())
 mf=here/"FREEZE_SHA256SUMS"
 req(sha(mf.read_bytes())=="78bfd8004771a091e51893098fed82faa9f931700c2083aef68997e3b59e7f7a","freeze manifest")
 for line in mf.read_text().splitlines():
  h,n=line.split("  ",1);req(sha((here/n).read_bytes())==h,"frozen bytes "+n)
 req(sha((here/"corpus.json").read_bytes())==p["corpus_sha256"],"frozen corpus")
 oh=json.loads((r/"overhead.json").read_text())
 overhead=oh["median_per_decision_ns"]
 req(math.isfinite(overhead) and overhead>=0,"overhead")
 predictions={(x["scenario"],x["N"]):x for x in p["predictions"]}
 scenarios={x["name"]:x for x in c["scenarios"]}
 cells=collections.defaultdict(dict);elig={}
 for s in (1,2):
  path=r/f"session-{s}.txt.gz"
  b=gzip.decompress(path.read_bytes())
  req(sha(b)==(r/f"session-{s}.txt.sha256").read_text().split()[0],"raw hash")
  req(b"\nPASS\n" in b,"benchmark failed")
  for line in b.decode().splitlines():
   a=line.split(",")
   if a[0]=="ELIGIBILITY":
    _,ss,name,index,domain,actual,nproved,ntotal=a
    ss,index,proven,total=int(ss),int(index),int(nproved),int(ntotal)
    req(ss==s and name in scenarios and (s,name,index) not in elig,"eligibility identity")
    req(domain in ("true","false") and actual in ("true","false") and 0<=proven<=total,"eligibility fields")
    want=scenarios[name]["invocations"][index]["domain"]
    req((domain=="true")==want and (actual=="true")== (want and proven>0),"independent guard/coverage drift")
    elig[s,name,index]=dict(domain=want,actual=actual=="true",proved=proven,total=total)
   if a[0]!="ROW":continue
   _,ss,ph,sc,n,block,pos,lane,reps,ns,by,alloc=a
   n,block,pos=int(n),int(block),int(pos)
   idx=(pos+block+s)%4
   if s==2:idx=3-idx
   req(int(ss)==s and 0<=block<5 and 0<=pos<4 and LANES[idx]==lane,"rotation")
   req(sc in scenarios and ((ph=="prepare" and n==0) or (ph=="prepared" and n==1) or (ph=="batch" and n in c["horizons"])),"cell identity")
   req(int(reps)>0 and math.isfinite(float(ns)) and float(ns)>0 and int(by)>=0 and int(alloc)>=0,"timing values")
   g=cells[s,ph,sc,n,block];req(lane not in g,"duplicate lane")
   g[lane]=(float(ns),int(by),int(alloc))
 req(len(cells)==420 and all(set(g)==set(LANES) for g in cells.values()),"incomplete cells")
 req(len(elig)==2*sum(len(x["invocations"]) for x in scenarios.values()),"missing eligibility")
 req(all(elig[1,sc,i]==elig[2,sc,i] for sc,z in scenarios.items() for i in range(len(z["invocations"]))),"session eligibility drift")
 groups=collections.defaultdict(list)
 for (s,ph,sc,n,b),g in sorted(cells.items()):
  if b:groups[s,ph,sc,n].append(g)
 req(len(groups)==84 and all(len(g)==4 for g in groups.values()),"retained count")
 summary=[];bysession={};policycells=[]
 def ratio(g,x,y):return med([r[x][0]/r[y][0] for r in g])
 def frac(g,x,y):return med([(r[x][0]-r[y][0])/r[x][0] for r in g])
 def assess(g):
  noise=max(med([abs(x["C"][0]-x["C-noise"][0])/x["C"][0] for x in g]),
            med([abs(x["D"][0]-x["D-noise"][0])/x["D"][0] for x in g]))
  forward=[frac(g,x,y) for x in ("C","C-noise") for y in ("D","D-noise")]
  reverse=[frac(g,x,y) for x in ("D","D-noise") for y in ("C","C-noise")]
  favorable=min(forward)>=MARGIN and min(forward)>noise
  unfavorable=min(reverse)>=MARGIN and min(reverse)>noise
  return noise,forward,reverse,favorable,unfavorable
 for (s,phase,name,n),g in sorted(groups.items()):
  noise,fw,bw,f,u=assess(g)
  record=dict(session=s,phase=phase,scenario=name,N=n,pairs=len(g),noise_max_median_abs_fraction=noise,forward_min_fraction=min(fw),reverse_min_fraction=min(bw),favorable=f,material_disadvantage=u)
  for x in LANES:
   record[x+"_ns"]=med([a[x][0] for a in g]);record[x+"_bytes"]=med([a[x][1] for a in g]);record[x+"_allocs"]=med([a[x][2] for a in g])
  for x,y in (("C","D"),("C-noise","D"),("C","D-noise"),("C-noise","D-noise"),("C","C-noise"),("D","D-noise")):
   record[x+"_over_"+y]=ratio(g,x,y);record[x+"_over_"+y+"_wins"]=sum(a[x][0]>a[y][0] for a in g)
  summary.append(record);bysession[s,phase,name,n]=record
  if phase!="batch":continue
  pred=predictions[name,n]
  strategies={"always_C":("C",0),"always_D":("D",0),"placebo_Cnoise":("C-noise",0),
              "median_model":("D" if pred["median_recommendation"]=="D" else "C",0),
              "extrema_model":("D" if pred["extrema_recommendation"]=="D" else "C",0),
              "median_with_offline_overhead":("D" if pred["median_recommendation"]=="D" else "C",overhead),
              "extrema_with_offline_overhead":("D" if pred["extrema_recommendation"]=="D" else "C",overhead)}
  for strategy,(lane,extra) in strategies.items():
   regrets=[(a[lane][0]+extra-min(a["C"][0],a["D"][0]))/a["C"][0] for a in g]
   savings=[(a["C"][0]-a[lane][0]-extra)/a["C"][0] for a in g]
   policycells.append(dict(session=s,scenario=name,N=n,strategy=strategy,choice=lane,extra_ns=extra,
                           regret_mean=mean(regrets),regret_median=med(regrets),net_saving_mean=mean(savings),net_saving_median=med(savings),
                           sum_absolute_saving_ns=sum(a["C"][0]-a[lane][0]-extra for a in g)))
 batches=[]
 for (sc,n),pred in sorted(predictions.items()):
  rows=[bysession[s,"batch",sc,n] for s in (1,2)]
  g=[a for s in (1,2) for a in groups[s,"batch",sc,n]]
  favorable=all(x["favorable"] for x in rows);unfavorable=all(x["material_disadvantage"] for x in rows)
  status="favorable" if favorable else "material_disadvantage" if unfavorable else "inconclusive"
  req(not (favorable and unfavorable),"classification contradiction")
  e=[elig[1,sc,i] for i in range(len(scenarios[sc]["invocations"]))]
  schedule=[e[j%len(e)] for j in range(n)]
  assumption=pred["training_class"] is not None
  batches.append(dict(scenario=sc,N=n,training_class=pred["training_class"],reason=pred["reason"],median_recommendation=pred["median_recommendation"],extrema_recommendation=pred["extrema_recommendation"],eligibility_assumption=assumption,
                      actual_eligible_invocations=sum(x["actual"] for x in schedule),actual_domain_invocations=sum(x["domain"] for x in schedule),actual_proven=e[0]["proved"],actual_total=e[0]["total"],
                      C_D=ratio(g,"C","D"),Cnoise_D=ratio(g,"C-noise","D"),C_D_s1=rows[0]["C_over_D"],C_D_s2=rows[1]["C_over_D"],Cnoise_D_s1=rows[0]["C-noise_over_D"],Cnoise_D_s2=rows[1]["C-noise_over_D"],
                      C_D_wins=sum(a["C"][0]>a["D"][0] for a in g),Cnoise_D_wins=sum(a["C-noise"][0]>a["D"][0] for a in g),classification=status))
 agg=[]
 for s in (1,2):
  for strat in sorted({x["strategy"] for x in policycells}):
   rr=[x for x in policycells if x["session"]==s and x["strategy"]==strat]
   req(len(rr)==28,"regret cell count")
   agg.append(dict(session=s,strategy=strat,mean_equalcell_regret=mean([x["regret_mean"] for x in rr]),median_cell_regret=med([x["regret_median"] for x in rr]),mean_equalcell_net_saving=mean([x["net_saving_mean"] for x in rr]),median_cell_net_saving=med([x["net_saving_median"] for x in rr]),sum_absolute_saving_ns=sum(x["sum_absolute_saving_ns"] for x in rr)))
 choose=[x for x in batches if x["median_recommendation"]=="D"]; wins=[x for x in choose if x["classification"]=="favorable"]; bad=[x for x in choose if x["classification"]=="material_disadvantage"]
 extra=[x for x in agg if x["strategy"]=="median_with_offline_overhead"]; base=[x for x in agg if x["strategy"]=="always_C"]
 success=bool(choose) and len(wins)==len(choose) and all(x["mean_equalcell_net_saving"]>0 and x["mean_equalcell_regret"]<y["mean_equalcell_regret"] for x,y in zip(extra,base))
 decision="economic criterion satisfied (offline only)" if success else "rejected material false recommendation" if bad else "inconclusive"
 lines=[f"HELDOUT raw={len(cells)*4} retained={len(groups)*4*4} cells={len(groups)//2} paired_blocks={len(groups)*4}",f"PRIMARY recommendations={len(choose)}/28 favorable={len(wins)} material_disadvantage={len(bad)} inconclusive={len(choose)-len(wins)-len(bad)}",
        f"Abstained favorable={sum(x['classification']=='favorable' for x in batches if x['median_recommendation']=='abstain')}",
        f"Eligibility assumption missing actual eligibility (separate from economic miss)={sum(x['eligibility_assumption'] and x['actual_eligible_invocations']!=x['N'] for x in batches)}",
        f"EXTREMA recommendations={sum(x['extrema_recommendation']=='D' for x in batches)}/28",f"Offline median per-decision overhead ns={overhead:.6f}",
        f"DISPOSITION {decision}"]
 for x in choose:lines.append(f"RECOMMENDED {x['scenario']} N={x['N']} C/D={x['C_D']:.6f}, C-noise/D={x['Cnoise_D']:.6f}, {x['classification']}, eligibility={x['actual_eligible_invocations']}/{x['N']}")
 write(out/"session-summary.csv",summary);write(out/"batch-score.csv",batches);write(out/"policy-cells.csv",policycells);write(out/"policy-summary.csv",agg)
 (out/"score.txt").write_text("\n".join(lines)+"\n")
 print("\n".join(lines))
if __name__=="__main__":main(pathlib.Path(sys.argv[1]).resolve(),pathlib.Path(sys.argv[2]).resolve())
