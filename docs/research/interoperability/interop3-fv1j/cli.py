"""Actual maintained CLI typed route and empty MAIN; independent profile negatives."""
from pathlib import Path
import json,subprocess,sys
from semantics import parse,ast,expected,require,verify
from oracle import run,inputs
bin=Path(sys.argv[1]).resolve();d=Path(sys.argv[2]);out=d/'cli-inputs';out.mkdir()
count=0
specs=[parse(l) for l in (d/'specs.jsonl').open('rb')]
for s in specs:
 id=s['id'];p=out/f'program{id:02}.sic';p.write_text(s['source'])
 ws=ast(s['source']);root=next(w for w in ws if w['name']=='Parent')
 for i in sorted(set([0,min(3,len(s['inputs'])-1)])):
  a=s['inputs'][i];r=run(ws,inputs(root,a),10000,0)
  proc=subprocess.run([str(bin),'runic-typed-research',str(p),'Parent',*a],capture_output=True,text=True,timeout=15)
  if r['returned']:require(proc.returncode==0 and proc.stdout==r['value']+'\n' and not proc.stderr,('CLI success',id,i,proc))
  else:require(proc.returncode!=0 and not proc.stdout and r['code'] in proc.stderr,('CLI refusal',id,i,proc))
  print(json.dumps(dict(id=id,input=i,status=proc.returncode,value=r['value'],code=r['code']),separators=(',',':')));count+=1
 proc=subprocess.run([str(bin),'run',str(p)],capture_output=True,text=True,timeout=15)
 require(proc.returncode==0 and not proc.stdout and not proc.stderr,('empty main',id,proc))
 print(json.dumps(dict(id=id,route='canonical-main',status=0,value=''),separators=(',',':')));count+=1
# Explicit invalid source forms. Root params may differ; negative tested against generated first main corpus only.
if len(specs)==32:
 s=specs[0]['source']
 negatives={
  'reserved-name':s.replace('SIGIL active','SIGIL answer').replace('BESTOW active','BESTOW answer'),
  'effect':s.replace('BESTOW acc','SAY: "outside profile"\nBESTOW acc'),
  'text-type':s.replace('SIGIL gate AS BOOLEAN','SIGIL gate AS TEXT'),
  'wrong-binding-domain':s.replace('SIGIL active AS BOOLEAN','SIGIL active AS INTEGER'),
  'duplicate-binding':s.replace('SIGIL acc AS INTEGER BE x','SIGIL acc AS INTEGER BE x\nSIGIL acc BE 2'),
  'unknown-call':s.replace('BESTOW acc','SUMMON WORK Missing WITH TRUE TO YIELD SIGIL outval\nBESTOW acc'),
  'call-cycle':s.replace('BESTOW acc','SUMMON WORK Parent WITH SIGIL gate, SIGIL x, SIGIL d TO YIELD SIGIL again\nBESTOW acc'),
  'bad-literal':s.replace('acc + 1','acc + 01'),
  'unknown-reference':s.replace('BESTOW acc','BESTOW unknown'),
  'main-effect':s.replace('WORK MAIN:\nCEASE WORK.','WORK MAIN:\nSAY: "outside profile"\nCEASE WORK.'),
 }
 for name,source in negatives.items():
  require(source!=s,'unchanged negative')
  try:expected(source)
  except (ValueError,KeyError,IndexError):pass
  else:raise ValueError(('independent profile accepted negative',name))
  p=out/f'negative-{name}.sic';p.write_text(source)
  proc=subprocess.run([str(bin),'runic-typed-research',str(p),'Parent','true','6','2'],capture_output=True,text=True,timeout=15)
  # A named WORK invocation excludes MAIN; leading zeros may be canonical legal;
  # these are independent-profile refusals, not claims that maintained rejects all.
  print(json.dumps(dict(negative=name,independent='refused',maintained_status=proc.returncode),separators=(',',':')))
 print('INTEROP3_SOURCE_PROFILE_NEGATIVES',len(negatives),file=sys.stderr)
print('INTEROP3_CLI_PASS',count,file=sys.stderr)
