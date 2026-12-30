#!/usr/bin/env python3
"""Independent exact-source/physical-record decoder and PC oracle for five FV1h fixtures."""
import collections, copy, json, pathlib, re, sys
sys.set_int_max_str_digits(0)
p = pathlib.Path(sys.argv[1])
HEAD = 'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\n'
TAIL = 'BESTOW a\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n'
BODIES = [
 'DISCERN a > b:\na BECOMES a - b\nOTHERWISE:\na BECOMES a + b\nCEASE DISCERN\n',
 'DISCERN a < 0:\na BECOMES a / b\nOTHERWISE:\na BECOMES a % b\nCEASE DISCERN\n',
 'REPEAT WHILE b > 0:\nDISCERN a < 0:\na BECOMES a + b\nOTHERWISE:\na BECOMES a - b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\n',
 'REPEAT WHILE b > 0:\nDISCERN a > b:\na BECOMES a / b\nOTHERWISE:\na BECOMES a * b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\n',
 'REPEAT WHILE b > 0:\nDISCERN a < 0:\nDISCERN b > 2:\na BECOMES a + 1\nOTHERWISE:\na BECOMES a - 1\nCEASE DISCERN\nOTHERWISE:\na BECOMES a % b\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\n',
]
arith = {'+':(15,'add'), '-':(16,'sub'), '*':(17,'mul'), '/':(28,'quo'), '%':(29,'rem')}
compare = {'<':(20,'lt'), '>':(22,'gt')}
slots={'a':(0,'capacity'),'b':(1,'demand')}

def pos(s,o):
 return {'Offset':o,'Line':s.count('\n',0,o)+1,'Column':o-s.rfind('\n',0,o)}
def span(s,a,b): return {'Start':pos(s,a),'End':pos(s,b)}
def flat(sp): return [sp[k][j] for k in ['Start','End'] for j in ['Offset','Line','Column']]
def sh(sp): return '(span '+' '.join(map(str,flat(sp)))+')'
def rec(k,s,a=0,b=0,c=''): return (k,a,b,s,c)
def expr(s,lo,hi):
 sp=span(s,lo,hi); part=s[lo:hi]
 if part in slots:
  k,n=slots[part]
  return [rec(1,sp),rec(5,sp,a=k)],f'(.ref {sh(sp)} .{n})'
 if part.isdigit():
  return [rec(1,sp),rec(4,sp,c=part)],f'(.literal {sh(sp)} {part})'
 m=re.fullmatch(r'([ab]|[0-9]+) ([+*/%-]) ([ab]|[0-9]+)',part);assert m,part
 l=expr(s,lo+m.start(1),lo+m.end(1));r=expr(s,lo+m.start(3),lo+m.end(3));k,n=arith[m[2]]
 return [rec(1,sp)]+l[0]+r[0]+[rec(k,sp)],f'(.binary {sh(sp)} .{n} {l[1]} {r[1]})'
def guard(s,lo,hi):
 sp=span(s,lo,hi);part=s[lo:hi];m=re.fullmatch(r'([ab]|[0-9]+) ([<>]) ([ab]|[0-9]+)',part);assert m,part
 l=expr(s,lo+m.start(1),lo+m.end(1));r=expr(s,lo+m.start(3),lo+m.end(3));k,n=compare[m[2]]
 return [rec(2,sp),rec(1,sp)]+l[0]+r[0]+[rec(k,sp)],f'(Guard.mk {sh(sp)} .{n} {l[1]} {r[1]})'
def build(s):
 # Parse the entire fixed envelope recursively; every field derived from exact source bytes.
 lines=s.splitlines(keepends=True); offsets=[];o=0
 for line in lines:offsets.append(o);o+=len(line)
 def line(j):return lines[j][:-1]
 def edge(j):return offsets[j]+len(line(j))
 def scan(j,stops,pc):
  out=[];nodes=[]
  while line(j) not in stops:
   part=line(j); start=offsets[j]; end=edge(j);cur=pc+len(out)
   if re.fullmatch(r'[ab] BECOMES .+',part):
    sp=span(s,start,end); es=start+len('a BECOMES '); e=expr(s,es,end); k,n=slots[part[0]]
    out += [rec(1,sp),rec(7,sp,a=k),rec(2,span(s,es,end))]+e[0]+[rec(8,sp,a=k)]
    nodes.append(f'(.assign {sh(sp)} .{n} {e[1]})');j+=1
   elif part.startswith('DISCERN ') and part.endswith(':'):
    g=guard(s,start+len('DISCERN '),end-1)
    # Prefix length: statement charge, branch preflight + evaluate polls,
    # guard records, conditional jump. Branch spans end at next marker's start.
    ypc=cur+4+len(g[0]);yes,y,o_j=scan(j+1,{'OTHERWISE:'},ypc)
    bspan=span(s,start,offsets[o_j]);npc=ypc+len(yes)+1
    no,n,c_j=scan(o_j+1,{'CEASE DISCERN'},npc)
    osp=span(s,offsets[o_j],offsets[c_j]);whole=span(s,start,edge(c_j));exitpc=npc+len(no)+1
    out += [rec(1,whole),rec(2,bspan),rec(2,bspan)]+g[0]+[rec(11,bspan,b=npc)]+yes+[rec(12,bspan,b=exitpc)]+no+[rec(12,osp,b=exitpc)]
    nodes.append(f'(.choose {sh(whole)} {sh(bspan)} {g[1]} {y} {n})');j=c_j+1
   elif part.startswith('REPEAT WHILE ') and part.endswith(':'):
    g=guard(s,start+len('REPEAT WHILE '),end-1)
    bpc=cur+4+len(g[0]);body,b,c_j=scan(j+1,{'CEASE REPEAT'},bpc)
    whole=span(s,start,edge(c_j));exitpc=bpc+len(body)+2
    out += [rec(1,whole),rec(1,whole),rec(2,whole)]+g[0]+[rec(11,whole,b=exitpc)]+body+[rec(10,whole,a=2,b=2),rec(9,whole,b=cur+1)]
    nodes.append(f'(.loop {sh(whole)} {g[1]} {b})');j=c_j+1
   else: raise AssertionError(part)
  if not nodes: n='Stmt.empty'
  else:
   n=nodes[-1]
   for x in reversed(nodes[:-1]):n=f'(.seq {x} {n})'
  return out,n,j
 j=len(HEAD.splitlines()); records,body,j=scan(j,{'BESTOW a'},0)
 ret=span(s,offsets[j],edge(j));es=offsets[j]+len('BESTOW '); e=expr(s,es,edge(j))
 records += [rec(1,ret),rec(3,ret),rec(2,span(s,es,edge(j)))]+e[0]+[rec(13,ret)]
 root=span(s,s.index('WORK Parent'),edge(j+1))
 assert line(j+1)=='CEASE WORK.' and line(j+2)=='WORK MAIN:' and line(j+3)=='CEASE WORK.' and len(lines)==j+4
 return records,root,ret,body,e[1]

def strict_equal(a,b):
 if type(a) is not type(b): return False
 if isinstance(a,dict): return a.keys()==b.keys() and all(strict_equal(v,b[k]) for k,v in a.items())
 if isinstance(a,(tuple,list)): return len(a)==len(b) and all(strict_equal(x,y) for x,y in zip(a,b))
 return a==b
def validate(w,records,root):
 # Validate complete wire structure, exact Python types (no bool/float equivalence).
 assert set(w)=={'ID','Name','Span','Parameters','Slots','Spans','Code','Constants'}, set(w)
 assert strict_equal((w['ID'],w['Name'],w['Parameters'],w['Slots'],w['Span']),(0,'Parent',2,2,root))
 assert len(w['Code'])==len(w['Spans'])==len(w['Constants'])==len(records)
 for i,((k,a,b,sp,c),r) in enumerate(zip(records,w['Code'])):
  assert strict_equal(r,{'Kind':k,'A':a,'B':b,'Span':i,'Reserved':0}), (i,r,(k,a,b,sp,c))
  assert strict_equal(w['Spans'][i],sp) and strict_equal(w['Constants'][i],c),(i,sp,w['Spans'][i])
 return [(r['Kind'],r['A'],r['B'],w['Spans'][r['Span']],w['Constants'][i]) for i,r in enumerate(w['Code'])]

def lt(rs):
 return '['+','.join(f'⟨{k},{a},{sh(sp)},({int(c) if c else 0})⟩' for k,a,b,sp,c in rs)+']'

def normalize(actual):
 # Decode actual validated records into the representation used by Lean.
 # The external validator has already checked every physical edge and span.
 # Decoding then consumes the actual instruction grammar rather than
 # reusing the expected source emitter. The structured proof does not
 # mechanically establish this external decoding algorithm.
 def ck(j,k): assert actual[j][0]==k,(j,actual[j],k)
 def numeric_expr(j,stop):
  while actual[j][0] not in stop:
   assert actual[j][0] in {1,4,5,15,16,17,28,29};j+=1
  return j
 def gc(j):
  ck(j,2);sp=actual[j][3];ck(j+1,1)
  start=j+2
  # Each admitted guard in this family has two leaf operands.
  for i in [start,start+2]: ck(i,1);assert actual[i+1][0] in {4,5}
  k=actual[start+4][0];assert k in {20,22}
  return f'(GuardCode.mk {sh(sp)} {k} {lt(actual[start:start+2])} {lt(actual[start+2:start+4])})',start+5
 def seq(lo,hi):
  xs=[];j=lo
  while j<hi:
   ck(j,1);sp=actual[j][3];nxt=actual[j+1][0]
   if nxt==7:
    slot=actual[j+1][1];ck(j+2,2);es=actual[j+2][3]
    end=numeric_expr(j+3,{8});assert actual[end][1]==slot
    xs.append(f'(.assign {sh(sp)} .{["capacity","demand"][slot]} {sh(es)} {lt(actual[j+3:end])})')
    j=end+1
   elif nxt==2:
    bs=actual[j+1][3];ck(j+2,2);g,k=gc(j+3);ck(k,11)
    no=actual[k][2];ck(no-1,12);exit=actual[no-1][2];ck(exit-1,12);assert actual[exit-1][2]==exit
    y=seq(k+1,no-1);n=seq(no,exit-1)
    xs.append(f'(.choose {sh(sp)} {sh(bs)} {g} {y} {n})');j=exit
   elif nxt==1:
    ck(j+2,2);g,k=gc(j+3);ck(k,11);exit=actual[k][2]
    ck(exit-2,10);ck(exit-1,9);assert actual[exit-1][2]==j+1
    body=seq(k+1,exit-2)
    xs.append(f'(.loop {sh(sp)} {g} {body})');j=exit
   else:raise AssertionError((j,nxt))
  assert j==hi
  if not xs:return 'Code.empty'
  r=xs[-1]
  for x in reversed(xs[:-1]):r=f'(.seq {x} {r})'
  return r
 # Final BESTOW consists of statement entry, history, root poll, leaf
 # reference, and final publication. Validated exact source checked these.
 ret=len(actual)-6
 ck(ret,1);ck(ret+1,3);ck(ret+2,2);ck(ret+3,1);ck(ret+4,5);ck(ret+5,13)
 return seq(0,ret),sh(actual[ret+2][3]),lt(actual[ret+3:ret+5])

specs={}; definitions=[]; rejected=0; total=0
for x in map(json.loads,(p/'records.jsonl').open()):
 i=x['id'];s=x['source'];w=x['work'];assert type(i) is int and i not in specs and 0<=i<5
 assert s==HEAD+BODIES[i]+TAIL
 rs,root,ret,body,e=build(s)
 actual=validate(w,rs,root)
 specs[i]=root,actual
 phys,es,rr=normalize(actual)
 definitions.append(f'def spec{i} : Span × Span × Stmt × Expr × Code × Span × List OpRecord := ({sh(root)}, {sh(ret)}, {body}, {e}, {phys}, {es}, {rr})')
 total+=len(rs)
 def negative(mut):
  global rejected
  try:validate(mut,rs,root)
  except (AssertionError,IndexError):rejected+=1
  else:raise AssertionError('record mutant survived')
 for j in range(len(rs)):
  for k in ['Kind','A','B','Span','Reserved']:
   m=copy.deepcopy(w);m['Code'][j][k]+=1;negative(m)
  m=copy.deepcopy(w);m['Spans'][j]['Start']['Column']+=1;negative(m)
  m=copy.deepcopy(w);m['Constants'][j]+='0';negative(m)
  # Numerically equal but differently typed wire fields must not be accepted.
  m=copy.deepcopy(w);m['Code'][j]['Span']=float(j);negative(m)
  m=copy.deepcopy(w);m['Code'][j]['Reserved']=False;negative(m)
 assert len(rs)==len(actual)
assert set(specs)==set(range(5))
print(f'FV1H_PHYSICAL_RECORDS manuscripts={len(specs)} records={total} rejected={rejected}')
(p/'Specs.lean').write_text('import FV1h\nopen SIC.FV1f SIC.FV1h\n'+'''
def certificateMatches (s : Span × Span × Stmt × Expr × Code × Span × List OpRecord) : Prop :=
  let (_,_,st,e,c,es,rs) := s
  c = compile st ∧ es = e.source ∧ rs = emitExpr e
instance (s : Span × Span × Stmt × Expr × Code × Span × List OpRecord) : Decidable (certificateMatches s) := by
  unfold certificateMatches
  split <;> infer_instance
'''+ '\n'.join(definitions)+'\n'+ '\n'.join(f'theorem spec{i}_certificate : certificateMatches spec{i} := by decide' for i in specs)+'\n'+ '\n'.join(f'#print axioms spec{i}_certificate' for i in specs)+'\ndef specs : Array (Span × Span × Stmt × Expr × Code × Span × List OpRecord) := #['+','.join(f'spec{i}' for i in specs)+']\n')

class Ref(Exception):pass
def run(spec,a,b,budget,at,mut=None):
 root,wire=spec; step=0; polls=0; frame=[a,b]; stack=[]; pc=0; cond=None; pending=None; cap=1<<65536
 def poll(sp):
  nonlocal polls
  polls+=1
  if at and polls>=at:raise Ref('host-cancel' if sp is None else 'C1-R018',sp)
 def charge(sp):
  nonlocal step
  poll(sp)
  if step>=budget:raise Ref('C1-R001-budget',sp)
  step+=1
 def calc(v,sp):
  if not -cap<v<cap:raise Ref('C1-R001-ceiling',sp)
  return v
 try:
  poll(None);charge(root)
  while pc<len(wire):
   k,A,B,sp,c=wire[pc]
   if k==1:
    if mut!='omit-loop-guard' or not (pc>0 and wire[pc-1][0]==1 and wire[pc-1][3]==sp):charge(sp)
   elif k in (2,3):poll(sp)
   elif k==4:stack.append(calc(int(c),sp))
   elif k==5:stack.append(frame[A])
   elif k==7:assert pending is None;pending=A
   elif k==8:
    assert pending==A and len(stack)==1
    z=stack.pop()
    if mut!='omit-mutation-poll':poll(sp)
    frame[A]=z;pending=None
   elif k in (15,16,17,28,29):
    y,x=stack.pop(),stack.pop()
    if k in (28,29):
     if y==0:raise Ref('C1-R010',sp)
     q=abs(x)//abs(y)*(-1 if (x<0)!=(y<0) else 1);v=q if k==28 else x-q*y
    else:v={15:lambda:x+y,16:lambda:x-y,17:lambda:x*y}[k]()
    stack.append(calc(v,sp))
   elif k in (20,22):
    y,x=stack.pop(),stack.pop();assert not stack
    cond=(x<y) if k==20 else (x>y)
   elif k==11:
    assert cond is not None
    selected=not cond if mut=='reverse-selection' and not any(x[0]==9 for x in wire) else cond
    cond=None
    if not selected:pc=B;continue
   elif k in (9,12):pc=B;continue
   elif k==10:assert (A,B)==(2,2)
   elif k==13:
    assert pending is None and len(stack)==1;poll(sp);v=stack.pop();poll(root)
    return 'ok',str(v),step,polls,None
   else:raise AssertionError(k)
   pc+=1
  raise AssertionError('missing return')
 except Ref as e:return e.args[0],'',step,polls,e.args[1]
counts=collections.Counter();mutants=collections.Counter()
with (p/'model-input.tsv').open('w') as f:
 for row in map(json.loads,(p/'outcomes.jsonl').open()):
  i,a,b,bu,at=[row[k] for k in ('id','a','b','budget','cancel')]; args=(specs[i],int(a),int(b),bu,at)
  st,v,steps,polls,sp=run(*args);actual=row['actual'];ast='ok' if actual['returned'] else (actual['code'] or 'host-cancel')
  if ast=='C1-R001':ast+='-budget' if actual['cause']=='execution step limit exceeded' else '-ceiling'
  assert (ast,actual['value'],actual['steps'],actual['polls'])==(st,v,steps,polls),(row,st,v,steps,polls)
  assert not actual['output'] and actual['calls']==0
  if sp:assert actual['span']==sp and actual['source']=='cov2-witness.sic', (actual,sp)
  elif st=='host-cancel':assert actual['span']['Start']['Line']==0 and not actual['source']
  counts[st]+=1
  for mut in ['omit-loop-guard','omit-mutation-poll','reverse-selection']:
   if run(*args,mut=mut)!=(st,v,steps,polls,sp):mutants[mut]+=1
  f.write('\t'.join(map(str,[i,a,b,bu,at,st,v,steps,polls,','.join(map(str,flat(sp))) if sp else '-']))+'\n')
assert all(mutants[k] for k in ['omit-loop-guard','omit-mutation-poll','reverse-selection'])
print('FV1H_NUMERIC_ORACLE_PARITY',dict(counts),sum(counts.values()))
print('FV1H_RUNTIME_NEGATIVES',dict(mutants))
