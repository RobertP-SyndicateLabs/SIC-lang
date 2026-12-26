#!/usr/bin/env python3
from pathlib import Path
import sys
root=Path(sys.argv[1]); here=Path(__file__).resolve().parent; p=root/'compiler'
def once(s,a,b):
    assert s.count(a)==1,a
    return s.replace(a,b)
f=p/'runic_preview_codec.go'
f.write_text(once(f.read_text(),'type r3bPrivate struct {','type r3bPrivate struct {\n r4bHeads []uint8 // research-only verified private block map'))
f=p/'canonical_bridge.go'
f.write_text(once(f.read_text(),'result = e.runicPreview.executePC(e, frame)','if e.runicPreview.r4bHeads != nil {\n result = e.runicPreview.executeR4b(e, frame)\n } else {\n result = e.runicPreview.executePC(e, frame)\n }'))
(p/'r4b_blocks.go').write_text((here/'blocks.go.txt').read_text())
s=(p/'runic_preview_evaluator.go').read_text()
s='package compiler\n\nimport "fmt"\n\n'+s[s.index('func (p *r3bPrivate) executePC'):].replace('executePC(', 'executeR4b(',1)
s=once(s,'span := p.stream.Spans[pc]\n\t\tswitch op.Kind {','span := p.stream.Spans[pc]\n\t\tswitch p.r4bHeads[pc] {')
s=once(s,'case 1: // r1Charge','''case 24: // lifetime, charge, literal
            e.checkLifetime(span)
            e.charge(1, p.stream.Spans[pc+1])
            stack=append(stack,p.stream.Constants[pc+2])
            pc+=2
        case 25: // lifetime, charge, load
            e.checkLifetime(span)
            e.charge(1,p.stream.Spans[pc+1])
            stack=append(stack,slots[int(p.stream.Code[pc+2].A)].read())
            pc+=2
        case 26: // charge, charge, literal
            e.charge(1,span)
            e.charge(1,p.stream.Spans[pc+1])
            stack=append(stack,p.stream.Constants[pc+2])
            pc+=2
        case 27: // charge, charge, load
            e.charge(1,span)
            e.charge(1,p.stream.Spans[pc+1])
            stack=append(stack,slots[int(p.stream.Code[pc+2].A)].read())
            pc+=2
        case 28: // charge, literal
            e.charge(1,span)
            stack=append(stack,p.stream.Constants[pc+1])
            pc++
        case 29: // charge, load
            e.charge(1,span)
            stack=append(stack,slots[int(p.stream.Code[pc+1].A)].read())
            pc++
        case 30: // charge, mutation begin
            e.charge(1,span)
            slots[int(p.stream.Code[pc+1].A)].read()
            pc++
        case 31: // charge, historical publication check
            e.charge(1,span)
            e.checkObservationPublication(p.stream.Spans[pc+1])
            pc++
        case 32: // charge, lifetime
            e.charge(1,span)
            e.checkLifetime(p.stream.Spans[pc+1])
            pc++
        case 33: // two distinct lifetime checks
            e.checkLifetime(span)
            e.checkLifetime(p.stream.Spans[pc+1])
            pc++
        case 34: // lifetime, charge
            e.checkLifetime(span)
            e.charge(1,p.stream.Spans[pc+1])
            pc++
        case 1: // r1Charge''')
(p/'r4b_evaluator.go').write_text(s)
for fixture in ('qualification','measurement'):
    (p/f'r4b_{fixture}_test.go').write_text((here/f'{fixture}.go.txt').read_text())
