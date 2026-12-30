#!/usr/bin/env python3
"""Actual CLI acceptance, independent source-shaped arithmetic oracle."""
import json,pathlib,subprocess,sys
binary=str(pathlib.Path(sys.argv[1]).resolve());p=pathlib.Path(sys.argv[2])
sys.set_int_max_str_digits(0)
def quot(a,b):
 if not b:raise ZeroDivisionError()
 return (abs(a)//abs(b))*(-1 if (a<0) != (b<0) else 1)
def rem(a,b):return a-quot(a,b)*b
def high(i,a,b):
 if i==0:return a-b if a>b else a+b
 if i==1:return quot(a,b) if a<0 else rem(a,b)
 for k in range(b,0,-1):
  if i==2:a=a+k if a<0 else a-k
  if i==3:a=quot(a,k) if a>k else a*k
  if i==4:a=(a+1 if k>2 else a-1) if a<0 else rem(a,k)
 return a
n=0
with (p/'cli.jsonl').open('w') as out:
 for row in map(json.loads,(p/'records.jsonl').open()):
  i=row['id'];f=p/f'fixture-{i}.sic';f.write_text(row['source'])
  for a,b in [(-7,-2),(-3,0),(0,0),(0,3),(5,3),(-6,4),(2,1),(9223372036854775808,3)]:
   args=['runic-nested',f.name,'Parent',str(a),str(b)]
   result=subprocess.run([binary,*args],cwd=p,capture_output=True,text=True)
   try:want=high(i,a,b)
   except ZeroDivisionError:assert result.returncode==1 and not result.stdout and 'C1-R010' in result.stderr,result
   else: assert result.returncode==0 and result.stdout==str(want)+'\n' and not result.stderr,result
   out.write(json.dumps(dict(id=i,a=a,b=b,status=result.returncode,stdout=result.stdout,stderr=result.stderr),separators=(',',':'))+'\n');n+=1
  # Canonical default MAIN remains empty, without accidental execution.
  r=subprocess.run([binary,'run',f.name],cwd=p,capture_output=True,text=True)
  assert r.returncode==0 and not r.stdout and not r.stderr,r
  out.write(json.dumps(dict(id=i,route='canonical-default',status=r.returncode,stdout=r.stdout,stderr=r.stderr),separators=(',',':'))+'\n');n+=1
print('FV1H_ACTUAL_CLI_PASS',n)
