#!/usr/bin/env python3
from pathlib import Path
import sys,subprocess
p=Path(sys.argv[1])/'compiler';prior=Path(sys.argv[2]);here=Path(__file__).resolve().parent
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
subprocess.run([sys.executable,str(prior/'r4c5/overlay.py'),str(p.parent),str(prior)],check=True)
s=(prior/'r4c5/admission-generated.go.txt').read_text()
s=once(s,'func r4c5Admit(','func r4c7AdmitOwned(')
s=once(s,'\tv.Code = slices.Clone(v.Code)\n','')
(p/'r4c7_admit_test.go').write_text(s)
s=(p/'r4c_slots.go').read_text()
records=s[s.index('func r4cVerifyRecords('):s.index('// Reachable-flow checking')]
records=once(records,'func r4cVerifyRecords(','func r4c7VerifyRecords(')
records=once(records,'for pc, r := range v.Code {','for pc, r := range v.Code {\n if r.Kind>=24&&r.Kind<=27{r.Kind-=10}')
flow=s[s.index('func r4cVerifyFlow('):s.index('func uint32To16(')]
flow=once(flow,'func r4cVerifyFlow(','func r4c7VerifyFlow(')
flow=once(flow,'r := v.Code[pc]','r := v.Code[pc]\n if r.Kind>=24&&r.Kind<=27{r.Kind-=10}')
(p/'r4c7_records_test.go').write_text('package compiler\n'+records+flow)
s=(prior/'r3c1a/specialize.go.txt').read_text()
claim=s[s.index('func r3c1Claim('):s.index('// Independently check the actual executable records')]
claim=once(claim,'func r3c1Claim(p *r3bPrivate, c r3c1Certificate) ([]r3bRecord, error)','func r4c7ClaimTags(p *r3bPrivate, c r3c1Certificate) ([]r4cRecord, error)')
claim=once(claim,'ops := slices.Clone(p.stream.Code)','ops := p.r4cCode')
claim=once(claim,'for pc, op := range ops {','for pc, op := range p.stream.Code {')
s=(prior/'r3c2/conditional.go.txt').read_text()
checker=s[s.index('func r3c2VerifyProjection('):s.index('// The finite domain')]
checker=once(checker,'func r3c2VerifyProjection(p *r3bPrivate, domain []fcRange, c r3c1Certificate, ops []r3bRecord)','func r4c7CheckTags(p *r3bPrivate, domain []fcRange, c r3c1Certificate, ops []r4cRecord)')
checker=once(checker,'for pc, actual := range ops {\n\t\toriginal := p.stream.Code[pc]','for pc, slot := range ops {\n original := p.stream.Code[pc]\n actual := original\n actual.Kind = slot.Kind')
(p/'r4c7_tags_test.go').write_text('package compiler\nimport "fmt"\n'+claim+checker)
for name in ('unified','specific','timing'):(p/f'r4c7_{name}_test.go').write_bytes((here/(name+'.go.txt')).read_bytes())
direct=(prior/'r4c2/qualification.go.txt').read_text()
direct=direct.replace('TestR4C2','TestR4C7Direct').replace('r4c2Pair','r4c7DirectPair').replace('r4c2Compare','r4c7DirectCompare').replace('r4c2Prefixes','r4c7DirectPrefixes').replace('r4c2Prepare','r4c7PreparePreview').replace('r4c2Admit','r4c7AdmitPreview')
direct=once(direct,'!reflect.DeepEqual(z.plan.r4cCode, y.plan.r4cCode)','!r4c7NormalizedEqual(z.plan.r4cCode, y.plan.r4cCode)')
(p/'r4c7_direct_qualification_test.go').write_text(direct)
q=(prior/'r4c4/qualification.go.txt').read_text().replace('r4c4','r4c7').replace('TestR4C4','TestR4C7')
q=q.replace('r4c7Claim','r4c4Claim').replace('r4c7Install','r4c4Install')
q=once(q,'c,err:=r4c1Prepare(src,previewFile,"Compute");if err!=nil{t.Fatal(err)}','')
q=once(q,'return []*RunicPreview{a,b,c,z}', '''old,os,oe:=r4c4Prepare(src,previewFile,"Compute",d);if oe!=nil||os.declined!=""{t.Fatal(oe,os)}
 direct,ds,de:=r4c5Prepare(src,previewFile,"Compute",d);if de!=nil||ds.declined!=""{t.Fatal(de,ds)}
 shared,ss,se:=r4c6Prepare(src,previewFile,"Compute",d);if se!=nil||ss.declined!=""{t.Fatal(se,ss)}
 r4c7Same(t,shared,z)
 return []*RunicPreview{a,old,direct,shared,z}''')
(p/'r4c7_qualification_test.go').write_text(q)
