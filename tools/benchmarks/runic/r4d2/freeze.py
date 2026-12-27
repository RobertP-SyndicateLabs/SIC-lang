#!/usr/bin/env python3
"""Freeze corpus and economic predictions using historical R.4d.0 evidence only.

Never reads heldout timing data. No SIC evaluator, proof supplier or runtime policy.
"""
import csv, hashlib, json, math, pathlib, re, statistics, subprocess, sys

PIN="53ad8c6da465849d6908f65bc61ec2f9c1a097a0"
TRAIN_MANIFEST="0a030918f730fc8af7d8def5c70e2d3b3b84a92b3c158dd2986b8a5cd119ebf4"
HORIZONS=(1,4,16,64)
MATERIAL=0.05  # elapsed-saving fraction in the diagnostic, not a runtime cutoff
BODY={
"branch-step":"""SIGIL i AS INTEGER BE a
DISCERN i < 0:
i BECOMES 0
OTHERWISE:
i BECOMES i + 1
CEASE DISCERN
REPEAT WHILE i < b:
i BECOMES i + 2
CEASE REPEAT
BESTOW i - a""",
"split-square":"""SIGIL i AS INTEGER BE 0
SIGIL total AS INTEGER BE a
REPEAT WHILE i < b:
SIGIL x AS INTEGER BE i * i
DISCERN i < a:
total BECOMES total + (x + 3)
OTHERWISE:
total BECOMES total - (x + i)
CEASE DISCERN
i BECOMES i + 1
CEASE REPEAT
BESTOW total""",
"variable-grid":"""SIGIL i AS INTEGER BE 0
SIGIL total AS INTEGER BE a
REPEAT WHILE i < b:
SIGIL lim AS INTEGER BE 2
DISCERN i < a:
lim BECOMES 4
OTHERWISE:
lim BECOMES 3
CEASE DISCERN
SIGIL j AS INTEGER BE 0
REPEAT WHILE j < lim:
SIGIL z AS INTEGER BE i - j
total BECOMES total + z * z
j BECOMES j + 1
CEASE REPEAT
i BECOMES i + 1
CEASE REPEAT
BESTOW total""",
"forced-wide":"""BESTOW 9223372036854785808 + a""",
"boundary-cycle":"""SIGIL i AS INTEGER BE 0
SIGIL x AS INTEGER BE 9223372036854775807
REPEAT WHILE i < b:
x BECOMES x + 1
x BECOMES x - 2
x BECOMES x + 1
i BECOMES i + 1
CEASE REPEAT
BESTOW x - a""",
"event-stop":"""SIGIL i AS INTEGER BE 0
REPEAT WHILE i < b:
DISCERN i >= a:
BESTOW -i
OTHERWISE:
i BECOMES i + 1
CEASE DISCERN
CEASE REPEAT
BESTOW i""",
}
# No size change alone: three transfers introduce new source structure
# and arithmetic, three negative/uncertain forms and one mixed schedule.
SCENARIOS=[
 ("step-homogeneous","branch-step",[("20","512")]),
 ("split-homogeneous","split-square",[("20","512")]),
 ("grid-homogeneous","variable-grid",[("20","512")]),
 ("wide-source","forced-wide",[("20","512")]),
 ("width-cycle","boundary-cycle",[("20","512")]),
 ("early-exit","event-stop",[("3","512")]),
 ("split-mixed","split-square",[("20","512"),("10001","512"),("9223372036854775808","512"),("3","512")]),
]
# Boundary and small exact-prefix inputs fixed before qualification.
PREFIX_ARGS=[("20","0"),("20","3"),("-10","4"),("10001","3"),("9223372036854775808","3"),
             ("-9223372036854775809","3"),("9223372036854775807","3"),("2","-1"),("-11","2")]
# Independent exact Python mathematical witnesses, not calls to SIC.
def exact(shape, a, b):
 a,b=int(a),int(b)
 if shape=="branch-step":
  i=0 if a<0 else a+1
  if i<b:i+=2*((b-i+1)//2)
  return i-a
 if shape=="split-square":
  return a+sum((i*i+3) if i<a else -(i*i+i) for i in range(max(b,0)))
 if shape=="variable-grid":
  return a+sum((i-j)**2 for i in range(max(b,0)) for j in range(4 if i<a else 3))
 if shape=="forced-wide":return 9223372036854785808+a
 if shape=="boundary-cycle":
  # +1,-2,+1 widens to MaxInt64+1, demotes to MaxInt64-1,
  # returns to MaxInt64 each iteration.
  return 9223372036854775807-a
 if shape=="event-stop":
  return -max(a,0) if b>max(a,0) else max(b,0)
 raise ValueError(shape)

def premise(a,b):
 return -10<=int(a)<=10000 and 0<=int(b)<=10000

def features(body):
 depth=maxdepth=ops=0;early=False;wide=False;edge=False
 for line in body.splitlines():
  if line.startswith("REPEAT WHILE "):depth+=1;maxdepth=max(maxdepth,depth)
  if line.startswith("CEASE REPEAT"):depth-=1
  if depth:ops+=len(re.findall(r"[+*\-]",line));early |= line.startswith("BESTOW")
  for x in re.findall(r"(?<![A-Za-z0-9])\d+(?![A-Za-z0-9])",line):
   n=int(x);wide |= n>2**63-1;edge |= n==2**63-1
 if depth!=0:raise ValueError("loop nesting")
 return dict(loop_depth=maxdepth,loop_lexical_arithmetic_ops=ops,early_bestow=early,wide_literal=wide,int64_max_literal=edge)

def mapping(f,args):
 # Treat all input schedules as full requested horizons even if N=1.
 if any(not premise(a,b) for a,b in args) or len(args)!=1:return None,"mixed_or_outside_schedule"
 if f["wide_literal"]:return None,"source_wide_literal"
 if f["int64_max_literal"]:return None,"boundary_width_unknown"
 if f["early_bestow"]:return None,"early_body_exit"
 if any(int(b)!=512 for _,b in args):return None,"untrained_inner_count"
 if f["loop_depth"]==2:return "nested","matched_lexical_depth_only"
 if f["loop_depth"]==1 and f["loop_lexical_arithmetic_ops"]>=3:return "dense","matched_lexical_density_only"
 if f["loop_depth"]==1 and f["loop_lexical_arithmetic_ops"]==1:return "counter","matched_single_arithmetic_loop"
 return None,"uncharacterized_source"

def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def load_training(repo):
 if subprocess.check_output(["git","-C",str(repo),"rev-parse","HEAD"],text=True).strip()!=PIN:raise ValueError("wrong training pin")
 d=repo/"tools/benchmarks/runic/r4d0";mf=d/"SHA256SUMS"
 if sha(mf)!=TRAIN_MANIFEST:raise ValueError("training manifest mismatch")
 for line in mf.read_text().splitlines():
  h,rel=line.split("  ",1)
  if sha(d/rel)!=h:raise ValueError(f"training hash {rel}")
 with (d/"results/session-models.csv").open() as f:models=list(csv.DictReader(f))
 with (d/"results/cell-evidence.csv").open() as f:cells=list(csv.DictReader(f))
 result={}
 for shape in ("counter","dense","nested"):
  r=[x for x in models if x["platform"]=="Linux-AMD64" and x["shape"]==shape]
  if len(r)!=4 or {(x["baseline"],x["train"]) for x in r}!={(k,str(s)) for k in ("C","C-noise") for s in (1,2)}:raise ValueError("training session identity")
  rr=[x for x in cells if x["platform"]=="Linux-AMD64" and x["stage"]=="focus" and x["shape"]==shape and x["n"]=="512"]
  cp=next(x for x in rr if x["phase"]=="prepare");ce=next(x for x in rr if x["phase"]=="prepared")
  result[shape]=dict(p=max(float(x["premium_ns"]) for x in r),s=min(float(x["saving_ns"]) for x in r),
       p_max=max(float(x["premium_max_ns"]) for x in r),s_min=min(float(x["saving_min_ns"]) for x in r),
       C_prepare=float(cp["median_C_ns"]),C_prepared=float(ce["median_C_ns"]))
 return result

def prediction(features_,args,N,training):
 # Historical R.4d.0 additive model, conservative transfer of both session
 # medians and both controls; strict observed extrema retained separately.
 klass,why=mapping(features_,args)
 if klass is None:return dict(training_class=None,reason=why,median_recommendation="abstain",extrema_recommendation="abstain",
      estimated_saving_ns=None,extrema_headroom_ns=None,required_margin_ns=None)
 t=training[klass]
 saving=N*t["s"]-t["p"];extrema=N*t["s_min"]-t["p_max"]
 margin=MATERIAL*(t["C_prepare"]+N*t["C_prepared"])
 return dict(training_class=klass,reason=why,median_recommendation=("D" if saving>=margin and t["s"]>0 else "abstain"),
             extrema_recommendation=("D" if extrema>=margin and t["s_min"]>0 else "abstain"),
             estimated_saving_ns=round(saving,6),extrema_headroom_ns=round(extrema,6),required_margin_ns=round(margin,6))

def main():
 repo=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
 training=load_training(repo)
 sources=[dict(name=k,body=v,body_sha256=hashlib.sha256(v.encode()).hexdigest(),features=features(v),
               prefix=[dict(args=list(a),expected=str(exact(k,*a)),domain=premise(*a)) for a in PREFIX_ARGS]) for k,v in BODY.items()]
 sources_map={x["name"]:x for x in sources}
 scenarios=[]
 predictions=[]
 for name,shape,args in SCENARIOS:
  scenarios.append(dict(name=name,source=shape,invocations=[dict(args=list(a),expected=str(exact(shape,*a)),domain=premise(*a)) for a in args]))
  for n in HORIZONS:
   predictions.append(dict(scenario=name,source=shape,N=n,**prediction(sources_map[shape]["features"],args,n,training)))
 corpus=dict(schema="r4d2-corpus-1",source_pin=PIN,domain=[[-10,10000],[0,10000]],horizons=list(HORIZONS),sources=sources,scenarios=scenarios)
 pred=dict(schema="r4d2-freeze-1",source_pin=PIN,training_manifest_sha256=TRAIN_MANIFEST,host_label="Linux-AMD64",
           training=training,material_elapsed_fraction=MATERIAL,predictions=predictions)
 (out/"corpus.json").write_text(json.dumps(corpus,indent=2,sort_keys=True)+"\n")
 pred["corpus_sha256"]=sha(out/"corpus.json")
 (out/"predictions.json").write_text(json.dumps(pred,indent=2,sort_keys=True)+"\n")
 print("CORPUS",sha(out/"corpus.json"),"PREDICTIONS",sha(out/"predictions.json"))
 for p in predictions:
  print(p["scenario"],p["N"],p["training_class"],p["median_recommendation"],p["extrema_recommendation"],p["estimated_saving_ns"],p["required_margin_ns"])
if __name__=="__main__":main()
