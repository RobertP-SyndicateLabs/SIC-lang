"""Executed target defects: post-call checkpoint, cancellation precedence, publication."""
import sys,subprocess,collections
from pathlib import Path
from semantics import parse,inputs,recognize,span6,identical
from artifact_check import check
bundles,rows,artifacts,out=map(Path,sys.argv[1:])
out.mkdir()
c=parse(bundles.read_bytes().splitlines()[0])
g=[r for x in rows.open("rb") if (r:=parse(x))["id"]==0]
want=[r["expected"] for r in g]
data="".join(" ".join(map(str,(*inputs()[r["input_index"]],r["budget"],r["cancel_at"])))+"\n" for r in g).encode()
span="sp("+",".join(map(str,span6(recognize(c["source"])["call"])))+")"
for lang in ("py","go"):
 raw=(artifacts/("program00."+lang)).read_bytes()
 post=(" s.poll("+span+")\n").encode()
 if lang=="py":
  variants={"omitted_post_call_poll":raw.replace(post,b"",1),
            "budget_before_cancel":raw.replace(b"  self.poll(span)\n  if self.result",b"  if self.result",1).replace(b"  self.result[\"steps\"]+=1",b"  self.poll(span)\n  self.result[\"steps\"]+=1",1),
            "failed_result_publication":raw.replace(b"except Failure:pass",b'except Failure:s.result.update(value="0",returned=True)',1)}
 else:
  variants={"omitted_post_call_poll":raw.replace(post,b"",1),
            "budget_before_cancel":raw.replace(b"s.poll(p);if s.r.Steps",b"if s.r.Steps",1).replace(b";s.r.Steps++}",b";s.poll(p);s.r.Steps++}",1),
            "failed_result_publication":raw.replace(b"if _,ok:=p.(failure);!ok{panic(p)}",b'if _,ok:=p.(failure);!ok{panic(p)};s.r.Value="0";s.r.Returned=true',1)}
 for name,x in variants.items():
  assert x!=raw and not check(c,x,lang)
  f=out/("mutant."+lang);f.write_bytes(x)
  if lang=="py":cmd=[sys.executable,str(f)]
  else:
   bin=out/"bin";subprocess.run(["go","build","-p","2","-buildvcs=false","-o",bin,f],check=True);cmd=[str(bin)]
  p=subprocess.run(cmd,input=data,capture_output=True,check=True)
  got=[parse(l) for l in p.stdout.splitlines()]
  assert len(got)==len(want)
  n=sum(not identical(a,b) for a,b in zip(got,want));assert n>0
  print("FAILURE_MUTANT",lang,name,n,flush=True)
print("FAILURE_MUTANTS_REJECTED_AND_DETECTED 6")
