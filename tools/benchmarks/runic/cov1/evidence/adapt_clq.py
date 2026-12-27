from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func TestR4C4TracePrefixes(');b=s.index('var r4c1CLQBodies',a);s=s[:a]+s[b:]
s=s.replace('\n\t"reflect"','')
s=s.replace('func TestR4C4CLQ','func TestCOV1CLQ').replace('plans := map[string][]*RunicPreview{}','plans := map[string]*RunicPreview{}')
s=s.replace('src:=r1Source(body);x:=r3c1Base(t,src);y,_:=r4c4Prep(t,src,r3c2Domain());plans[name]=r4c4Routes(t,src,r3c2Domain(),x,y)','src:=r1Source(body);p,_:=cov1Prepare(t,src);plans[name]=p')
s=s.replace('for i,q:=range p {\n row,_,_,_:=r4c1TraceRun(q.plan,args,want.Budget,want.At,false,false)','row,_,_,_:=r4c1TraceRun(p.plan,args,want.Budget,want.At,false,false)').replace('t.Fatalf("CLQ row %d route %d got %+v want %+v",count,i,row,want)','t.Fatalf("CLQ row %d got %+v want %+v",count,row,want)').replace('\n }\n\t\tcount++','\n\t\tcount++')
s=s.replace('each of four routes','the COV.1 candidate route')
# Normalization of tags 24..27 in old harness is irrelevant for old CLQ.
Path(sys.argv[2]).write_text(s)
