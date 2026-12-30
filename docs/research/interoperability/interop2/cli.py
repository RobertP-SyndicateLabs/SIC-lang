"""Actual maintained named nested route CLI and canonical empty MAIN controls."""
from pathlib import Path
import json,subprocess,sys
from semantics import FIXTURES,ast,equal
from oracle import run
bin=Path(sys.argv[1]).resolve();out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
count=0
for id,s in FIXTURES.items():
 p=out/f'program{id:02}.sic';p.write_text(s['source'])
 # Two ordinary inputs plus empty default MAIN. No huge command-line values.
 for i in [0,3]:
  a=s['inputs'][i];r=run(ast(s['source']),list(map(int,a)),10000,0)
  proc=subprocess.run([str(bin),'runic-nested',str(p),'Parent',*a],capture_output=True,text=True,check=False,timeout=10)
  if r['returned']:
   assert proc.returncode==0 and proc.stdout==r['value']+'\n' and not proc.stderr,(id,i,proc)
  else:
   assert proc.returncode!=0 and not proc.stdout and r['code'] in proc.stderr,(id,i,proc)
  print(json.dumps(dict(id=id,input=i,status=proc.returncode,value=r['value'],code=r['code']),separators=(',',':')));count+=1
 proc=subprocess.run([str(bin),'run',str(p)],capture_output=True,text=True,check=False,timeout=10)
 assert proc.returncode==0 and not proc.stdout and not proc.stderr,(id,proc)
 print(json.dumps(dict(id=id,route='canonical-main',status=0,value=''),separators=(',',':')));count+=1
print('INTEROP2_CLI_PASS',count,file=sys.stderr)
