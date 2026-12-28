from pathlib import Path
def change(path,old,new,count=1):
 p=Path(path);s=p.read_text();assert s.count(old)>=count,(path,old);p.write_text(s.replace(old,new,count))
# trace only, never in ordinary candidate.
for path in ['compiler/canonical_bridge.go','compiler/cov2c_evaluator_test.go']:
 change(path,'e.calls++\n','e.calls++\n cov2cTrace(e,"enter",span,work.Name)\n')
 change(path,'e.calls--\n','cov2cTrace(e,"leave",span,work.Name)\n e.calls--\n')
 change(path,'return result, nil\n\t})','cov2cTrace(e,"owned-result",work.Span,work.Name)\n return result, nil\n\t})')
change('compiler/canonical_bridge.go','dependency := e.consequenceObservation()','cov2cTrace(e,"refusal",span,code)\n dependency := e.consequenceObservation()')
change('compiler/canonical_bridge.go','if err := e.lifetime.err(); err != nil {','cov2cTrace(e,"poll",span,"")\n if err := e.lifetime.err(); err != nil {')
change('compiler/canonical_accounting.go','e.checkLifetime(span)','cov2cTrace(e,"charge",span,fmt.Sprint(cost))\n e.checkLifetime(span)')
change('compiler/canonical_bridge.go','e.steps', 'e.steps',0)
change('compiler/canonical_bridge.go','result := e.invokeWithContext(\n\t\t\ttarget,','cov2cTrace(e,"call",instruction.Span,target.Name)\n result := e.invokeWithContext(\n\t\t\ttarget,')
change('compiler/canonical_bridge.go','e.checkLifetime(instruction.Span)\n\n\t\t// A failed invocation','cov2cTrace(e,"call-restored",instruction.Span,"")\n e.checkLifetime(instruction.Span)\n\n\t\t// A failed invocation')
change('compiler/canonical_bridge.go','result.typedValue(),\n\t\t\t\tinstruction.Span,\n\t\t\t\tfalse,\n\t\t\t)\n\t\t}', 'result.typedValue(),\n\t\t\t\tinstruction.Span,\n\t\t\t\tfalse,\n\t\t\t)\n cov2cTrace(e,"capture",instruction.Span,"")\n } else {cov2cTrace(e,"discard",instruction.Span,"")}')
change('compiler/canonical_bridge.go','if err := publishComputedMutation(e.lifetime,','cov2cTrace(e,"mutation-poll",instruction.Span,"")\n if err := publishComputedMutation(e.lifetime,')
change('compiler/cov2c_evaluator_test.go','if err := e.lifetime.err(); err != nil {','cov2cTrace(e,"mutation-poll",span,"")\n if err := e.lifetime.err(); err != nil {')
change('compiler/cov2c_evaluator_test.go','pending.result = e.cov2cInvoke','cov2cTrace(e,"call",span,target.Name)\n pending.result = e.cov2cInvoke')
change('compiler/cov2c_evaluator_test.go','pending.phase = 2','cov2cTrace(e,"call-restored",span,"")\n pending.phase = 2')
change('compiler/cov2c_evaluator_test.go','slots[pending.capture-1].bind(n)\n\t\t\t}','slots[pending.capture-1].bind(n)\n cov2cTrace(e,"capture",span,"")\n } else {cov2cTrace(e,"discard",span,"")}')
