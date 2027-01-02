"""Actual compiler artifacts, independent oracle, strict typed certificate controls."""
import collections,hashlib,itertools,json,os,subprocess,sys
from pathlib import Path
from semantics import ast,parse,equal,expected,verify,require
from generator import emit_source
from oracle import run,inputs
def packed(x):return json.dumps(x,sort_keys=True,separators=(',',':')).encode()
def sha(b):return hashlib.sha256(b).hexdigest()
def bad_certificate(c):
 rejected=0
 def mutate(d,k,v):
  nonlocal rejected
  q=d[k];d[k]=v
  try:require(not verify(c),('certificate mutation accepted',k,v));rejected+=1
  finally:d[k]=q
 b=c['bundle']
 for key,val in [('Version',3),('Root',b['Root']+1),('File','stale'),('RootName','Other'),('Policy','old')]:mutate(b,key,val)
 mutate(b['Source'],0,b['Source'][0]^1)
 for w in b['Works']:
  mutate(w,'Return','BOOLEAN' if w['Return']=='INTEGER' else 'INTEGER')
  mutate(w,'Parameters',w['Parameters']+1);mutate(w,'Slots',w['Slots']+1);mutate(w,'Name',w['Name']+'Z')
  if w['Types']:mutate(w['Types'],0,'BOOLEAN' if w['Types'][0]=='INTEGER' else 'INTEGER')
  # A spread of all opcode/operand/reserved/span fields; all spans checked by maintained gate separately.
  idx=sorted({0,len(w['Code'])-1,*range(0,len(w['Code']),max(1,len(w['Code'])//8))})
  for i in idx:
   r=w['Code'][i]
   for k in ('Kind','Reserved','A','B','Span'):mutate(r,k,r[k]^1)
   mutate(r,'A',bool(r['A']));mutate(r,'B',float(r['B']))
   s=w['Spans'][i]
   for t in ('Start','End'):
    for k in ('Offset','Line','Column'):mutate(s[t],k,s[t][k]+1)
   mutate(w['Constants'],i,w['Constants'][i]+'0')
  mutate(w,'Code',w['Code'][:-1]);mutate(w,'Spans',w['Spans'][:-1])
 require(verify(c),'restoration')
 return rejected
def raw_controls(cert):
 raw=packed(cert);count=0
 for bad in (b'{"id":0,"id":0}',raw+b' extra',b'\xff'+raw,raw.replace(b'"Version":4',b'"Version":4.0'),raw.replace(b'"Version":4',b'"Version":04'),raw.replace(b'"Version":4',b'"Version":NaN'),raw.replace(b'"Version":4',b'"Version":true')):
  try:r=parse(bad)
  except (ValueError,UnicodeError):count+=1;continue
  require(not verify(r),'raw bypass');count+=1
 return count
def output(cmd,data,trace=False):
 env=dict(os.environ);env.pop('INTEROP3_TRACE',None)
 if trace:env['INTEROP3_TRACE']='1'
 p=subprocess.run(cmd,input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,env=env,timeout=180)
 require(p.returncode==0,('target failure',cmd,p.returncode,p.stderr[:1000]))
 return p.stdout
def wire(args,row):return (' '.join([*args,str(row['budget']),str(row['cancel_at'])])+'\n').encode()
def qualify(directory,mutant_mode=True):
 d=Path(directory);art=d/'artifacts';art.mkdir(exist_ok=False)
 certs=[parse(l) for l in (d/'bundles.jsonl').open('rb')]
 specs={s['id']:s for s in (parse(l) for l in (d/'specs.jsonl').open('rb'))}
 cs={c['id']:c for c in certs};require(len(cs)==len(certs)==len(specs),'specimens')
 count=collections.Counter();foreign=collections.Counter();traces=collections.Counter();events=collections.Counter();invalid=collections.Counter()
 artifact_hashes=[];mutants=[];rejections=raw=0;out_hash={t:hashlib.sha256() for t in ('py','go')}
 for _id,rows_iter in itertools.groupby((parse(l) for l in (d/'rows.jsonl').open('rb')),key=lambda r:r['id']):
  s=specs[_id];c=cs[_id];require(c['source']==s['source'] and verify(c),'actual certificate')
  rejections+=bad_certificate(c);raw+=raw_controls(c)
  ws=ast(s['source']);root=next(w for w in ws if w['name']=='Parent');values=[inputs(root,row) for row in s['inputs']]
  rows=list(rows_iter);wires=[];tr=[]
  for r in rows:
   i=r['input_index'];res=run(ws,values[i],r['budget'],r['cancel_at'])
   require(equal(res,r['actual']) and equal(res,r['expected']),('oracle mismatch',_id,i,r['budget'],r['cancel_at'],res,r['actual']))
   count[res['cause'] or 'success']+=1;wires.append(wire(s['inputs'][i],r))
   # Select full rows once per input plus first few distinct finite prefix rows.
   if r['budget']==10000 and r['cancel_at']==0 or (r['input_index']==0 and (r['budget'],r['cancel_at']) in [(0,0),(1,0),(10000,1),(10000,4)]):tr.append(r)
  for lang in ('py','go'):
   stem=art/f'program{_id}';path=stem.with_suffix('.'+lang);src=emit_source(c,lang);path.write_bytes(src)
   if lang=='go':
    subprocess.run(['go','build','-buildvcs=false','-pgo=off','-o',str(stem),str(path)],check=True,timeout=180)
    cmd=[str(stem.resolve())]
   else:cmd=[sys.executable,str(path)]
   artifact_hashes.append(dict(id=_id,lang=lang,source=sha(s['source'].encode()),certificate=sha(packed(c['bundle'])),target=sha(src)))
   data=output(cmd,b''.join(wires));ls=data.splitlines();require(len(ls)==len(rows),'output cardinality')
   for j,(l,r) in enumerate(zip(ls,rows)):
    obs=parse(l);require(equal(obs,r['expected']),('foreign mismatch',lang,_id,j,obs,r['expected']))
    out_hash[lang].update(packed(obs)+b'\n');foreign[lang]+=1
   del data,ls
   traceout=output(cmd,b''.join(wire(s['inputs'][r['input_index']],r) for r in tr),True).splitlines()
   require(len(traceout)==len(tr),'trace cardinality')
   for l,r in zip(traceout,tr):
    res,ev=run(ws,values[r['input_index']],r['budget'],r['cancel_at'],True);obs=parse(l)
    require(equal(obs,{'outcome':res,'trace':ev}),('trace mismatch',lang,_id,r['input_index']))
    traces[lang]+=1;events[lang]+=len(ev)
   # Malformed inputs: exact domain, space, sign, line termination, extra/nan/oversized.
   sample=wire(s['inputs'][0],{'budget':10000,'cancel_at':0})
   if (len(root['params'])!=3 or [t for _,t in root['params']]!=['BOOLEAN','INTEGER','INTEGER']):
    variants=[sample[:-1],sample[:-1]+b'\r\n',sample+b'x',b'\xff'+sample,sample.replace(b'10000',b'-1'),sample.replace(b'10000',b'0001'),sample.replace(b'10000',b'1000000000')]
    # The extra trailing byte after valid row may produce stdout; remove separately.
    variants.remove(sample+b'x')
   else:
    sample=b'true 6 2 10000 0\n'
    variants=[sample.replace(b'true',b'TRUE'),sample.replace(b'true',b'1'),sample.replace(b' 6 ',b' true '),sample.replace(b' 6 ',b' +6 '),sample.replace(b' 6 ',b' 06 '),sample.replace(b' 6 ',b' -0 '),sample.replace(b' 6 ',b' 6.0 '),sample.replace(b' 6 ',b' NaN '),sample.replace(b' 6 ',b'  6 '),sample.replace(b' 0\n',b' 0 1\n'),sample[:-1],sample[:-1]+b'\r\n',sample.replace(b'10000',b'-1'),sample.replace(b'10000',b'0001'),sample.replace(b'10000',b'1000000000'),sample.replace(b' 6 ',b' '+b'9'*19730+b' '),b'\xff'+sample]
   for bad in variants:
    p=subprocess.run(cmd,input=bad,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=15,env=dict(os.environ))
    require(p.returncode==2 and not p.stdout,('wire accepted',lang,_id,bad[:80],p.returncode));invalid[lang]+=1
   # Actual compiled faults on representative fixture (not negatives that merely fail compilation).
   if mutant_mode and _id in (0,1,2,3):
    variants={}
    if _id==0: # unconditional charge/poll ordering and premature capture
     if lang=='py':
      variants['budget_before_cancel']=src.replace(b'  self.poll(span)\n  if self.result["steps"]>=self.budget:',b'  if self.result["steps"]>=self.budget:',1).replace(b'  self.result["steps"]+=1',b'  self.poll(span)\n  self.result["steps"]+=1',1)
      variants['omit_host_capture_poll']=src.replace(b'  s.poll(ROOT)\n',b'',1)
     else:
      variants['budget_before_cancel']=src.replace(b's.poll(p);if s.r.Steps>=s.budget',b'if s.r.Steps>=s.budget',1).replace(b';s.r.Steps++;',b';s.poll(p);s.r.Steps++;',1)
      variants['omit_host_capture_poll']=src.replace(b';s.poll(root)',b'',1)
    if _id==1: # nested short circuit inverted; actual comparison detects
     marker=b' if t' if lang=='py' else b' if t'
     # Find first generated conditional representing short-circuit flag, not runtime.
     sep=b'def w' if lang=='py' else b'func w';head,body=src.split(sep,1)
     import re
     q=re.search(rb'(?m)^( +)if (t[0-9]+)(:| \{)',body)
     if q:
      old=q[0];new=q[1]+b'if '+(b'not ' if lang=='py' else b'!')+q[2]+q[3];variants['reverse_short_circuit']=head+sep+body.replace(old,new,1)
    if _id==2:
     sep=b'def w' if lang=='py' else b'func w';head,body=src.split(sep,1)
     if b's.mul(' in body:variants['wrong_arithmetic']=head+sep+body.replace(b's.mul(',b's.add(',1)
    if _id==3:
     sep=b'def w' if lang=='py' else b'func w';head,body=src.split(sep,1)
     import re
     # Remove first source-rooted poll before a physical expression, not producer validation.
     q=re.search(rb'(?m)^ +s.poll\(sp\([^\n]+\)\)\n',body)
     if q:variants['omit_expression_poll']=head+sep+body[:q.start()]+body[q.end():]
    for name,changed in variants.items():
     require(changed!=src,'mutant unchanged')
     m=art/f'mutant{_id}_{name}.{lang}';m.write_bytes(changed)
     if lang=='go':
      binary=m.with_suffix('');subprocess.run(['go','build','-buildvcs=false','-pgo=off','-o',str(binary),str(m)],check=True,timeout=180);mc=[str(binary.resolve())]
     else:mc=[sys.executable,str(m)]
     rr=output(mc,b''.join(wires)).splitlines();require(len(rr)==len(rows),'mutant output cardinality')
     diff=sum(not equal(parse(x),r['expected']) for x,r in zip(rr,rows))
     require(diff>0,('mutation that was not discriminated',lang,name));mutants.append(dict(id=_id,lang=lang,name=name,differences=diff))
     m.unlink()
     if lang=='go':binary.unlink()
   if lang=='go':stem.unlink()
  print('INTEROP3_ARTIFACT_PASS',_id,'rows',len(rows),'traces_per_target',len(tr),flush=True)
  del rows,wires
 require(foreign['py']==foreign['go']==sum(count.values()) and out_hash['py'].digest()==out_hash['go'].digest(),'total parity')
 (d/'artifact-bindings.jsonl').write_bytes(b''.join(packed(x)+b'\n' for x in artifact_hashes))
 print('INTEROP3_OUTCOMES',sorted(count.items()),'TOTAL',sum(count.values()))
 print('INTEROP3_FOREIGN',dict(foreign),'TRACE',dict(traces),'TRACE_EVENTS',dict(events),'MALFORMED',dict(invalid))
 print('INTEROP3_CERTIFICATE_NEGATIVES',rejections,'RAW_NEGATIVES',raw)
 print('INTEROP3_MUTANTS',json.dumps(mutants,sort_keys=True))
 print('INTEROP3_TARGET_HASH',out_hash['py'].hexdigest())
 print('INTEROP3_QUALIFICATION_PASS')
if __name__=='__main__':qualify(Path(sys.argv[1]).resolve(),len(sys.argv)==2)
