#!/usr/bin/env python3
"""Offline paired evidence and additive-cost diagnostic; never a route selector."""
import argparse, collections, csv, hashlib, math, pathlib, statistics, subprocess
PIN="2bd46ce577629d374f13c19bd644b5ffd533ee43"
LANES=("A","B","C","D","A-noise","C-noise")
STAGES=("timing","focus","batch")
SHAPES=("counter","dense","nested")
BATCHES=(1,4,16,64)
MANIFESTS={
 "r4c4":"18d4c4180251a553f983a88af17516ae36e579e157275e84b560ff7fd4d53c83",
 "r4c4a":"dc49eb16c35c08074f64e78e865e9472914059eeade626e7c21e70c2d1cfef17",
 "r4c4a/owner-evidence":"70a1ec54a8ec295e8659bca9294a6cc6b8ef55ef6c2e4b81faba8209324f0706"}
def require(ok,message):
 if not ok:raise ValueError(message)
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def verify(root):
 for name,expected in MANIFESTS.items():
  d=root/name;mf=d/"SHA256SUMS"
  require(sha(mf)==expected,f"manifest identity: {name}")
  for line in mf.read_text().splitlines():
   digest,file=line.split("  ",1);p=d/file
   require(p.resolve().is_relative_to(d.resolve()),"invalid manifest path")
   require(sha(p)==digest,f"file identity: {name}/{file}")
def read_raw(root,stage,session):
 p=root/f"{stage}-session-{session}.txt"
 parts=sorted(root.glob(p.name+".part-*"))
 if p.exists():
  require(not parts,"whole and split session");return p.read_bytes().decode()
 require(parts and [p.name for p in parts]==[f"{stage}-session-{session}.txt.part-{i:02d}" for i in range(len(parts))],"missing or invalid raw parts")
 return b"".join(x.read_bytes() for x in parts).decode()
def collect(root):
 cells={};eligible={};counts={};guard_cells={}
 for stage in STAGES:
  by_key=collections.defaultdict(dict);guards=collections.defaultdict(dict)
  for s in (1,2):
   for line in read_raw(root,stage,s).splitlines():
    a=line.split(",")
    if a[0]=="ELIGIBILITY":
     _,ss,shape,n,b,d=a;k=stage,shape,int(n),s
     require(int(ss)==s and b in ("true","false") and d==b and k not in eligible,"eligibility mismatch")
     eligible[k]=(d=="true")
    elif a[0]=="GUARD":
     _,ss,block,pos,lane,reps,ns,by,alloc=a;block,pos=int(block),int(pos)
     lk=("inside","inside-noise","outside","wide");idx=(pos+block+s)%4
     if s==2:idx=3-idx
     require(int(ss)==s and 0<=pos<4 and 0<=block<5 and lane==lk[idx] and int(reps)>0 and math.isfinite(float(ns)) and float(ns)>0 and int(by)==0 and int(alloc)==0,"guard row invalid")
     g=guards[s,block];require(lane not in g,"duplicate guard");g[lane]=float(ns)
    elif a[0] in ("ROW","BATCH"):
     if a[0]=="BATCH":
      require(stage=="batch","unexpected batch");a=a[:2]+["batch"]+a[2:]
     _,ss,phase,shape,n,block,pos,lane,reps,ns,by,alloc=a;n,block,pos=int(n),int(block),int(pos)
     idx=(pos+block+s)%6
     if s==2:idx=5-idx
     require(int(ss)==s and 0<=block<7 and 0<=pos<6 and lane==LANES[idx] and int(reps)>0 and math.isfinite(float(ns)) and float(ns)>0 and int(by)>=0 and int(alloc)>=0,"timing row invalid")
     require((phase=="batch")== (stage=="batch"),"phase mismatch")
     g=by_key[phase,shape,n,s,block];require(lane not in g,"duplicate lane");g[lane]=float(ns)
  require(len(guards)==(0 if stage=="batch" else 10),"guard block count")
  for (s,block),g in guards.items():
   require(set(g)=={"inside","inside-noise","outside","wide"},"incomplete guard")
   if block:
    for lane,t in g.items():guard_cells.setdefault((stage,lane),[]).append(t)
  stage_cells=collections.defaultdict(list)
  for (phase,shape,n,s,block),g in sorted(by_key.items()):
   require(set(g)==set(LANES),"incomplete paired block")
   if block:stage_cells[stage,phase,shape,n,s].append(g)
   else:require((phase,shape,n,s,6) in by_key,"unmatched warmup")
  require(len(stage_cells)=={"timing":146,"focus":40,"batch":24}[stage] and all(len(x)==6 for x in stage_cells.values()),"cell/retained count")
  require(len(by_key)==len(stage_cells)*7,"missing warmup or blocks")
  for (st,ph,shape,n,s),g in stage_cells.items():
   if stage!="batch":require((stage,shape,n,s) in eligible,"missing eligibility")
   else:require(shape in SHAPES and n in BATCHES and eligible["focus",shape,512,s],"batch args not matched to eligible focus control")
   cells[st,ph,shape,n,s]=g
  counts[stage]=(len(by_key)*6+len(guards)*4,len(stage_cells)*36+len(guards)*4-(0 if stage=="batch" else 8))
 require(sum(x[0] for x in counts.values())==8900 and sum(x[1] for x in counts.values())==7624,"counts")
 for stage,phase,shape,n,s in cells:require((stage,phase,shape,n,3-s) in cells,"missing other session")
 return cells,eligible,counts,guard_cells
def med(x):return statistics.median(x)
def ratio(rows,i,j):return med([r[i]/r[j] for r in rows])
def wins(rows,i,j):return sum(r[i]>r[j] for r in rows)
def delta(rows,i,j):return [r[i]-r[j] for r in rows]
def stats(rows):
 return dict(C_D=ratio(rows,"C","D"),Cnoise_D=ratio(rows,"C-noise","D"),A_D=ratio(rows,"A","D"),B_D=ratio(rows,"B","D"),C_D_wins=wins(rows,"C","D"),Cnoise_D_wins=wins(rows,"C-noise","D"),fastest=sum(r["D"]<min(r[x] for x in ("A","B","C")) for r in rows),noise_C_Cnoise=ratio(rows,"C","C-noise"),noise_A_Anoise=ratio(rows,"A","A-noise"),noise_C_abs_ns=med([abs(r["C"]-r["C-noise"]) for r in rows]),median_C_ns=med([r["C"] for r in rows]),median_Cnoise_ns=med([r["C-noise"] for r in rows]),median_D_ns=med([r["D"] for r in rows]))
def cell_stats(platform,cells,eligible):
 rows=[]
 for st,ph,shape,n,s in sorted(cells):
  if s!=1:continue
  first=cells[st,ph,shape,n,1];second=cells[st,ph,shape,n,2]
  ekey=(st,shape,n) if st!="batch" else ("focus",shape,512)
  require(eligible[ekey+(1,)]==eligible[ekey+(2,)],"eligibility varies")
  r=dict(platform=platform,stage=st,phase=ph,shape=shape,n=n,eligible=eligible[ekey+(1,)],pairs=12)
  r.update(stats(first+second))
  for i,rs in enumerate((first,second),1):
   r.update({f"{k}_s{i}":v for k,v in stats(rs).items() if k in ("C_D","Cnoise_D","C_D_wins","Cnoise_D_wins","fastest","noise_C_Cnoise")})
  rows.append(r)
 return rows
def verify_summaries(root,rows):
 for stage in STAGES:
  with (root/(stage+"-summary.csv")).open() as f:archived={(r["phase"],r["shape"],int(r["n"])):r for r in csv.DictReader(f)}
  collected={(r["phase"],r["shape"],r["n"]):r for r in rows if r["stage"]==stage}
  require(set(archived)==set(collected),"published cell set mismatch")
  for k,row in collected.items():
   a=archived[k]
   for ours,theirs in (("C_D","C_over_D"),("Cnoise_D","C-noise_over_D"),("A_D","A_over_D"),("B_D","B_over_D"),("C_D_wins","C_over_D_wins"),("Cnoise_D_wins","C-noise_over_D_wins"),("C_D_s1","C_over_D_s1"),("C_D_s2","C_over_D_s2"),("Cnoise_D_s1","C-noise_over_D_s1"),("Cnoise_D_s2","C-noise_over_D_s2")):
    require(math.isclose(float(row[ours]),float(a[theirs]),rel_tol=1e-12,abs_tol=1e-12),f"published summary mismatch {k}/{ours}")
def costs(platform,cells):
 # P and E separately measured, not paired across phases/campaigns.
 models=[];checks=[]
 for sh in SHAPES:
  for train,test in ((1,2),(2,1)):
   p=cells["focus","prepare",sh,512,train];e=cells["focus","prepared",sh,512,train]
   premiums={};savings={}
   for lane in ("C","C-noise"):
    premiums[lane]=delta(p,"D",lane);savings[lane]=delta(e,lane,"D")
    pp=med(premiums[lane]);ss=med(savings[lane]);cross=max(1,math.floor(pp/ss)+1) if ss>0 else None
    models.append(dict(platform=platform,shape=sh,train=train,test=test,baseline=lane,premium_ns=pp,premium_min_ns=min(premiums[lane]),premium_max_ns=max(premiums[lane]),saving_ns=ss,saving_min_ns=min(savings[lane]),saving_max_ns=max(savings[lane]),model_cross_n=cross))
   upper=max(max(x) for x in premiums.values());lower=min(min(x) for x in savings.values())
   for n in BATCHES:
    bs=cells["batch","batch",sh,n,test];same=cells["batch","batch",sh,n,train]
    pred={lane:n*med(savings[lane])-med(premiums[lane]) for lane in premiums}
    envelope=n*lower-upper
    checks.append(dict(platform=platform,shape=sh,train=train,test=test,n=n,predicted_med_saving_C_ns=pred["C"],predicted_med_saving_Cnoise_ns=pred["C-noise"],predicted_both_win=min(pred.values())>0,observed_train_envelope_headroom_ns=envelope,positive_observed_train_envelope=envelope>0,train_actual_C_D=ratio(same,"C","D"),train_actual_Cnoise_D=ratio(same,"C-noise","D"),heldout_C_D=ratio(bs,"C","D"),heldout_Cnoise_D=ratio(bs,"C-noise","D"),heldout_median_both_win=all(ratio(bs,x,"D")>1 for x in premiums),heldout_all_pairs_both_win=all(all(g[x]>g["D"] for x in premiums) for g in bs),heldout_C_wins=wins(bs,"C","D"),heldout_Cnoise_wins=wins(bs,"C-noise","D"),heldout_C_Cnoise_ratio=ratio(bs,"C","C-noise"),heldout_actual_C_minus_D_med_ns=med(delta(bs,"C","D")),heldout_actual_Cnoise_minus_D_med_ns=med(delta(bs,"C-noise","D"))))
 return models,checks
def memory(root,platform):
 groups=collections.defaultdict(list);n=0
 for line in (root/"memory.txt").read_text().splitlines():
  if not line.startswith("MEMORY,"):continue
  _,sh,lane,t,plans,heap,nogc,code,bounds=line.split(",")
  require(int(plans)==128 and int(t) in (0,1,2),"memory plan count")
  groups[sh,lane].append((int(t),float(heap),float(nogc),int(code),int(bounds)));n+=1
 require(n==48 and len(groups)==16 and all(len(x)==3 and {r[0] for r in x}=={0,1,2} for x in groups.values()),"memory count/trial identity")
 out=[]
 for sh in sorted({k[0] for k in groups}):
  c,d=groups[sh,"C"],groups[sh,"D"]
  def m(rs,i):return med([r[i] for r in rs])
  out.append(dict(platform=platform,shape=sh,C_retained_heap_B=m(c,1),D_retained_heap_B=m(d,1),extra_retained_D_minus_C_B=m(d,1)-m(c,1),C_noGC_heap_B=m(c,2),D_noGC_heap_B=m(d,2),C_code_capacity_B=m(c,3),D_code_capacity_B=m(d,3),D_guard_bound_B=m(d,4)))
 return out
def write_csv(path,rows):
 require(bool(rows),"no output")
 with path.open("w",newline="") as f:
  w=csv.DictWriter(f,fieldnames=list(rows[0]),lineterminator="\n");w.writeheader()
  for r in rows:w.writerow({k:(f"{v:.6f}" if isinstance(v,float) else v) for k,v in r.items()})
def main():
 parser=argparse.ArgumentParser(description=__doc__);parser.add_argument("repo",type=pathlib.Path);parser.add_argument("output",type=pathlib.Path);args=parser.parse_args()
 require(subprocess.check_output(["git","-C",str(args.repo),"rev-parse","HEAD"],text=True).strip()==PIN,"requires pinned detached evidence checkout")
 root=args.repo/"tools/benchmarks/runic";verify(root);args.output.mkdir(parents=True,exist_ok=True)
 cell_out=[];model_out=[];check_out=[];memory_out=[];report=[]
 for platform,relative in [("Linux-AMD64","r4c4/results"),("Fold-ARM64","r4c4a/owner-evidence/output/results")]:
  cells,eligible,counts,guards=collect(root/relative);ss=cell_stats(platform,cells,eligible);verify_summaries(root/relative,ss)
  mm,cc=costs(platform,cells);mem=memory(root/relative,platform)
  cell_out+=ss;model_out+=mm;check_out+=cc;memory_out+=mem
  report.append(f"{platform}: raw/retained by stage (including guard) = {counts}")
  for stage in ("timing","focus"):
   for phase in ("prepared","fresh","prepare"):
    x=[r for r in ss if r["stage"]==stage and r["phase"]==phase];report.append(f"{stage} {phase} {len(x)} cells median cell C/D {med([r['C_D'] for r in x]):.6f} C-noise/D {med([r['Cnoise_D'] for r in x]):.6f}")
   report.append(f"{stage} guard incl inside {med(guards[stage,'inside']):.6f} ns; zero alloc")
  for sh in SHAPES:
   batch=[r for r in ss if r["stage"]=="batch" and r["shape"]==sh];report.append(sh+" actual batches C/D: "+" ".join(f"{r['n']}:{r['C_D']:.6f}" for r in batch))
  predicted=[r for r in cc if r["predicted_both_win"]];robust=[r for r in cc if r["positive_observed_train_envelope"]];actual=[r for r in cc if r["heldout_median_both_win"]]
  report.append(f"held-out other-session batch cells: {len(cc)}, observed median both win {len(actual)}")
  for label,chosen in (("median additive model",predicted),("observed extrema envelope",robust)):
   report.append(f"{label}: proposed {len(chosen)}, heldout median both win {sum(r['heldout_median_both_win'] for r in chosen)}, heldout all six pairs both win {sum(r['heldout_all_pairs_both_win'] for r in chosen)}")
  for r in predicted:
   if not r["heldout_median_both_win"]:report.append(f"counterexample median additive model {r['shape']} N={r['n']} train s{r['train']} test s{r['test']} heldout C/D {r['heldout_C_D']:.6f}, noise/D {r['heldout_Cnoise_D']:.6f}")
  for r in robust:
   if not r["heldout_all_pairs_both_win"]:report.append(f"counterexample observed extrema envelope (all-pair test) {r['shape']} N={r['n']} train s{r['train']} test s{r['test']} wins {r['heldout_C_wins']}/6, noise wins {r['heldout_Cnoise_wins']}/6")
 raw_memory=[(root/p/"memory.txt").read_text().splitlines() for p in ("r4c4/results","r4c4a/owner-evidence/output/results")]
 record_lines=[[l for l in m if l.startswith("MEMORY,")] for m in raw_memory]
 require(len(record_lines[0])==len(record_lines[1])==48,"memory identity length")
 identical=sum(a==b for a,b in zip(*record_lines))
 report.append(f"Cross-host exact MEMORY record equality: {identical}/48")
 report.append("Raw memory log PASS lines: "+" | ".join(next(l for l in m if l.startswith("--- PASS:")) for m in raw_memory))
 report.append("Memory CSV digest Linux/Fold equal = "+str(sha(root/"r4c4/results/memory.csv")==sha(root/"r4c4a/owner-evidence/output/results/memory.csv")))
 report.append("Identical observations do not establish independent variation; need separately tagged repetition.")
 write_csv(args.output/"cell-evidence.csv",cell_out);write_csv(args.output/"session-models.csv",model_out);write_csv(args.output/"heldout-batch.csv",check_out);write_csv(args.output/"memory-economy.csv",memory_out)
 (args.output/"analysis.txt").write_text("\n".join(report)+"\n");print("\n".join(report))
if __name__=="__main__":main()
