from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])/'compiler';prior=Path(sys.argv[2])
subprocess.run([sys.executable,str(prior/'trace.py'),sys.argv[1]],check=True)
f=p/'r4c_trace_test.go';s=f.read_text()
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
a=s[s.index('func TestR4C4TracePrefixes('):s.index('var r4c1CLQBodies')]
for x,y in [('TestR4C4TracePrefixes','TestR4D1TracePrefixes'),('x:=r3c1Base(t,f.source);y,_:=r4c4Prep(t,f.source,r3c2Domain());routes:=r4c4Routes(t,f.source,r3c2Domain(),x,y)','x:=r3c1Base(t,f.source);registry,handle:=r4d1Corpus(t,f.source,r3c2Domain())'),('for _,route:=range routes[1:] {c, ce, _, k := r4c1TraceRun(route.plan, args, b, at, true, true)','route,err:=registry.pin(handle);if err!=nil{t.Fatal(err)}\n c, ce, _, k := r4c1TraceRun(route.plan, args, b, at, true, true)\n registry.release(handle)'),('mask |= k}','mask |= k'),('t.Logf("ACTUAL_SLOT_TRACE','if count!=28945{t.Fatal(count)}\n t.Logf("REUSE_ACTUAL_SLOT_TRACE')]:a=once(a,x,y)
b=s[s.index('func TestR4C4CLQ('):]
for x,y in [('TestR4C4CLQ','TestR4D1CLQ'),('plans := map[string][]*RunicPreview{}','type lease struct {r *r4d1Registry;h r4d1Handle};plans := map[string]lease{}'),('src:=r1Source(body);x:=r3c1Base(t,src);y,_:=r4c4Prep(t,src,r3c2Domain());plans[name]=r4c4Routes(t,src,r3c2Domain(),x,y)','src:=r1Source(body);r,h:=r4d1Corpus(t,src,r3c2Domain());plans[name]=lease{r,h}'),('for i,q:=range p {\n row,_,_,_:=r4c1TraceRun(q.plan,args,want.Budget,want.At,false,false)','q,err:=p.r.pin(p.h);if err!=nil{t.Fatal(err)}\n row,_,_,_:=r4c1TraceRun(q.plan,args,want.Budget,want.At,false,false)\n p.r.release(p.h)'),('if row!=want {t.Fatalf("CLQ row %d route %d got %+v want %+v",count,i,row,want)}\n }','if row!=want {t.Fatalf("REUSE CLQ row %d got %+v want %+v",count,row,want)}'),('CLQ_ARCHIVE %d matches against pinned oracle for each of four routes','REUSE_CLQ_ARCHIVE %d matches using pinned registry lease')]:b=once(b,x,y)
f.write_text(s+'\n'+a+'\n'+b)
