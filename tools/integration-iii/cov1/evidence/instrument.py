"""Trace-only disposable copy. Never apply to candidate or benchmark."""
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'
def edit(name,*replacements):
 f=p/name;s=f.read_text()
 for a,b in replacements:
  assert s.count(a)==1,(name,a,s.count(a))
  s=s.replace(a,b)
 f.write_text(s)
edit('canonical_bridge.go',
 ('type canonicalExecutor struct {','type canonicalExecutor struct {\n cov1Event func(string,canonical.Span,string)\n r4c1Trace func(string,int,bool,sicInteger)\n r4c1Visit func(int,uint8)'),
 ('func (e *canonicalExecutor) checkLifetime(\n\tspan canonical.Span,\n) {','func (e *canonicalExecutor) checkLifetime(\n\tspan canonical.Span,\n) {\n if e.cov1Event!=nil{e.cov1Event("poll",span,"")}'),
 ('} else {\n\t\t\tresult = e.passage(work.Body, frame)\n\t\t}', '} else {\n if e.cov1Event!=nil{defer func(){for _,p:=range work.Parameters {v,ok:=lookupRetainedSigilInteger(frame.sigils,p.Name);if !ok{panic("trace missing parameter")};e.cov1Event("exit "+p.Name,work.Span,v.String())}}()}\n result = e.passage(work.Body, frame)\n}'),
 ('\t\t\tinvisible,\n\t\t)\n\n\tcase canonical.Mutation:', '\t\t\tinvisible,\n\t\t)\n if e.cov1Event!=nil{v,ok:=lookupRetainedSigilInteger(frame.sigils,instruction.Name);if !ok{panic("trace bind")};e.cov1Event("bind",instruction.Span,v.String())}\n\n\tcase canonical.Mutation:'),
 ('fmt.Errorf("mutation requires existing binding"),\n\t\t\t)\n\t\t}\n\n\t\toutcome :=', 'fmt.Errorf("mutation requires existing binding"),\n\t\t\t)\n\t\t}\n if e.cov1Event!=nil{v,ok:=previous.canonical.asInteger();if !ok{panic("trace before")};e.cov1Event("before",instruction.Span,v.String())}\n\t\toutcome :='),
 ('// R4 assignment preserves preexisting invisibility.\n\t\tif err := publishComputedMutation', '// R4 assignment preserves preexisting invisibility.\n if e.cov1Event!=nil{e.cov1Event("mutation-poll",instruction.Span,"")}\n\t\tif err := publishComputedMutation'),
 ('e.fail("C1-R018", instruction.Span, err)\n\t\t}\n\n\tcase canonical.ClaimCore', 'e.fail("C1-R018", instruction.Span, err)\n\t\t}\n if e.cov1Event!=nil{v,ok:=lookupRetainedSigilInteger(owner.sigils,instruction.Name);if !ok{panic("trace commit")};e.cov1Event("commit",instruction.Span,v.String())}\n\n\tcase canonical.ClaimCore'),
 ('result := e.passage(branch.Body, newCanonicalFrame(frame))','child:=newCanonicalFrame(frame)\n result := e.passage(branch.Body, child)\n if !result.returned {e.cov1Clear(child,branch.Body)}'),
 ('result := e.passage(\n\t\t\t\tinstruction.Body,\n\t\t\t\tprivateIterationStorage(frame, needsFrame, compactCapture, privateReads),\n\t\t\t)','child:=privateIterationStorage(frame, needsFrame, compactCapture, privateReads)\n result := e.passage(instruction.Body,child)\n if child!=frame && !result.returned {e.cov1Clear(child,instruction.Body)}'),
 (') sicValue {\n\tif err != nil {\n\t\tcode := "C1-R010"',') sicValue {\n if e.cov1Event!=nil{if err!=nil{e.cov1Event("arithmetic-fail",span,err.Error())}else{e.cov1Event("arithmetic-result",span,value.String())}}\n\tif err != nil {\n\t\tcode := "C1-R010"'))
# Use actual child table values in successful scope exit; only immediate
# declarations own values there. Scope identity is the declaration span.
f=p/'canonical_bridge.go'
f.write_text(f.read_text()+'''
func(e *canonicalExecutor) cov1Clear(child *canonicalFrame,body []canonical.Instruction){
 if e.cov1Event!=nil {
   for _,i:=range body {if i.Kind==canonical.Establishment {
     if v,ok:=lookupRetainedSigilInteger(child.sigils,i.Name);ok {e.cov1Event("clear",i.Span,v.String())}
   }}
 }
}
''')
edit('canonical_accounting.go', (') {\n\te.checkLifetime(span)\n\n\tremaining :=',') {\n if e.cov1Event!=nil{e.cov1Event("charge",span,fmt.Sprint(cost))}\n\te.checkLifetime(span)\n\n\tremaining :='))
edit('observation_scope.go',('span canonical.Span,\n) {\n\te.checkLifetime(span)\n\tif err := e.observation.freshnessAt','span canonical.Span,\n) {\n if e.cov1Event!=nil{e.cov1Event("publication",span,"")}\n\te.checkLifetime(span)\n\tif err := e.observation.freshnessAt'))
edit('runic_preview_evaluator.go',
 ('slots := make([]r2Slot, p.stream.Slots)','''slots := make([]r2Slot, p.stream.Slots)
 if e.r4c1Trace!=nil {defer func(){for i,s:=range slots {e.r4c1Trace("exit",i,s.live,s.value)}}()}
 if e.cov1Event!=nil{defer func(){for i,param:=range p.work.Parameters{if slots[i].live{e.cov1Event("exit "+param.Name,p.work.Span,slots[i].value.String())}}}()}'''),
 ('span := p.stream.Spans[pc]','span := p.stream.Spans[pc]\n if e.r4c1Visit!=nil{e.r4c1Visit(pc,uint8(op.Kind))}'),
 ('stack = append(stack, p.stream.Constants[pc])','stack = append(stack, p.stream.Constants[pc])\n if e.cov1Event!=nil{e.cov1Event("arithmetic-result",span,p.stream.Constants[pc].String())}'),
 ('slots[int(op.A)].bind(pop())','''slots[int(op.A)].bind(pop())
 if e.r4c1Trace!=nil{s:=slots[int(op.A)];e.r4c1Trace("bind",int(op.A),s.live,s.value)}
 if e.cov1Event!=nil{e.cov1Event("bind",span,slots[int(op.A)].read().String())}'''),
 ('slots[i].invalidate()','''if e.cov1Event!=nil&&slots[i].live{for k,x:=range p.stream.Code{if x.Kind==6&&int(x.A)==i{e.cov1Event("clear",p.stream.Spans[k],slots[i].read().String());break}}}
 slots[i].invalidate()
 if e.r4c1Trace!=nil{s:=slots[i];e.r4c1Trace("clear",i,s.live,s.value)}'''),
 ('slots[int(op.A)].read()\n\t\tcase 8:', '''slots[int(op.A)].read()
 if e.r4c1Trace!=nil{s:=slots[int(op.A)];e.r4c1Trace("before",int(op.A),s.live,s.value)}
 if e.cov1Event!=nil{e.cov1Event("before",span,slots[int(op.A)].read().String())}
 case 8:'''),
 ('if err := e.lifetime.err(); err != nil {','if e.cov1Event!=nil{e.cov1Event("mutation-poll",span,"")}\n if err := e.lifetime.err(); err != nil {'),
 ('slots[int(op.A)].replace(next)','''slots[int(op.A)].replace(next)
 if e.r4c1Trace!=nil{s:=slots[int(op.A)];e.r4c1Trace("commit",int(op.A),s.live,s.value)}
 if e.cov1Event!=nil{e.cov1Event("commit",span,slots[int(op.A)].read().String())}'''))
# Derive the trace harness from the maintained fingerprint runner: same
# independently instantiated canonical reference, no altered semantics.
s=(p/'runic_preview_differential_test.go').read_text()
func=s[s.index('func previewRun('):s.index('func previewReference(')]
func=func.replace('func previewRun(', 'func cov1TraceRun(').replace('runic bool) (f previewFingerprint)', 'runic bool, events *[]cov1EventRow) (f previewFingerprint)')
func=func.replace('if runic {','e.cov1Event=func(kind string,span canonical.Span,value string){*events=append(*events,cov1EventRow{kind,span,fmt.Sprintf("%x",sha256.Sum256([]byte(value)))})}\n if runic {',1)
(p/'cov1_trace_test.go').write_text('''package compiler
import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "reflect"
 "testing"
 "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)
type cov1EventRow struct {Kind string;Span canonical.Span;ValueSHA string}
'''+func+'''
func TestCOV1OrderedTrace(t *testing.T){
 file,e:=os.Create(os.Getenv("SIC_COV1_EVIDENCE")+"/ordered-traces.jsonl");if e!=nil{t.Fatal(e)};defer file.Close()
 enc:=json.NewEncoder(file)
 count,visits,bindings,commits,clears:=0,0,0,0,0
 for _,r:=range cov1Prefixes(t){
 p,w:=cov1Prepare(t,r.Source)
 compare:=func(b,at int)previewFingerprint{
 var x,y []cov1EventRow
 a:=cov1TraceRun(p.plan,w,r.Args,b,at,false,&x);z:=cov1TraceRun(p.plan,p.plan.work,r.Args,b,at,true,&y)
 if a!=z||!reflect.DeepEqual(x,y){idx:=0;for idx<len(x)&&idx<len(y)&&x[idx]==y[idx]{idx++};t.Fatalf("%s b=%d at=%d mismatch events at %d, canonical len=%d Runic len=%d canonical=%+v Runic=%+v\\nx=%+v\\ny=%+v",r.Name,b,at,idx,len(x),len(y),a,z,x,y)}
 count++;visits+=len(x);for _,v:=range x{switch v.Kind{case "bind":bindings++;case "commit":commits++;case "clear":clears++}}
 if err:=enc.Encode(struct{Name string;Budget,At int;Events []cov1EventRow}{r.Name,b,at,x});err!=nil{t.Fatal(err)}
 return a
 }
 full:=compare(1000,0)
 for b:=0;b<=full.steps+1;b++{compare(b,0)}
 for at:=1;at<=full.polls+1;at++{compare(1000,at);compare(1,at)}
 for b:=0;b<=full.steps+1;b++{for _,at:=range []int{b+1,b+2,b+3}{compare(b,at)}}
 }
 t.Logf("COV1_TRACE %d independently equal ordered traces of %d events; binds=%d commits=%d clears=%d",count,visits,bindings,commits,clears)
}
''')
