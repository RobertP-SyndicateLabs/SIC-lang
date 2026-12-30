"""Independent source-level mathematical/schedule reconstruction, no generator,
target runtime or numeric record interpretation."""
import sys,collections
from pathlib import Path
from semantics import parse,recognize,inputs,identical,FILE,ZERO
class Stop(Exception):pass
def oracle(src,values,budget,cutoff):
 q=recognize(src)
 e=q["pexpr"]["End"].copy()
 q["c"]={"Start":dict(Offset=e["Offset"]-1,Line=e["Line"],Column=e["Column"]-1),"End":e}
 f={"value":"","code":"","cause":"","source":"","output":"","span":ZERO,"steps":0,"polls":0,"calls":0,"returned":False}
 def refuse(code,cause,span):
  f.update(code=code,cause=cause,span=span,source=FILE if code else "")
  raise Stop()
 def step(span,charge=False):
  f["polls"]+=1
  if cutoff==f["polls"]:refuse("C1-R018" if span!=ZERO else "","context canceled",span)
  if charge:
   if f["steps"]==budget:refuse("C1-R001","execution step limit exceeded",span)
   f["steps"]+=1
 def computation(x,y,operator,span):
  if operator=="+":z=x+y
  elif operator=="-":z=x-y
  elif operator=="*":z=x*y
  else:
   if y==0:refuse("C1-R010","INTEGER division by zero",span)
   # Independent floor adjustment (generated Python instead uses absolute
   # magnitude division, Go uses Quo/Rem).
   d,r=divmod(x,y)
   if r and ((x<0)!=(y<0)):d+=1
   z=d if operator=="/" else x-y*d
  if abs(z)>=(1<<65536):refuse("C1-R001","INTEGER resource ceiling exceeded",span)
  return z
 def ret(ret,expr,a,b,operation,x,y):
  step(q[ret],True);step(q[ret]);step(q[expr]);step(q[expr],True);step(q[a],True);step(q[b],True)
  v=computation(x,y,operation,q[expr]);step(q[ret]);return v
 a,b,c=values
 try:
  step(ZERO);step(q["parent"],True);step(q["call"],True)
  step(q["a"]);step(q["a"],True);step(q["b"]);step(q["b"],True)
  step(q["call"],True);v=ret("cret","cexpr","x","y",q["o1"],a,b)
  step(q["call"]);z=ret("pret","pexpr","result","c",q["o2"],v,c)
  step(q["parent"]);f.update(value=str(z),returned=True)
 except Stop:pass
 return f
def main():
 b,r=map(Path,sys.argv[1:]);sources={c["id"]:c["source"] for l in b.open("rb") if (c:=parse(l))}
 n=0;outcomes=collections.Counter()
 for l in r.open("rb"):
  x=parse(l);got=oracle(sources[x["id"]],inputs()[x["input_index"]],x["budget"],x["cancel_at"])
  assert identical(got,x["expected"]),(n,got,x["expected"])
  n+=1;outcomes[got["cause"] or "success"]+=1
 print("INDEPENDENT_SOURCE_ORACLE",n,"OUTCOMES",sorted(outcomes.items()))
if __name__=="__main__":main()
