from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler';a=Path(__file__).resolve().parent;prior=Path(sys.argv[2])
for f in ('reuse','qualification','timing'):(p/f'r4d1_{f}_test.go').write_bytes((a/f'{f}.go.txt').read_bytes())
s=(prior/'qualification.go.txt').read_text();s=s[s.index('func TestR4C4Boundaries('):s.index('func TestR4C4Concrete(')]
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
for x,y in [('TestR4C4Boundaries','TestR4D1Boundaries'),('spec, s := r4c4Prep(t, src, c.d)','_, s := r4c4Prep(t, src, c.d)'),('routes:=r4c4Routes(t,src,c.d,base,spec)','r,h:=r4d1Corpus(t,src,c.d)'),('q := spec.plan.r3c2Conditional','q := r4d1TestPlan(t,r,h).plan.r3c2Conditional'),('n, _ := r4c4Prefixes(t, routes, w, args, 1000)','n, _ := r4d1Prefixes(t,r,h,base,w,args,1000)'),('t.Logf("BOUNDARIES','if count!=4096{t.Fatal(count)}\n t.Logf("REUSE_BOUNDARIES')]:s=once(s,x,y)
(p/'r4d1_boundary_test.go').write_text('package compiler\nimport("testing";"math";"math/big")\n'+s)
