#!/usr/bin/env python3
"""Apply only to the correctness checkout AFTER the ordinary overlay.
Never benchmark this build. Observe actual slot state and dispatch visits.
"""
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'; here=Path(__file__).resolve().parent
def once(s,a,b):
    assert s.count(a)==1,a
    return s.replace(a,b)
f=p/'canonical_bridge.go'
s=f.read_text()
s=once(s,'type canonicalExecutor struct {','type canonicalExecutor struct {\n r4bTrace func(string,int,bool,sicInteger)\n r4bVisit func(int,uint8)')
f.write_text(s)
for file in ('runic_preview_evaluator.go','r4b_evaluator.go'):
    f=p/file;s=f.read_text()
    s=once(s,'slots := make([]r2Slot, p.stream.Slots)','''slots := make([]r2Slot, p.stream.Slots)
    if e.r4bTrace!=nil {
        defer func(){for i,s:=range slots {e.r4bTrace("exit",i,s.live,s.value)}}()
    }''')
    s=once(s,'slots[int(op.A)].bind(pop())','''slots[int(op.A)].bind(pop())
    if e.r4bTrace!=nil {s:=slots[int(op.A)];e.r4bTrace("bind",int(op.A),s.live,s.value)}''')
    s=once(s,'slots[i].invalidate()','''slots[i].invalidate()
    if e.r4bTrace!=nil {s:=slots[i];e.r4bTrace("clear",i,s.live,s.value)}''')
    s=once(s,'slots[int(op.A)].read()\n\t\tcase 8:', '''slots[int(op.A)].read()
    if e.r4bTrace!=nil {s:=slots[int(op.A)];e.r4bTrace("before",int(op.A),s.live,s.value)}
    case 8:''')
    s=once(s,'slots[int(op.A)].replace(next)','''slots[int(op.A)].replace(next)
    if e.r4bTrace!=nil {s:=slots[int(op.A)];e.r4bTrace("commit",int(op.A),s.live,s.value)}''')
    if file=='r4b_evaluator.go':
        s=once(s,'slots[int(p.stream.Code[pc+1].A)].read()\n\t\t\tpc++\n\t\tcase 31:', '''slots[int(p.stream.Code[pc+1].A)].read()
        if e.r4bTrace!=nil {i:=int(p.stream.Code[pc+1].A);s:=slots[i];e.r4bTrace("before",i,s.live,s.value)}
        pc++
        case 31:''')
        s=once(s,'switch p.r4bHeads[pc] {','if e.r4bVisit!=nil {e.r4bVisit(pc,p.r4bHeads[pc])}\n switch p.r4bHeads[pc] {')
    else:
        s=once(s,'span := p.stream.Spans[pc]','span := p.stream.Spans[pc]\n if e.r4bVisit!=nil {e.r4bVisit(pc,uint8(op.Kind))}')
    f.write_text(s)
(p/'r4b_trace_test.go').write_text((here/'trace.go.txt').read_text())
