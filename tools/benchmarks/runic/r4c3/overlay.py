#!/usr/bin/env python3
from pathlib import Path
import sys,subprocess
root=Path(sys.argv[1]);prior=Path(sys.argv[2]);p=root/'compiler';a=Path(__file__).resolve().parent
subprocess.check_call([sys.executable,str(prior/'overlay.py'),str(root)])
def once(s,x,y):
 assert s.count(x)==1,(x,s.count(x))
 return s.replace(x,y)
f=p/'runic_preview_codec.go';f.write_text(once(f.read_text(),'r4cTemps uint16','r4cTemps uint16\n r4c3Optimized bool'))
f=p/'canonical_bridge.go';f.write_text(once(f.read_text(),'if e.runicPreview.r4cCode != nil {','if e.runicPreview.r4c3Optimized {\n result = e.runicPreview.executeR4c3(e, frame)\n } else if e.runicPreview.r4cCode != nil {'))
for src,dest in [('lifetime','r4c3_lifetime.go'),('evaluate','r4c3_evaluator.go'),('qualification','r4c3_qualification_test.go'),('projection-qualification','r4c3_projection_test.go'),('measurement','r4c3_measurement_test.go'),('profile','r4c3_profile_test.go')]:
 (p/dest).write_bytes((a/(src+'.go.txt')).read_bytes())
