#!/usr/bin/env python3
"""Validate actual records, exercise both generated targets and independent
source/artifact checkers. All output is deterministic apart from compiler logs."""
import collections,copy,hashlib,json,os,subprocess,sys
from pathlib import Path
from semantics import parse,equal,verify,FIXTURES,ast
from generator import emit_source
from artifact_check import check
from oracle import run
HERE=Path(__file__).resolve().parent
SHA=lambda b:hashlib.sha256(b).hexdigest()
def compact(x):return json.dumps(x,ensure_ascii=True,separators=(',',':')).encode()
def process(cmd,stdin,trace=False):
 env=os.environ.copy();env.pop('INTEROP2_TRACE',None)
 if trace:env['INTEROP2_TRACE']='1'
 return subprocess.run(cmd,input=stdin,stdout=subprocess.PIPE,stderr=subprocess.PIPE,env=env,check=False,timeout=180)
def require(b,msg):
 if not b:raise AssertionError(msg)
def go_build(src,bin):
 subprocess.run(['go','build','-p','2','-buildvcs=false','-pgo=off','-o',bin,src],check=True)
def fieldpaths(v,p=()):
 if type(v) is int:yield p
 elif type(v) is list:
  for i,a in enumerate(v):yield from fieldpaths(a,p+(i,))
 elif type(v) is dict:
  for k,a in v.items():yield from fieldpaths(a,p+(k,))
def atpath(c,path):
 for k in path[:-1]:c=c[k]
 return c,path[-1]
def main():
 bp,rp,out=map(Path,sys.argv[1:]);out.mkdir(exist_ok=True);art=out/'artifacts';art.mkdir()
 certs=[parse(x) for x in bp.open('rb')]
 require([c['id'] for c in certs]==list(FIXTURES),'specimen census')
 require(all(verify(c) for c in certs),'complete source/actual record agreement')
 print('INTEROP2_RECORDS',len(certs),sum(len(w['Code']) for c in certs for w in c['bundle']['Works']),flush=True)
 groups=collections.defaultdict(list)
 for l in rp.open('rb'):
  r=parse(l);require(equal(r['actual'],r['expected']),'Go canonical vs Runic');groups[r['id']].append(r)
 binds=[];counts=collections.Counter();tracecount=events=wirebad=artifactbad=0;mutants={};target_digests={}
 for c in certs:
  id=c['id'];spec=FIXTURES[id];source=c['source'];work=ast(source);base=art/f'program{id:02}';base.with_suffix('.sic').write_text(source)
  rows=groups[id];exp=[r['expected'] for r in rows]
  vals=[[int(x) for x in spec['inputs'][r['input_index']]] for r in rows]
  wire=lambda rr,v:(' '.join(map(str,[*v,rr['budget'],rr['cancel_at']]))+'\n').encode()
  lines=[wire(r,v) for r,v in zip(rows,vals)];stdin=b''.join(lines)
  # First uncancelled and selected failure prefix samples, per input. Ordered
  # target poll/charge events checked exactly against source-directed schedule.
  selected=[]
  indexes=set()
  for j,r in enumerate(rows):
   k=(r['input_index'],r['expected']['cause'],r['expected']['code'])
   if k not in indexes:
    indexes.add(k);selected.append(j)
  trstdin=b''.join(lines[j] for j in selected)
  trwant=[]
  for j in selected:
   f,events0=run(work,vals[j],rows[j]['budget'],rows[j]['cancel_at'],True)
   require(equal(f,exp[j]),'trace outcome oracle')
   trwant.append({'outcome':f,'trace':events0});events+=len(events0)*2
  for lang in ('py','go'):
   f=base.with_suffix('.'+lang);raw=emit_source(c,lang);f.write_bytes(raw)
   require(check(c,raw,lang),'source-directed artifact check')
   binds.append(dict(id=id,lang=lang,baseline='540cd017fc7090c27f6e1944537b5027230982f7',profile='interop2-fixed-ordinary-integer-structured-v3',source_sha256=SHA(source.encode()),certificate_sha256=SHA(compact(c)),artifact_sha256=SHA(raw),runtime_template_sha256=SHA((HERE/('runtime.py.in' if lang=='py' else 'runtime.go.in')).read_bytes())))
   if lang=='go':binary=out/'generated-bin';go_build(f,binary);cmd=[str(binary.resolve())]
   else:cmd=[sys.executable,str(f)]
   got=process(cmd,stdin)
   require(got.returncode==0 and not got.stderr,(id,lang,'execution',got.returncode,got.stderr[:300]))
   actual=list(map(parse,got.stdout.splitlines()))
   require(len(actual)==len(exp),(id,lang,'census'))
   for j,(x,y) in enumerate(zip(actual,exp)):require(equal(x,y),(id,lang,j,x,y))
   key=lang;counts[key]+=len(actual);target_digests[id,lang]=SHA(b'\n'.join(compact(x) for x in actual)+b'\n')
   tr=process(cmd,trstdin,True);require(tr.returncode==0 and not tr.stderr,(id,lang,'trace',tr.stderr[:400]))
   a=list(map(parse,tr.stdout.splitlines()));require(equal(a,trwant),(id,lang,'trace mismatch'))
   tracecount+=len(a)
   # Actual malformed request controls; each foreign process must exit 2 with
   # zero report bytes. None of these are executable SIC manuscripts.
   for bad in (b'true 2 3 1 0\n',b'1.0 2 3 1 0\n',b'01 2 3 1 0\n',b'-0 2 3 1 0\n',b'1 2 3 1.0 0\n',b'1 2 3 1 0',b'1 2 3 1 0\r\n',b'1 2 3 1 0 0\n',b'1 2 3 -1 0\n',b'1  2 3 1 0\n',str(1<<65536).encode()+b' 2 3 1 0\n'):
    p=process(cmd,bad);require(p.returncode==2 and not p.stdout,(id,lang,'malformed wire',p.returncode));wirebad+=1
   static=[(b's.charge(entry)',b's.poll(entry)'),(b'65536',b'65535'),(b'return t0',b'return v0'),(b',v0,v1)',b',v1,v0)'),(b's.poll(sp(',b's.charge(sp(')]
   for old,new in static:
    changed=raw.replace(old,new,1)
    if changed!=raw:require(not check(c,changed,lang),'artifact mutation accepted');artifactbad+=1
   # Mutations operate on actual emitted source and exercise semantic failure,
   # not only hash or static exact-body checks.
   py=lang=='py';m=[]
   if id==18:m += [('floor',b'(abs(a)//abs(b))*(-1 if (a<0)!=(b<0) else 1)',b'a//b') if py else ('floor',b'.Quo(a,b)',b'.Div(a,b)')]
   if id==24:m += [('remainder',b'a-self.quotient(a,b,span)*b',b'self.quotient(a,b,span)*0+a%b') if py else ('remainder',b'.Rem(a,b)',b'.Mod(a,b)')]
   if id==25:m += [('branch-invert',b'if v0>v1:',b'if not (v0>v1):') if py else ('branch-invert',b'if v0.Cmp(v1)>0 {',b'if v0.Cmp(v1)<=0 {')]
   if id==27:
    # Guard charges are output immediately after while/for header. Drop only
    # first inner guard charge (not any outer statement or lifetime check).
    hdr=b' while True:\n  s.charge(' if py else b' for {\n  s.charge('
    m += [('loop-guard-charge',hdr,hdr.replace(b's.charge(',b's.poll('))]
   if id==28:
    m += [('ceiling',b'z.bit_length()>65536',b'z.bit_length()>131072') if py else ('ceiling',b'z.BitLen()>65536',b'z.BitLen()>131072')]
   if id==31:
    m += [('call-stage',b',v0,v1)',b',v1,v0)')]
   if id==34:
    # This variant distinguishes owned callee parameter mutation from caller.
    # Change final caller arithmetic to consume returned child value twice.
    m += [('caller-owned-slot',b's.add(v0,v3,',b's.add(v3,v3,')]
   if id==26:
    # Change post-expression mutation poll into a counted charge. This tests
    # that mutation publication cannot precede its uncharged checkpoint.
    import re
    m0=re.search(rb'(\n  s\.poll\(sp\([^\n]+\)\)\n  v0=t[0-9]+)',raw)
    if m0:m += [('mutation-checkpoint',m0[1],m0[1].replace(b's.poll(',b's.charge('))]
    else:raise AssertionError('mutation injection anchor absent')
   for name,old,new in m:
    changed=raw.replace(old,new,1);require(changed!=raw and not check(c,changed,lang),(id,lang,name,'mutation absent/static'))
    mf=out/('mutant.'+lang);mf.write_bytes(changed)
    if py:mc=[sys.executable,str(mf)]
    else:mb=out/'mutant-bin';go_build(mf,mb);mc=[str(mb.resolve())]
    p=process(mc,stdin);require(p.returncode==0 and not p.stderr,(id,lang,name,'mutant invalid',p.stderr[:250]))
    ar=list(map(parse,p.stdout.splitlines()));require(len(ar)==len(exp),'mutant census')
    d=sum(not equal(a,b) for a,b in zip(ar,exp));require(d>0,(id,lang,name,'mutation survived'));mutants[lang+':'+name]=d
  print('INTEROP2_ARTIFACT',id,'OUTCOMES_PER_TARGET',len(exp),'TRACES_PER_TARGET',len(selected),flush=True)
 (out/'bindings.jsonl').write_bytes(b''.join(compact(x)+b'\n' for x in binds))
 (out/'target-outcome-hashes.txt').write_text('\n'.join(f'{i:02} {l} {h}' for (i,l),h in target_digests.items())+'\n')
 print('INTEROP2_TARGET_OUTCOMES',dict(counts),'TRACE_ROWS',tracecount,'TRACE_EVENTS',events,'MALFORMED_WIRE',wirebad,'STATIC_MUTANTS',artifactbad,'EXECUTED_MUTANTS',sorted(mutants.items()),flush=True)
 # Strict gate: one altered numerical coordinate for every actual numeric
 # field (all span endpoints included), a type-confusion test on each record,
 # and stale source/policy, array cardinality, duplicate and raw controls.
 gate_src=out/'gate.go';gate_src.write_bytes((HERE/'gate.go.in').read_bytes());gate=out/'gate';go_build(gate_src,gate)
 good=bad=0;buf=[];expect=[]
 def flush():
  if not buf:return
  r=process([str(gate.resolve())],b''.join(buf));require(r.returncode==0 and r.stdout.splitlines()==expect,('typed Go gate',r.stderr[:200]));buf.clear();expect.clear()
 def control(c,raw,ok=False):
  nonlocal good,bad
  try:accepted=verify(parse(raw))
  except (ValueError,TypeError):accepted=False
  require(accepted==ok,'typed Python gate')
  buf.append(compact(c)+b'\n'+raw+b'\n');expect.append(b'true' if ok else b'false')
  if ok:good+=1
  else:bad+=1
  if len(buf)==128:flush()
 for c in certs:
  control(c,compact(c),True)
  for path in fieldpaths(c):
   q=copy.deepcopy(c);v,k=atpath(q,path);v[k]+=1;control(c,compact(q))
  for wi,w in enumerate(c['bundle']['Works']):
   for i,r in enumerate(w['Code']):
    for field,val in [('Span',float(i)),('Reserved',False)]:
     q=copy.deepcopy(c);q['bundle']['Works'][wi]['Code'][i][field]=val;control(c,compact(q))
   for field in ['Code','Constants','Spans']:
    q=copy.deepcopy(c);q['bundle']['Works'][wi][field].pop();control(c,compact(q))
  for path,val in [(('bundle','Policy'),'other'),(('bundle','File'),'other.sic'),(('source',),c['source']+'\n'),(('bundle','Works',0,'Constants',0),'00')]:
   q=copy.deepcopy(c);v,k=atpath(q,path);v[k]=val;control(c,compact(q))
  raw=compact(c)
  for z in [raw+b'{}',raw.replace(b'"Reserved":0',b'"Reserved":-0',1),raw.replace(b'"Reserved":0',b'"Reserved":null',1),raw.replace(b'"Reserved":0',b'"Reserved":0,"R\\u0065served":0',1),raw.replace(b'"Reserved":0',b'"Reserved":0e0',1),raw.replace(b'"Reserved":0',b'"Reserved":NaN',1),raw.replace(b'COVCalls',b'COVCall\xff',1)]:
   require(z!=raw,'control not modified');control(c,z)
  flush();print('INTEROP2_GATE',c['id'],'ACCEPT',good,'REJECT',bad,flush=True)
 print('INTEROP2_TYPED_GATE_PASS',good,bad,flush=True)
 print('INTEROP2_QUALIFICATION_PASS')
if __name__=='__main__':main()
