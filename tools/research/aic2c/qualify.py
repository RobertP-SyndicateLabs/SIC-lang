import base64,hashlib,json,pathlib,re,subprocess,sys,tempfile,shutil
from skills_ref.validator import validate
from skills_ref.parser import read_properties
root=pathlib.Path(__file__).resolve().parent
skill=root/'sic-authoring'; assets=skill/'assets'
repo,sic,aic=map(lambda p:pathlib.Path(p).resolve(),sys.argv[1:4])
def sha(b):return hashlib.sha256(b).hexdigest()
def run(args, data=None, cwd=None):
 p=subprocess.run(list(map(str,args)),input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,cwd=cwd,timeout=15)
 return p.returncode,p.stdout,p.stderr
assert not validate(skill)
m=read_properties(skill)
print('FORMAT_PASS',m.name)
with tempfile.TemporaryDirectory() as t:
 for kind,old,new in [('name','name: sic-authoring','name: SIC-authoring'),('description','description: Author,','unknown-field: Author,'),('metadata','  version: "0.1-research"','  version: ["bad"]')]:
  d=pathlib.Path(t)/'sic-authoring';d.mkdir(exist_ok=True);(d/'SKILL.md').write_text((skill/'SKILL.md').read_text().replace(old,new))
  assert validate(d),kind
 print('FORMAT_NEGATIVES_PASS',3)
links=0
for f in skill.rglob('*.md'):
 for target in re.findall(r'\]\(([^)]+)\)',f.read_text()):
  p=(f.parent/target).resolve();assert p.is_relative_to(skill) and p.is_file(),target;links+=1
print('LINKS_PASS',links)
cap=run([aic,'capabilities']);assert cap[0]==0 and cap[2]==b'' and cap[1]==(assets/'capabilities.json').read_bytes()
manifest=json.loads(cap[1]); assert manifest['baseline_commit']=='5799f03faa4d7e4491b0a76b1af3b824d3070f25'
reg=manifest['diagnostic_registry'];raw=(repo/reg['path']).read_bytes();assert sha(raw)==reg['sha256'];regj=json.loads(raw)
assert len(regj['identities'])==53 and len(regj['source_sha256'])==29 and len(manifest['check_diagnostics'])==31
bycode={r['code']:r for r in regj['identities']}
for r in manifest['check_diagnostics']:
 assert (r['phase'],r['meaning'])==(bycode[r['code']]['family'],bycode[r['code']]['meaning'])
for name,h in regj['source_sha256'].items(): assert sha((repo/name).read_bytes())==h
for name,h in manifest['language_capability_boundary']['authority_sha256'].items():assert sha((repo/name).read_bytes())==h
print('CAPABILITIES_PASS',sha(cap[1]),'registry',53,'source hashes',29,'authority',11)
def witness(label,args,status,stdout=None,err=None):
 code,out,e=run(args,cwd=assets)
 assert code==status,(label,code,out,e)
 if stdout is not None:assert out==stdout,(label,out)
 if err is not None:assert err in e,(label,e)
 print(json.dumps({'case':label,'status':code,'stdout':out.decode(),'stderr':e.decode()},sort_keys=True))
witness('usage',[sic],1,b'usage: sic <command> [args]\n')
for n,k in [('reserve',2),('refuse',2),('fraction',1),('nested',3),('quotient',2),('remainder',2),('unknown',0)]:
 file=n+'.sic'
 witness('check-'+n,[sic,'analyze','--canonical',file],0 if k else 1,('canonical analyze OK works=%d\n'%k).encode() if k else b'',None if k else b'C1-S004')
 src=(assets/file).read_bytes()
 q={k:manifest[k] for k in ('schema_version','baseline_commit','baseline_tree')}
 q.update(operation='check',manifest_sha256=sha(cap[1]),source_sha256=sha(src),source_b64=base64.b64encode(src).decode())
 code,out,e=run([aic,'check'],json.dumps(q).encode());r=json.loads(out)
 assert not e and code==(0 if k else 1) and r['source_sha256']==sha(src)
 if k:assert r['status']=='check_passed' and r['work_count']==k
 else: assert r['diagnostic']['code']=='C1-S004' and b'MissingSentinel' not in out
 print(json.dumps({'case':'aic-'+n,'status':code,'response':r},sort_keys=True))
# explicit bounded requests; unsupported operation as request field is not a source refusal
for name,changes,expected in [('stale',{'baseline_commit':'0'*40},2),('invalid-hash',{'source_sha256':'0'*64},2),('unsupported',{'operation':'run'},3)]:
 qq=dict(q,**changes);code,out,e=run([aic,'check'],json.dumps(qq).encode()); assert code==expected and not e and b'MissingSentinel' not in out,(name,code,out,e)
 print(json.dumps({'case':name,'status':code,'response':json.loads(out)},sort_keys=True))
code,out,e=run([aic,'check'],b'{');assert code==2 and not e
print(json.dumps({'case':'malformed','status':code,'response':json.loads(out)},sort_keys=True))
for n,status,out,err in [('reserve',0,b'reserve accepted\n35\n',None),('fraction',0,b'-3/4\n3/1\n',None),('nested',0,b'13\n',None),('refuse',1,b'',b'C1-R008'),('unknown',1,b'',b'C1-S004'),('quotient',0,b'',None),('remainder',0,b'',None)]:
 witness('run-'+n,[sic,'run',n+'.sic'],status,out,err)
for n,work,args,status,out,err in [('reserve','Calibrate',['120','85'],0,b'35\n',None),('reserve','Calibrate',['120','115'],0,b'5\n',None),('quotient','Compute',['-7','3'],0,b'-2\n',None),('remainder','Compute',['-7','3'],0,b'-1\n',None),('quotient','Compute',['1','0'],1,b'',b'C1-R010'),('nested','Outer',['10'],1,b'',b'unsupported: instruction INVOKE'),('reserve','Missing',[],1,b'',b'not found'),('reserve','MAIN',[],1,b'',b'unsupported: WORK signature'),('reserve','Calibrate',['120.0','85'],1,b'',b'INTEGER')]:
 witness('runic-'+n+'-'+work+'-'+','.join(args),[sic,'runic',n+'.sic',work,*args],status,out,err)
print('AIC2C_QUALIFICATION_PASS')
