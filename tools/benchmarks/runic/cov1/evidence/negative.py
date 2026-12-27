"""Actual evaluator/admission sabotage in copied checkout; never retained."""
import subprocess,sys,os,pathlib
root=pathlib.Path(sys.argv[1]).resolve();out=pathlib.Path(sys.argv[2]).resolve()
ev=root/'compiler/runic_preview_evaluator.go';codec=root/'compiler/runic_preview_codec.go'
go=sys.argv[3]
controls=[
 ('wrap-min',ev,'n, err = canonicalIntegerQuotient(left, right)','n, err = canonicalIntegerQuotient(left, right); if left.large==nil && right.large==nil && left.small == -9223372036854775808 && right.small == -1 { n=left }','TestCOV1Oracle','differential budget='),
 ('floor-negative',ev,'n, err = canonicalIntegerQuotient(left, right)','n, err = canonicalIntegerQuotient(left, right); if err==nil&&left.sign()<0&&right.sign()>0 { r,_:=left.rem(right); if r.sign()!=0 { n,_=n.sub(integerFromInt64(1)) } }','TestCOV1Oracle','differential budget='),
 ('swapped-operands',ev,'n, err = left.rem(right)','n, err = right.rem(left)','TestCOV1Oracle','differential budget='),
 ('zero-suppression',ev,'n, err = canonicalIntegerQuotient(left, right)','n, err = canonicalIntegerQuotient(left, right); if right.sign()==0 { n=integerFromInt64(0); err=nil }','TestCOV1Oracle','differential budget='),
 ('wrong-span',ev,'n, err = left.rem(right)','n, err = left.rem(right); span=p.stream.Spans[pc-1]','TestCOV1Oracle','differential budget='),
 ('omitted-charge',ev,'e.charge(1, span)','// deliberately removed charge','TestCOV1Prefixes','differential budget='),
 ('omitted-mutation-poll',ev,'if err := e.lifetime.err(); err != nil {','if err := error(nil); err != nil {','TestCOV1Prefixes','differential budget='),
 ('shallow-stream',codec,'actual, e := r3bDecode(q)','q.Code = submitted.Code // deliberately retain submitted Code array in admission only\n actual, e := r3bDecode(q)','TestCOV1Admission','submitted alias'),
]
if len(sys.argv)>4:controls=[c for c in controls if c[0] in sys.argv[4:]]
for label,path,old,new,test,signal in controls:
 s=path.read_text();assert s.count(old)==1
 try:
  path.write_text(s.replace(old,new));p=subprocess.run([go,'test','-p=1','-pgo=off','./compiler','-run','^'+test+'$','-count=1','-v'],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
  (out/('negative-'+label+'.log')).write_text(p.stdout)
  assert p.returncode!=0 and signal in p.stdout and '--- FAIL: '+test in p.stdout,(label,p.returncode,p.stdout[:500])
  print('COV1_NEGATIVE_DETECTED',label,test,flush=True)
 finally:path.write_text(s)
print('COV1_NEGATIVES_PASS',len(controls))
