#!/usr/bin/env python3
"""Scratch overlay; frozen producer, verifiers, guard and evaluators."""
import pathlib,sys
out=pathlib.Path(sys.argv[1])/'compiler'
prior=pathlib.Path(sys.argv[2])
here=pathlib.Path(__file__).resolve().parent
s=(prior/'r4c2/direct.go.txt').read_text()
(out/'r4c2_direct.go').write_text(s)
direct=(prior/'r4c2/qualification.go.txt').read_text()
direct=direct.replace('TestR4C2','TestR4C5Direct').replace('r4c2Pair','r4c5DirectPair').replace('r4c2Compare','r4c5DirectCompare').replace('r4c2Prefixes','r4c5DirectPrefixes').replace('r4c2Prepare','r4c5PreparePreview').replace('r4c2Admit','r4c5AdmitPreview')
(out/'r4c5_direct_qualification_test.go').write_text(direct)
# Copy independent direct admission verbatim except return boundary; retain
# numeric lift strictly within private preparation for independent proof checking.
admission=s[s.index('func r4c2Admit('):s.index('func r4c2Prepare(')]
def once(s,x,y):
 assert s.count(x)==1,x
 return s.replace(x,y)
admission=once(admission,'func r4c2Admit(source, file, name string, in r4c2Submission) (*RunicPreview, error)', 'func r4c5Admit(source, file, name string, in r4c2Submission) (*r3bPrivate, error)')
admission=once(admission,'\tp.stream.Code = nil\n','')
admission=once(admission,'return &RunicPreview{plan: p, name: file}, nil','return p, nil')
(out/'r4c5_admit_test.go').write_text('package compiler\nimport ("fmt"; "slices")\n'+admission)
(out/'r4c5_combine_test.go').write_bytes((here/'combine.go.txt').read_bytes())
(out/'r4c5_specific_test.go').write_bytes((here/'specific.go.txt').read_bytes())
q=(prior/'r4c4/qualification.go.txt').read_text().replace('r4c4','r4c5').replace('TestR4C4','TestR4C5')
q=q.replace('r4c5Claim','r4c4Claim').replace('r4c5Install','r4c4Install')
q=once(q,'return []*RunicPreview{a,b,c,z}', '''old,os,oe:=r4c4Prepare(src,previewFile,"Compute",d)
 if oe!=nil||os.declined!=""{t.Fatal("old route",oe,os)}
 r4c5Same(t,old,z)
 return []*RunicPreview{a,b,c,z,old}''')
(out/'r4c5_qualification_test.go').write_text(q)
(out/'r4c5_timing_test.go').write_bytes((here/'timing.go.txt').read_bytes())
