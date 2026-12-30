"""Second, source-directed artifact checker. No import from generator.
Exact byte acceptance is intentional: alternate semantically equivalent targets
are refused. Static runtime templates are trusted, pinned separately by manifest.
"""
from semantics import recognize,span6,verify,identical,expected_bundle
from pathlib import Path
HERE=Path(__file__).resolve().parent
NAMES={"+":"add","-":"sub","*":"mul","/":"div","%":"rem"}
def check(cert,data,lang):
 if not verify(cert) or lang not in ("py","go"):return False
 q=recognize(cert["source"])
 # Independently derive the c reference span from exact expression end.
 e=q["pexpr"]["End"].copy()
 q["c"]={"Start":dict(Offset=e["Offset"]-1,Line=e["Line"],Column=e["Column"]-1),"End":e}
 def p(n):return "sp("+",".join(str(q[n][k][f]) for k in ("Start","End") for f in ("Offset","Line","Column"))+")"
 def C(n):return "s.charge("+p(n)+")"
 def P(n):return "s.poll("+p(n)+")"
 def calc(op,a,b,n):return "s."+NAMES[op]+"("+a+","+b+","+p(n)+")"
 py=lang=="py";assign="=" if py else ":="
 child=["s.charge(entry)", C("cret"),P("cret"),P("cexpr"),C("cexpr"),C("x"),C("y"),
        "t0"+assign+calc(q["o1"],"v0","v1","cexpr"),P("cret"),"return t0"]
 parent=["s.charge(entry)",C("call"),P("a"),C("a"),P("b"),C("b"),
         "t0"+assign+"child(s,"+p("call")+",v0,v1)",P("call"),"v3"+assign+"t0",
         C("pret"),P("pret"),P("pexpr"),C("pexpr"),C("result"),C("c"),
         "t1"+assign+calc(q["o2"],"v3","v2","pexpr"),P("pret"),"return t1"]
 block=lambda ls:"".join(" "+line+"\n" for line in ls)
 prefix=(HERE/("runtime.py.in" if py else "runtime.go.in")).read_bytes()
 if py:
  expected="ROOT="+p("parent")+"\ndef child(s,entry,v0,v1):\n"+block(child)+"def parent(s,entry,v0,v1,v2):\n"+block(parent)+'if __name__=="__main__":main()\n'
 else:
  expected="var root="+p("parent")+"\nfunc child(s *state,entry span,v0,v1 *big.Int)*big.Int {\n"+block(child)+"}\nfunc parent(s *state,entry span,v0,v1,v2 *big.Int)*big.Int {\n"+block(parent)+"}\n"
 return data==prefix+expected.encode("ascii")
