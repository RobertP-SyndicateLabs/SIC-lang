#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local GOWORK=off
unset GOFLAGS
d="$(cd "$(dirname "$0")" && pwd)"
repo="$(git -C "$d" rev-parse --show-toplevel)"
w="$(mktemp -d)"
echo "R.2b scratch: $w"
baseline=ef70e8da56827e913befd8228362f090f64dc88d
test "$(git -C "$repo" rev-parse "$baseline^{tree}")" = b212c327553c8b877734de411fd02b5c46175e29
test "$(go env GOVERSION)" = go1.26.4
git -C "$repo" archive "$baseline" | tar -x -C "$w"
for f in lowering evaluate differential benchmark structural distribution fidelity fidelity_test phases mutation iteration; do cp "$d/$f.go.txt" "$w/compiler/r1_${f}_test.go"; done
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
cd "$w"
go test -pgo=off -count=1 -v -run '^TestRunicR1' ./compiler
if [[ "${R1_RACE:-0}" == 1 ]]; then go test -pgo=off -race -count=1 -run '^TestRunicR1' ./compiler; fi
if [[ "${R1_BENCH:-0}" == 1 ]]; then go test -pgo=off -run '^$' -bench '^BenchmarkRunicR1$' -benchmem -benchtime=150ms -count=5 ./compiler; fi
