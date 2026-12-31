#!/usr/bin/env python3
import pathlib,subprocess,sys,itertools,tempfile,json,hashlib,base64
sic,source=map(pathlib.Path,sys.argv[1:3]);sic=sic.resolve()
def run(*args):
 return subprocess.run([str(sic),*map(str,args)],capture_output=True)
text=source.read_text()
count=0
with tempfile.TemporaryDirectory() as tmp:
 p=pathlib.Path(tmp)/'case.sic'
 for gate,x,d in itertools.product([False,True],[-9,-2,0,2,9],[-3,-1,0,1,3]):
  want=str(gate and d!=0 and int(x/d)>0).lower()+'\n'
  args=[str(gate).lower(),str(x),str(d)]
  p.write_text(text.replace('WORK MAIN:\nCEASE WORK.',f'WORK MAIN:\nSIGIL g BE {str(gate).upper()}\nSIGIL n BE {x}\nSIGIL z BE {d}\nSUMMON WORK Parent WITH SIGIL g, SIGIL n, SIGIL z TO YIELD SIGIL result\nSAY: result\nCEASE WORK.'))
  nested=run('runic-typed-research',p,'Parent',*args)
  canonical=run('run',p)
  assert nested.returncode==canonical.returncode==0 and nested.stdout==canonical.stdout==want.encode(),(args,nested.stdout,nested.stderr,canonical.stdout,canonical.stderr,want)
  count+=1
  old=run('runic-nested',p,'Parent',*args)
  assert old.returncode!=0 and old.stdout==b''
 for bad in ['1','0','TRUE','False',' true','true ','']:
  r=run('runic-typed-research',source,'Parent',bad,'1','1');assert r.returncode!=0 and r.stdout==b''
 # Canonical CHECK refusal takes precedence over invalid host argument.
 p.write_text(text.replace('goOn BECOMES next','goOn BECOMES tally'))
 a=run('runic-typed-research',p,'Parent','TRUE','x','0');b=run('analyze','--canonical',p)
 assert a.returncode!=0 and b.returncode!=0 and b'C1-S005' in a.stderr and b'C1-S005' in b.stderr and a.stdout==b'',(a,b)
 # All of these manuscripts are valid canonical input; the named typed
 # route is independently restricted. No application effects may run.
 header=text[:text.index("WORK Parent")]
 bodies=[
  'WORK Parent MUST YIELD BOOLEAN:\nSAY: "MUST_NOT_PUBLISH"\nBESTOW TRUE\nCEASE WORK.',
  'WORK Parent MUST YIELD BOOLEAN:\nINVISIBLE SIGIL hidden BE TRUE\nBESTOW TRUE\nCEASE WORK.',
  'WORK Parent MUST YIELD BOOLEAN:\nEPHEMERAL SIGIL hidden BE TRUE\nBESTOW TRUE\nCEASE WORK.',
  'WORK Parent SEALED BY "secret" MUST YIELD BOOLEAN:\nBESTOW TRUE\nCEASE WORK.',
  'WORK Parent MUST YIELD TEXT:\nBESTOW "unsupported"\nCEASE WORK.',
  'WORK Parent MUST YIELD FRACTION:\nBESTOW FRACTION 1 OVER 3\nCEASE WORK.',
  'WORK Parent MUST YIELD BOOLEAN:\nSUMMON WORK Parent TO YIELD SIGIL result\nBESTOW result\nCEASE WORK.',
  'WORK Parent MUST YIELD INTEGER:\nSIGIL memory BE OBSERVE "memory.available"\nBESTOW memory\nCEASE WORK.',
 ]
 for body in bodies:
  p.write_text(header+body+'\nWORK MAIN:\nCEASE WORK.\n')
  static=run('analyze','--canonical',p)
  assert static.returncode==0,(body,static.stderr)
  denied=run('runic-typed-research',p,'Parent');assert denied.returncode!=0 and denied.stdout==b'' and b'MUST_NOT_PUBLISH' not in denied.stderr,(body,denied)
 denied=run('runic-typed-research',source,'MAIN');assert denied.returncode!=0 and denied.stdout==b''
 denied=run('runic-typed-research',source.with_name('monitor.sic'),'Reassess','100');assert denied.returncode!=0 and denied.stdout==b''
 print('COV4_CLI_CAPABILITY_REFUSALS',len(bodies)+2)
# No execution operation has leaked into the static AIC interface.
cap=run('aic','capabilities');m=json.loads(cap.stdout)
assert cap.returncode==0 and {k for k,v in m['operations'].items() if v['implemented']}=={'check','capabilities'}
sha=lambda b:hashlib.sha256(b).hexdigest()
src=source.read_bytes()
request={'schema_version':m['schema_version'],'operation':'runic-typed-research','baseline_commit':m['baseline_commit'],'baseline_tree':m['baseline_tree'],'manifest_sha256':sha(cap.stdout),'source_sha256':sha(src),'source_b64':base64.b64encode(src).decode()}
for result in [run('aic','runic-typed-research'),subprocess.run([str(sic),'aic','check'],input=json.dumps(request).encode(),capture_output=True)]:
    row=json.loads(result.stdout);assert result.returncode==3 and row['status']=='unsupported_request' and row['reason']=='unsupported_operation'
print('COV4_AIC_NO_EXECUTION_PASS 2')
print(f'COV4_CLI_ORACLE_PASS {count} exact canonical/v4/reference outputs, v3 refusals, 7 strict host negatives and static precedence')
