#!/usr/bin/env python3
"""Trace scratch only; prove archived CLQ witness catches evaluator defects."""
from pathlib import Path
import sys,subprocess,os
root=Path(sys.argv[1]); f=root/'compiler/r4b_evaluator.go'
original=f.read_text()
controls=[
 ('omit-mutation-checkpoint',
  'if err := e.lifetime.err(); err != nil {\n\t\t\t\te.fail("C1-R018", span, err)\n\t\t\t}',
  '// deliberate negative: checkpoint omitted'),
 ('omit-grouped-charge',
  'case 32: // charge, lifetime\n\t\t\te.charge(1, span)',
  'case 32: // deliberate negative: charge omitted'),
]
try:
  for label,a,b in controls:
    assert original.count(a)==1,(label,a)
    f.write_text(original.replace(a,b))
    x=subprocess.run(['go','test','-pgo=off','./compiler','-run','^TestR4BCLQ$','-count=1','-v'],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    print(label,'status',x.returncode)
    print(x.stdout)
    assert x.returncode!=0 and 'CLQ row ' in x.stdout,'not an observed oracle mismatch'
finally:
  f.write_text(original)
