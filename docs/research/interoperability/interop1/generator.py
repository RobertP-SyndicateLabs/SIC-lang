"""Generate straight-line Python/Go source from independently admitted actual records."""
from pathlib import Path
from semantics import verify,span6,parse
import hashlib
HERE=Path(__file__).resolve().parent
FUNS={15:"add",16:"sub",17:"mul",28:"div",29:"rem"}
def expr_sp(sp):return "sp("+",".join(map(str,span6(sp)))+")"
def generate(cert,lang):
 if not verify(cert):raise ValueError("unadmitted certificate")
 py=lang=="py"
 b=cert["bundle"]
 code=[(HERE/("runtime.py.in" if py else "runtime.go.in")).read_text()]
 root=expr_sp(b["Works"][0]["Span"])
 code.append(("ROOT="+root if py else "var root="+root)+"\n")
 # The compile-time value stack is eliminated in the artifact; locals and calls are ordinary target-language expressions.
 for w in reversed(b["Works"]):
  name=w["Name"].lower()
  args=[f"v{i}" for i in range(w["Parameters"])]
  if py:code.append("def "+name+"(s,entry,"+",".join(args)+"):\n")
  else:code.append("func "+name+"(s *state,entry span,"+",".join(args)+" *big.Int)*big.Int {\n")
  def emit(s):code.append((" " if py else " ")+s+"\n")
  emit("s.charge(entry)")
  stack=[];pending=[];t=0;result=None
  def temp(rhs):
   nonlocal t
   n=f"t{t}";t+=1
   emit(n+("=" if py else ":=")+rhs)
   return n
  for pc,r in enumerate(w["Code"]):
   k,a,bb=r["Kind"],r["A"],r["B"]
   span=expr_sp(w["Spans"][r["Span"]])
   if k==1:emit("s.charge("+span+")")
   elif k in (2,3,34):emit("s.poll("+span+")")
   elif k==5:stack.append(f"v{a}")
   elif k==30:pending=[]
   elif k==31:pending.append(stack.pop())
   elif k==32:
    target=b["Works"][a]["Name"].lower()
    result=temp(target+"(s,"+span+","+",".join(pending)+")")
   elif k==33:pass
   elif k==35:emit(f"v{bb-1}"+("=" if py else ":=")+result)
   elif k in FUNS:
    right,left=stack.pop(),stack.pop()
    stack.append(temp("s."+FUNS[k]+"("+left+","+right+","+span+")"))
   elif k==13:
    emit("s.poll("+span+")")
    emit("return "+stack.pop())
   else:raise ValueError("unsupported actual numeric instruction")
  if not py:code.append("}\n")
 if py:code.append('if __name__=="__main__":main()\n')
 return "".join(code).encode("ascii")
def generate_all(bundles,out):
 out.mkdir()
 for raw in open(bundles,"rb"):
  c=parse(raw)
  if not verify(c):raise ValueError("certificate")
  id=c["id"]
  (out/f"program{id:02}.sic").write_text(c["source"])
  for lang in ("py","go"):
   (out/f"program{id:02}.{lang}").write_bytes(generate(c,lang))
