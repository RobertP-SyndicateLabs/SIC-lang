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
s=once(s,'result = v.plan.executeR3c1(e, frame)','''if v.plan.r4cCode != nil {
 result = v.plan.executeR4c4(e,frame)
 } else {
 result = v.plan.executeR3c1(e, frame)
 }''')
f.write_text(s)
s=(p/'r4c_evaluator.go').read_text().replace('executeR4c1(', 'executeR4c4(',1)
s=once(s,'case 14: // r1Op','case 24: // independently proved int64 negate\n temps[op.Z-1]=e.integerResult(integerFromInt64(-temps[op.X-1].small),nil,span).i\n case 14: // r1Op')
s=once(s,'case 15: // r1Op','''case 25: // independently proved int64 add
 n=integerFromInt64(left.small+right.small)
 case 26: // independently proved int64 subtract
 n=integerFromInt64(left.small-right.small)
 case 27: // independently proved int64 multiply
 n=integerFromInt64(left.small*right.small)
 case 15: // r1Op''')
(p/'r4c4_evaluator.go').write_text(s)
for x in ('combined','qualification','timing'):
 (p/('r4c4_'+x+'_test.go')).write_bytes((a/(x+'.go.txt')).read_bytes())
