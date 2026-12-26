#!/usr/bin/env python3
"""Instrument a separate scratch trace checkout only; never benchmark it."""
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'; a=Path(__file__).resolve().parent
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
f=p/'canonical_bridge.go'
f.write_text(once(f.read_text(),'type canonicalExecutor struct {','type canonicalExecutor struct {\n r4c3Trace func(string,int,bool,sicInteger)\n r4c3Visit func(int,uint8)'))
for file in ('r4c_evaluator.go','r4c3_evaluator.go'):
 f=p/file;s=f.read_text()
 idx='op.X'
 consume='temps[op.Y-1]'
 s=once(s,'slots := make([]r2Slot, p.stream.Slots)','slots := make([]r2Slot, p.stream.Slots)\n if e.r4c3Trace!=nil {defer func(){for i,s:=range slots {e.r4c3Trace("exit",i,s.live,s.value)}}()}')
 s=once(s,'span := p.stream.Spans[pc]','span := p.stream.Spans[pc]\n if e.r4c3Visit!=nil {k:=op.Kind;if k==r4c3Skip{k=4};e.r4c3Visit(pc,uint8(k))}')
 s=once(s,f'slots[int({idx})].bind({consume})',f'slots[int({idx})].bind({consume})\n if e.r4c3Trace!=nil {{s:=slots[int({idx})];e.r4c3Trace("bind",int({idx}),s.live,s.value)}}')
 s=once(s,'slots[i].invalidate()','slots[i].invalidate()\n if e.r4c3Trace!=nil {s:=slots[i];e.r4c3Trace("clear",i,s.live,s.value)}')
 s=once(s,f'slots[int({idx})].read()\n\t\tcase 8:',f'slots[int({idx})].read()\n if e.r4c3Trace!=nil {{s:=slots[int({idx})];e.r4c3Trace("before",int({idx}),s.live,s.value)}}\n case 8:')
 s=once(s,f'slots[int({idx})].replace(next)',f'slots[int({idx})].replace(next)\n if e.r4c3Trace!=nil {{s:=slots[int({idx})];e.r4c3Trace("commit",int({idx}),s.live,s.value)}}')
 f.write_text(s)
(p/'r4c3_trace_test.go').write_bytes((a/'trace.go.txt').read_bytes())
