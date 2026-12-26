#!/usr/bin/env python3
# Apply only to a disposable exact Integration I checkout.
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'
def once(s,a,b):
    if s.count(a)!=1: raise SystemExit('exact overlay mismatch '+a)
    return s.replace(a,b)
f=p/'runic_preview_codec.go'
s=f.read_text()
s=once(s,'type r3bPrivate struct {','type r3bPrivate struct {\n\tr3c1Specialized bool // research-only admitted projection')
f.write_text(s)
f=p/'canonical_bridge.go'
s=f.read_text()
s=once(s,'result = e.runicPreview.executePC(e, frame)','if e.runicPreview.r3c1Specialized {\n\t\t\t\tresult = e.runicPreview.executeR3c1(e, frame)\n\t\t\t} else {\n\t\t\t\tresult = e.runicPreview.executePC(e, frame)\n\t\t\t}')
f.write_text(s)
# Original generic method is untouched; candidate shares identical code
# except the four explicit private opcodes. No per-op eligibility branch.
s=(p/'runic_preview_evaluator.go').read_text()
s='package compiler\n\nimport "fmt"\n\n'+s[s.index('func (p *r3bPrivate) executePC'):].replace('executePC(', 'executeR3c1(',1)
s=once(s,'case 14: // r1Op(canonical.OpNegate)','case 24: // independently proven int64 negate\n\t\t\tstack = append(stack, e.integerResult(integerFromInt64(-pop().small), nil, span).i)\n\t\tcase 14: // r1Op(canonical.OpNegate)')
s=once(s,'case 15: // r1Op(canonical.OpAdd)','case 25: // independently proven int64 add\n\t\t\t\tn = integerFromInt64(left.small + right.small)\n\t\t\tcase 26: // independently proven int64 subtract\n\t\t\t\tn = integerFromInt64(left.small - right.small)\n\t\t\tcase 27: // independently proven int64 multiply\n\t\t\t\tn = integerFromInt64(left.small * right.small)\n\t\t\tcase 15: // r1Op(canonical.OpAdd)')
(p/'r3c1_evaluator.go').write_text(s)
