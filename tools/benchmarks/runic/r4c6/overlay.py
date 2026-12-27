#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'
a=Path(__file__).resolve().parent
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
f=p/'canonical_bridge.go'
s=f.read_text()
# Select once, after the original guard proved false.
s=once(s,'} else if e.runicPreview.r3c1Specialized {','''} else if v != nil && v.plan == e.runicPreview {
 result = e.runicPreview.executeR4c6Fallback(e,frame)
 } else if e.runicPreview.r3c1Specialized {''')
f.write_text(s)
# No per-operation eligibility test, table, pointer or tag rewrite.
s=(p/'r4c_evaluator.go').read_text().replace('executeR4c1(', 'executeR4c6Fallback(',1)
for n in (14,15,16,17):
 s=once(s,f'case {n}: // r1Op',f'case {n}, {n+10}: // r1Op')
(p/'r4c6_evaluator.go').write_text(s)
for x in ('shared','qualification','timing'):
 (p/('r4c6_'+x+'_test.go')).write_bytes((a/(x+'.go.txt')).read_bytes())
f=p/'r4c4_qualification_test.go';s=f.read_text()
s=once(s,'return []*RunicPreview{a, b, c, z}', '''shared, _, err := r4c6Prepare(src,previewFile,"Compute",d)
 if err!=nil || shared==nil {t.Fatal("shared prepare",err)}
 return []*RunicPreview{a,b,c,z,shared}''')
f.write_text(s)
