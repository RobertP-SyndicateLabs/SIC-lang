import sys,shutil,subprocess,tempfile
from pathlib import Path
base,overlay,where=map(lambda x:Path(x).resolve(),sys.argv[1:4])
source=overlay.read_text()
cases=[
 ('nested-call','TestFRESH6SupplementNestedWithDirect','\t\tdefault:\n\t\t\treturn false','\t\tdefault:\n\t\t\tcontinue'),
 ('missing-start','TestFRESH6SupplementTimestampStart','!start.IsZero() && ',''),
 ('missing-completion','TestFRESH6SupplementTimestampCompletion','!end.IsZero() && ',''),
]
def run(label,test,code,expect_fail):
 with tempfile.TemporaryDirectory(prefix='fresh6-supp-') as tmp:
  w=Path(tmp)/'work';shutil.copytree(base,w)
  (w/'compiler/fresh6_candidate_test.go').write_text(code)
  shutil.copyfile(where/'fresh6_supplemental_test.go.in',w/'compiler/fresh6_supplemental_test.go')
  r=subprocess.run(['go','test','-count=1','-v','-run',test,'./compiler'],cwd=w,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
  (where/(label+'.log')).write_text(r.stdout)
  if expect_fail:assert r.returncode!=0 and '--- FAIL: TestFRESH6Supplement' in r.stdout and 'panic:' not in r.stdout and 'build failed' not in r.stdout,(label,r.stdout)
  else:assert r.returncode==0,(label,r.stdout)
run('baseline','^TestFRESH6Supplement',source,False)
for label,test,o,n in cases:
 assert o in source
 run(label,'^'+test+'$',source.replace(o,n,1),True)
 print('FRESH6_SUPPLEMENT_CAUGHT',label,flush=True)
print('FRESH6_SUPPLEMENT_BASELINE_PASS mutations_caught=3',flush=True)
