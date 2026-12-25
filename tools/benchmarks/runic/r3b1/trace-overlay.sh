#!/usr/bin/env bash
set -euo pipefail
w="$1"
python3 - "$w/compiler/canonical_bridge.go" <<'PY'
import pathlib,sys
p=pathlib.Path(sys.argv[1]); s=p.read_text()
old='type canonicalExecutor struct {'
if s.count(old)!=1: raise SystemExit("executor anchor mismatch")
s=s.replace(old,old+'\n r1Body func(*canonicalExecutor,*canonical.Undertaking,*canonicalFrame) canonicalResult\n r1Trace func(string,canonical.Span)\n r2SlotTrace func(string,int,bool,string)')
old='result := e.passage(work.Body, frame)'
if s.count(old)!=1: raise SystemExit("invocation anchor mismatch")
s=s.replace(old,'var result canonicalResult\n if e.r1Body != nil {result=e.r1Body(e,work,frame)} else {result=e.passage(work.Body,frame)}')
p.write_text(s)
def insert(path, old, new):
    f=p.parent/path
    v=f.read_text()
    if v.count(old)!=1: raise SystemExit("trace anchor mismatch: "+path)
    f.write_text(v.replace(old,new))
insert("canonical_bridge.go","if err := e.lifetime.err(); err != nil {","if e.r1Trace != nil {e.r1Trace(\"lifetime\",span)}\n if err := e.lifetime.err(); err != nil {")
insert("canonical_bridge.go","instruction.Capture,\n\t\t\t\tresult.typedValue(),\n\t\t\t\tinstruction.Span,\n\t\t\t\tfalse,\n\t\t\t)","instruction.Capture,\n\t\t\t\tresult.typedValue(),\n\t\t\t\tinstruction.Span,\n\t\t\t\tfalse,\n\t\t\t)\n if e.r1Trace != nil {e.r1Trace(\"capture-published\",instruction.Span)}")
insert("canonical_accounting.go","e.steps += cost","e.steps += cost\n if e.r1Trace != nil {e.r1Trace(\"charged\",span)}")
insert("observation_scope.go","e.checkLifetime(span)\n\tif err := e.observation.freshnessAt","if e.r1Trace != nil {e.r1Trace(\"historical-publication\",span)}\n e.checkLifetime(span)\n\tif err := e.observation.freshnessAt")
insert("observation_publication.go","e.checkObservationPublication(span)","if e.r1Trace != nil {e.r1Trace(\"value-publication\",span)}\n e.checkObservationPublication(span)")
# Scratch-only ordered mutation observation; no change to canonical lifetime or storage.
insert("canonical_bridge.go", "outcome := e.evaluateOutcome(\n\t\t\tinstruction.Expression,\n\t\t\tframe,\n\t\t)\n\n\t\tif !canonicalReplacementMatches(previous, outcome)", "mutationCommitted := false; if e.r1Trace != nil && previous.canonical.kind == valueInteger {e.r1Trace(\"mutation-before:\"+previous.canonical.i.String(),instruction.Span); defer func(){if !mutationCommitted {entry,_,_:=readSigilBinding(owner.sigils,instruction.Name);e.r1Trace(\"mutation-aborted:\"+entry.canonical.i.String(),instruction.Span)}}()}\n outcome := e.evaluateOutcome(\n\t\t\tinstruction.Expression,\n\t\t\tframe,\n\t\t)\n\n\t\tif !canonicalReplacementMatches(previous, outcome)")
insert("canonical_bridge.go", "if err := publishComputedMutation(e.lifetime, owner.sigils, instruction.Name, canonicalEntry(outcome.value), outcome.tainted); err != nil {\n\t\t\te.fail(\"C1-R018\", instruction.Span, err)\n\t\t}", "if e.r1Trace != nil && previous.canonical.kind == valueInteger {e.r1Trace(\"mutation-gate:\"+previous.canonical.i.String(),instruction.Span)}\n if err := publishComputedMutation(e.lifetime, owner.sigils, instruction.Name, canonicalEntry(outcome.value), outcome.tainted); err != nil {\n\t\t\te.fail(\"C1-R018\", instruction.Span, err)\n\t\t}\n mutationCommitted = true; if e.r1Trace != nil && outcome.value.kind == valueInteger {entry,_,_:=readSigilBinding(owner.sigils,instruction.Name);e.r1Trace(\"mutation-published:\"+entry.canonical.i.String(),instruction.Span)}")
# Split only the scratch frontend's original Check body to measure validation
# after fresh parsing; Check still invokes the exact same semantic validator.
q=p.parent.parent/"canonical/validate.go"
s=q.read_text()
old="\tvalidator := &semanticValidator{\n\t\tsource: name,"
if s.count(old)!=1: raise SystemExit("CHECK phase anchor mismatch")
s=s.replace(old,"return R1ResearchValidateParsed(manuscript,name)\n}\nfunc R1ResearchValidateParsed(manuscript *Manuscript,name string)(result *Manuscript,err error){\n"+old)
q.write_text(s)
PY
python3 - "$w/compiler" <<'PY2'
import pathlib,sys
d=pathlib.Path(sys.argv[1])
p=d/'r1_evaluate_test.go'
s=p.read_text()
a='type r1Prepared struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n r3bTracePlan *r3bPrivate')
a='return r1PreparePrivate(m, name, private)'
assert s.count(a)==2
s=s.replace(a,'p,err:=r1PreparePrivate(m,name,private); if err!=nil{return nil,err}; p.r3bTracePlan,err=r3bFull(source);return p,err')
p.write_text(s)
p=d/'r1_fidelity_test.go'
s=p.read_text()
a='return r1PreparePrivate(m, name, p)'
assert s.count(a)==1
s=s.replace(a,'ready,err:=r1PreparePrivate(m,name,p);if err!=nil{return nil,err};ready.r3bTracePlan,err=r3bFull(source);return ready,err')
p.write_text(s)
p=d/'r1_differential_test.go'
s=p.read_text()
a='func r2RunSlots('
assert s.count(a)==1
p.write_text(s.replace(a,'func r2RunSlotsReference('))
PY2
