#!/usr/bin/env python3
from pathlib import Path
import sys,hashlib
p=Path(sys.argv[1])/'compiler'; a=Path(__file__).resolve().parent
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
def edit(file,x,y):
 f=p/file; f.write_text(once(f.read_text(),x,y))
assert hashlib.sha256((a/'slots.go.txt').read_bytes()).hexdigest()=='e8650e654c1912ff2e21607c4d072e26b8eb98f9ff4c6ba4fc8d4d26478f8723'
assert hashlib.sha256((a/'representation-qualification.go.txt').read_bytes()).hexdigest()=='791cfd560fcca93b2bed01320a79d46c7779708d18cf8feae7770fabb1997cc4'
edit('runic_preview_codec.go','type r3bPrivate struct {','type r3bPrivate struct {\n r4cCode []r4cRecord // verified private explicit-slot stream\n r4cTemps uint16')
edit('canonical_bridge.go','result = e.runicPreview.executePC(e, frame)','if e.runicPreview.r4cCode != nil {\n result = e.runicPreview.executeR4c1(e, frame)\n } else {\n result = e.runicPreview.executePC(e, frame)\n }')
for source,dest in [('slots','r4c_slots.go'),('representation-qualification','r4c_repr_test.go'),('prepare','r4c_prepare.go'),('evaluate','r4c_evaluator.go'),('qualification','r4c_qualification_test.go'),('measurement','r4c_measurement_test.go')]:
 (p/dest).write_bytes((a/(source+'.go.txt')).read_bytes())
