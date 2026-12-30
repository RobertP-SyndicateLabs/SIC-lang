#!/usr/bin/env python3
import json,pathlib,subprocess,sys
sic=pathlib.Path(sys.argv[1]).resolve()
p=pathlib.Path(sys.argv[2]).resolve()
def leaf(id,a,b):
 if id==0:return a+b
 if b==0:raise ZeroDivisionError
 return abs(a)//abs(b)*(-1 if (a<0)!=(b<0) else 1)
def answer(id,a,b):
 while b>0:
  if a<0:
   a=a+b if b>1 else a-b
   a=leaf(id,a,b)
  else:
   c=b
   while c>1:a+=1;c-=1
   a=leaf(id,a,c)
  b-=1
 return leaf(id,a,b)
with (p/'cli.jsonl').open('w') as out:
 n=0
 for row in map(json.loads,(p/'records.jsonl').open()):
  id=row['id']; path=p/f'fixture-{id}.sic';path.write_text(row['source'])
  r=subprocess.run([sic,'run',path.name],cwd=p,text=True,capture_output=True)
  assert (r.returncode,r.stdout,r.stderr)==(0,'',''),r
  out.write(json.dumps({'id':id,'route':'canonical-main','status':0,'stdout':''})+'\n');n+=1
  for a,b in [(-3,2),(2,2),(0,1),(-3,0),(9223372036854775808,1),(7,-2)]:
   r=subprocess.run([sic,'runic-nested',path.name,'Parent',str(a),str(b)],cwd=p,text=True,capture_output=True)
   try:
    v=answer(id,a,b);assert (r.returncode,r.stdout,r.stderr)==(0,str(v)+'\n',''),r
    status='ok'
   except ZeroDivisionError:
    assert r.returncode==1 and not r.stdout and 'C1-R010' in r.stderr,r
    status='zero-divisor'
   out.write(json.dumps({'id':id,'route':'runic-nested','a':a,'b':b,'status':status,'stdout':r.stdout,'stderr':r.stderr})+'\n');n+=1
 print('FV1I_CLI_PARITY',n)
