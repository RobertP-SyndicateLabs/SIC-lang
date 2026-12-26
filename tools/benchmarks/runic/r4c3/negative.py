#!/usr/bin/env python3
"""Trace scratch only; prove archived CLQ witness catches evaluator defects."""
from pathlib import Path
import sys,subprocess,os
root=Path(sys.argv[1]); f=root/'compiler/r4c3_evaluator.go'
original=f.read_text()
controls=[
 ('wrong-direct-value','right = p.stream.Constants[op.Y&^r4c3Literal]','right = temps[op.X-1]'),
 ('omit-mutation-checkpoint',
  'if err := e.lifetime.err(); err != nil {\n\t\t\t\te.fail("C1-R018", span, err)\n\t\t\t}',
  '// deliberate negative: checkpoint omitted'),
 ('omit-charge',
  'case 1: // r1Charge\n\t\t\te.charge(1, span)',
  'case 1: // deliberately omitted charge'),
 ('invert-branch',
  'if !condition {',
  'if condition {'),
]
try:
  for label,a,b in controls:
    assert original.count(a)==1,(label,a)
    f.write_text(original.replace(a,b))
    x=subprocess.run(['go','test','-pgo=off','./compiler','-run','^TestR4C3CLQ$','-count=1','-v'],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    print(label,'status',x.returncode)
    print(x.stdout)
    assert x.returncode!=0 and 'CLQ row ' in x.stdout,'not an observed oracle mismatch'
finally:
  f.write_text(original)
