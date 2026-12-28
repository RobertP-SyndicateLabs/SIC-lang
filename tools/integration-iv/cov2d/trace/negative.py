from pathlib import Path
import sys
p=Path('compiler/cov2c_evaluator.go');s=p.read_text();fault=sys.argv[1]
if fault=='omit-post':
 s=s.replace('e.checkLifetime(span)\n\t\t\tpending.phase = 3','pending.phase = 3',1)
elif fault=='premature-capture':
 s=s.replace('pending.phase = 2','pending.phase = 2\n if pending.capture != 0 { n,_:=pending.result.typedValue().asInteger();slots[pending.capture-1].bind(n);cov2cTrace(e,"capture",span,slots[pending.capture-1].read().String()) }',1)
 s=s.replace('slots[pending.capture-1].bind(n)\n\t\t\t\tcov2cTrace(e, "capture", span, slots[pending.capture-1].read().String())','_ = n',1)
elif fault=='swapped-args':
 s=s.replace('pending.result = e.invokeWithContext','if len(pending.args)>1 {pending.args[0],pending.args[1]=pending.args[1],pending.args[0]}\n pending.result = e.invokeWithContext',1)
elif fault=="capture-value":
 s=s.replace("slots[pending.capture-1].bind(n)", "one,_:=parseInteger(\"1\"); n,_=n.add(one); slots[pending.capture-1].bind(n)",1)
else: raise ValueError(fault)
assert s!=p.read_text()
p.write_text(s)
