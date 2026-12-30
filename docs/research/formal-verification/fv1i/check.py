#!/usr/bin/env python3
"""Independent restricted source scanner, strict numeric-record validation, PC interpreter,
and separate physical normalization for modeled Lean structured-code certificates."""
import collections, copy, hashlib, json, pathlib, re, sys
sys.set_int_max_str_digits(0)
p=pathlib.Path(sys.argv[1])
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
NAMES=['Parent','High','Low','Leaf']
OP={'+':(15,'add'),'-':(16,'sub'),'*':(17,'mul'),'/':(28,'quo'),'%':(29,'rem')}
CMP={'<':(20,'lt'),'>':(22,'gt')}
PN=['capacity','demand']
def pos(s,o):return {'Offset':o,'Line':s.count('\n',0,o)+1,'Column':o-s.rfind('\n',0,o)}
def span(s,a,b):return {'Start':pos(s,a),'End':pos(s,b)}
def flat(sp):return [sp[k][j] for k in ('Start','End') for j in ('Offset','Line','Column')]
def sh(sp):return '(span '+' '.join(map(str,flat(sp)))+')'
def rec(k,s,a=0,b=0,c=''):return (k,a,b,s,c)
def lt(rs):return '['+','.join(f'⟨{k},{a},{sh(sp)},({int(c) if c else 0})⟩' for k,a,b,sp,c in rs)+']'
def seq(ns,empty):
 if not ns:return empty
 z=ns[-1]
 for n in reversed(ns[:-1]):z=f'(.seq {n} {z})'
 return z
def strict_equal(a,b):
 if type(a) is not type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(strict_equal(v,b[k]) for k,v in a.items())
 if isinstance(a,(tuple,list)):return len(a)==len(b) and all(strict_equal(x,y) for x,y in zip(a,b))
 return a==b
def build(s,id):
 assert s.startswith(HEAD)
 lines=s.splitlines(keepends=True);offs=[];offset=0
 for l in lines:offs.append(offset);offset+=len(l)
 def line(j):return lines[j][:-1]
 def end(j):return offs[j]+len(line(j))
 def expr(lo,hi,env):
  sp=span(s,lo,hi);v=s[lo:hi]
  if v.startswith('SIGIL '):v=v[6:]
  if v in env:
   k=env[v]
   return [rec(1,sp),rec(5,sp,a=k)],f'(.ref {sh(sp)} .{PN[k]})' if k<2 else None
  if v.isdecimal():return [rec(1,sp),rec(4,sp,c=v)],f'(.literal {sh(sp)} {v})'
  m=re.fullmatch(r'([ab]|[0-9]+) ([+*/%-]) ([ab]|[0-9]+)',v);assert m,v
  l=expr(lo+m.start(1),lo+m.end(1),env);r=expr(lo+m.start(3),lo+m.end(3),env);k,n=OP[m[2]]
  return [rec(1,sp)]+l[0]+r[0]+[rec(k,sp)],f'(.binary {sh(sp)} .{n} {l[1]} {r[1]})'
 def guard(lo,hi,env):
  sp=span(s,lo,hi);v=s[lo:hi];m=re.fullmatch(r'([ab]|[0-9]+) ([<>]) ([ab]|[0-9]+)',v);assert m,v
  l=expr(lo+m.start(1),lo+m.end(1),env);r=expr(lo+m.start(3),lo+m.end(3),env);k,n=CMP[m[2]]
  return [rec(2,sp),rec(1,sp)]+l[0]+r[0]+[rec(k,sp)],f'(Guard.mk {sh(sp)} .{n} {l[1]} {r[1]})'
 result={}; j=len(HEAD.splitlines())
 for idx,name in enumerate(NAMES):
  assert line(j)==f'WORK {name} WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:'
  ws=offs[j];next_slot=2
  def scan(j,stops,pc,env):
   nonlocal next_slot
   ns=[];out=[]
   while line(j) not in stops and not (line(j).startswith('BESTOW ') and 'BESTOW' in stops):
    part=line(j);a=offs[j];b=end(j);cur=pc+len(out)
    if re.fullmatch(r'[ab] BECOMES .+',part):
     sp=span(s,a,b);es=a+len('a BECOMES ');e=expr(es,b,env);slot=env[part[0]]
     assert e[1] is not None and slot<2
     out += [rec(1,sp),rec(7,sp,a=slot),rec(2,span(s,es,b))]+e[0]+[rec(8,sp,a=slot)]
     ns.append(f'(.assign {sh(sp)} .{PN[slot]} {e[1]})');j+=1
    elif part.startswith('SUMMON WORK '):
     m=re.fullmatch(r'SUMMON WORK (High|Low|Leaf) WITH (SIGIL a), (SIGIL b) TO YIELD SIGIL r',part);assert m
     target=NAMES.index(m[1]);assert target>idx and 'r' not in env
     ca=span(s,a,b);l=expr(a+m.start(2),a+m.end(2),env);r=expr(a+m.start(3),a+m.end(3),env)
     anchor=cur+1;capture=next_slot+1;next_slot+=1;env['r']=capture-1
     out += [rec(1,ca),rec(30,ca,capture,2),rec(2,l[0][0][3])]+l[0]+[rec(31,l[0][0][3],anchor,0),rec(2,r[0][0][3])]+r[0]+[rec(31,r[0][0][3],anchor,1),rec(32,ca,target,anchor+10),rec(33,ca,anchor),rec(34,ca,anchor),rec(35,ca,anchor,capture)]
     j+=1; part=line(j); assert re.fullmatch(r'[ab] BECOMES r',part)
     ass=span(s,offs[j],end(j));rsp=span(s,end(j)-1,end(j));slot=env[part[0]]
     out += [rec(1,ass),rec(7,ass,a=slot),rec(2,rsp),rec(1,rsp),rec(5,rsp,a=capture-1),rec(8,ass,a=slot)]
     ns.append(f'(.callAssign {sh(ca)} {l[1]} {r[1]} stmt{id}_{target} ret{id}_{target} expr{id}_{target} {sh(ass)} {sh(rsp)} .{PN[slot]})');j+=1
    elif part.startswith('DISCERN ') and part.endswith(':'):
     g=guard(a+len('DISCERN '),b-1,env);ypc=cur+4+len(g[0]);first=next_slot
     yes,y,o=scan(j+1,{'OTHERWISE:'},ypc,env.copy());bs=span(s,a,offs[o])
     if next_slot>first:yes+=[rec(10,bs,first,next_slot)]
     npc=ypc+len(yes)+1;first=next_slot
     no,n,cj=scan(o+1,{'CEASE DISCERN'},npc,env.copy());osp=span(s,offs[o],offs[cj]);whole=span(s,a,end(cj))
     if next_slot>first:no+=[rec(10,osp,first,next_slot)]
     exitpc=npc+len(no)+1
     out += [rec(1,whole),rec(2,bs),rec(2,bs)]+g[0]+[rec(11,bs,b=npc)]+yes+[rec(12,bs,b=exitpc)]+no+[rec(12,osp,b=exitpc)]
     ns.append(f'(.choose {sh(whole)} {sh(bs)} {g[1]} {y} {n})');j=cj+1
    elif part.startswith('REPEAT WHILE ') and part.endswith(':'):
     g=guard(a+len('REPEAT WHILE '),b-1,env);bpc=cur+4+len(g[0]);first=next_slot
     body,v,cj=scan(j+1,{'CEASE REPEAT'},bpc,env.copy());whole=span(s,a,end(cj));exitpc=bpc+len(body)+2
     out += [rec(1,whole),rec(1,whole),rec(2,whole)]+g[0]+[rec(11,whole,b=exitpc)]+body+[rec(10,whole,first,next_slot),rec(9,whole,b=cur+1)]
     ns.append(f'(.loop {sh(whole)} {g[1]} {v})');j=cj+1
    else:raise AssertionError(part)
   return out,seq(ns,'Stmt.empty'),j
  env={'a':0,'b':1}
  records,st,j=scan(j+1,{'BESTOW'},0,env)
  ret=span(s,offs[j],end(j));es=offs[j]+len('BESTOW ');e=expr(es,end(j),env)
  assert line(j)==('BESTOW a' if idx<3 else ('BESTOW a + b' if id==0 else 'BESTOW a / b'))
  records += [rec(1,ret),rec(3,ret),rec(2,span(s,es,end(j)))]+e[0]+[rec(13,ret)]
  assert line(j+1)=='CEASE WORK.'
  result[idx]=(records,span(s,ws,end(j+1)),next_slot,st,ret,e[1]);j+=2
 assert lines[j:]==['WORK MAIN:\n','CEASE WORK.\n']
 return result
def validate(w,rs,root,slots,idx):
 assert set(w)=={'ID','Name','Span','Parameters','Slots','Spans','Code','Constants'}
 assert strict_equal((w['ID'],w['Name'],w['Parameters'],w['Slots'],w['Span']),(idx,NAMES[idx],2,slots,root))
 assert len(w['Code'])==len(w['Spans'])==len(w['Constants'])==len(rs)
 for i,((k,a,b,sp,c),r) in enumerate(zip(rs,w['Code'])):
  assert strict_equal(r,{'Kind':k,'A':a,'B':b,'Span':i,'Reserved':0}),(idx,i,r,(k,a,b,sp,c))
  assert strict_equal(w['Spans'][i],sp) and strict_equal(w['Constants'][i],c),(idx,i,sp,w['Spans'][i])
 return [(r['Kind'],r['A'],r['B'],w['Spans'][r['Span']],w['Constants'][i]) for i,r in enumerate(w['Code'])]
def normalize(actual,id,idx):
 # Consume actual opcodes/edges, not the expected emitter's syntax tree.
 def ck(j,k):assert actual[j][0]==k,(idx,j,actual[j],k)
 def ex(j,stops):
  while actual[j][0] not in stops:
   assert actual[j][0] in {1,4,5,15,16,17,28,29};j+=1
  return j
 def gc(j):
  ck(j,2);sp=actual[j][3];ck(j+1,1);start=j+2
  for k in [start,start+2]:ck(k,1);assert actual[k+1][0] in {4,5}
  op=actual[start+4][0];assert op in {20,22}
  return f'(GuardCode.mk {sh(sp)} {op} {lt(actual[start:start+2])} {lt(actual[start+2:start+4])})',start+5
 def sc(lo,hi):
  ns=[];j=lo
  while j<hi:
   ck(j,1);sp=actual[j][3];nxt=actual[j+1][0]
   if nxt==7:
    slot=actual[j+1][1];ck(j+2,2);es=actual[j+2][3];z=ex(j+3,{8});assert actual[z][1]==slot
    ns.append(f'(.assign {sh(sp)} .{PN[slot]} {sh(es)} {lt(actual[j+3:z])})');j=z+1
   elif nxt==30:
    anchor=j+1;capture=actual[anchor][1];ck(j+2,2);aspan=actual[j+2][3];z=ex(j+3,{31})
    a=lt(actual[j+3:z]);assert actual[z][1:3]==(anchor,0);ck(z+1,2);bspan=actual[z+1][3];q=ex(z+2,{31})
    b=lt(actual[z+2:q]);assert actual[q][1:3]==(anchor,1)
    for k,op in enumerate([32,33,34,35]):ck(q+1+k,op)
    target=actual[q+1][1];assert target>idx and actual[q+4][2]==capture
    j=q+5;ck(j,1);ass=actual[j][3];ck(j+1,7);slot=actual[j+1][1];ck(j+2,2);ref=actual[j+2][3];ck(j+3,1);ck(j+4,5);assert actual[j+4][1]==capture-1;ck(j+5,8);assert actual[j+5][1]==slot
    ns.append(f'(.callAssign {sh(sp)} {sh(aspan)} {sh(bspan)} {a} {b} code{id}_{target} ret{id}_{target} es{id}_{target} rs{id}_{target} {sh(ass)} {sh(ref)} .{PN[slot]})');j+=6
   elif nxt==2:
    bs=actual[j+1][3];ck(j+2,2);g,k=gc(j+3);ck(k,11)
    no=actual[k][2];ck(no-1,12);exitpc=actual[no-1][2];ck(exitpc-1,12);assert actual[exitpc-1][2]==exitpc
    ye=no-1;ne=exitpc-1
    if actual[ye-1][0]==10:ye-=1
    if actual[ne-1][0]==10:ne-=1
    ns.append(f'(.choose {sh(sp)} {sh(bs)} {g} {sc(k+1,ye)} {sc(no,ne)})');j=exitpc
   elif nxt==1:
    ck(j+2,2);g,k=gc(j+3);ck(k,11);exitpc=actual[k][2]
    ck(exitpc-2,10);ck(exitpc-1,9);assert actual[exitpc-1][2]==j+1
    ns.append(f'(.loop {sh(sp)} {g} {sc(k+1,exitpc-2)})');j=exitpc
   else:raise AssertionError((idx,j,nxt))
  assert j==hi
  return seq(ns,'Code.empty')
 # Final return from actual record grammar, including arithmetic expression.
 last=len(actual)-1;ck(last,13)
 ret=next(j for j in range(last-1,-1,-1) if actual[j][0]==3)-1
 ck(ret,1);ck(ret+2,2)
 assert ex(ret+3,{13})==last
 return sc(0,ret),sh(actual[ret+2][3]),lt(actual[ret+3:last])
specs={};defs=[];total=0;rejected=0
for x in map(json.loads,(p/'records.jsonl').open()):
 id=x['id'];s=x['source'];assert type(id) is int and id in (0,1) and id not in specs
 expected=build(s,id);wires={};roots={};assert len(x['works'])==4
 for idx in reversed(range(4)):
  w=x['works'][idx];rs,root,slots,st,ret,e=expected[idx]
  wire=validate(w,rs,root,slots,idx);code,es,rr=normalize(wire,id,idx)
  wires[idx]=(wire,slots);roots[idx]=root
  defs.extend([f'def stmt{id}_{idx} : Stmt := {st}',f'def ret{id}_{idx} : Span := {sh(ret)}',f'def expr{id}_{idx} : Expr := {e}',f'def code{id}_{idx} : Code := {code}',f'def es{id}_{idx} : Span := {es}',f'def rs{id}_{idx} : List OpRecord := {rr}',f'theorem cert{id}_{idx} : code{id}_{idx} = compile stmt{id}_{idx} ∧ es{id}_{idx} = expr{id}_{idx}.source ∧ rs{id}_{idx} = emitExpr expr{id}_{idx} := by decide',f'#print axioms cert{id}_{idx}'])
  total+=len(rs)
  def neg(m):
   global rejected
   try:validate(m,rs,root,slots,idx)
   except (AssertionError,IndexError):rejected+=1
   else:raise AssertionError('mutant survived')
  for j in range(len(rs)):
   for k in ['Kind','A','B','Span','Reserved']:
    m=copy.deepcopy(w);m['Code'][j][k]+=1;neg(m)
   m=copy.deepcopy(w);m['Spans'][j]['Start']['Column']+=1;neg(m)
   m=copy.deepcopy(w);m['Constants'][j]+='0';neg(m)
   m=copy.deepcopy(w);m['Code'][j]['Span']=float(j);neg(m)
   m=copy.deepcopy(w);m['Code'][j]['Reserved']=False;neg(m)
 specs[id]=roots[0],wires
 defs.append(f'def spec{id} : Span × Span × Stmt × Expr × Code × Span × List OpRecord := ({sh(roots[0])}, ret{id}_0, stmt{id}_0, expr{id}_0, code{id}_0, es{id}_0, rs{id}_0)')
assert set(specs)=={0,1}
(p/'Specs.lean').write_text('import FV1i\nopen SIC.FV1f\nopen SIC.FV1h (Guard GuardCode)\nopen SIC.FV1i\n'+'\n'.join(defs)+'\ndef specs : Array (Span × Span × Stmt × Expr × Code × Span × List OpRecord) := #[spec0,spec1]\n')
print(f'FV1I_PHYSICAL_RECORDS manuscripts={len(specs)} works=8 records={total} rejected={rejected}')
class Ref(Exception):pass
def run(spec,a,b,budget,at,mut=None):
 root,wires=spec;step=polls=0;cap=1<<65536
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
 def execwork(target,args):
  wire,slots=wires[target];frame=args+[None]*(slots-len(args));stack=[];pc=0;cond=None;pending=None;mutation=None;v=None
  while pc<len(wire):
   k,A,B,sp,c=wire[pc]
   if k==1:
    if mut!='omit-loop-guard' or not (pc>0 and wire[pc-1][0]==1 and wire[pc-1][3]==sp):charge(sp)
   elif k in (2,3):poll(sp)
   elif k==4:stack.append(calc(int(c),sp))
   elif k==5:
    assert frame[A] is not None;stack.append(frame[A])
   elif k==7:assert mutation is None;mutation=A
   elif k==8:
    assert mutation==A and len(stack)==1
    z=stack.pop()
    if mut!='omit-mutation-poll':poll(sp)
    frame[A]=z;mutation=None
   elif k in (15,16,17,28,29):
    y,x=stack.pop(),stack.pop()
    if k in (28,29):
     if y==0:raise Ref('C1-R010',sp)
     q=abs(x)//abs(y)*(-1 if (x<0)!=(y<0) else 1);z=q if k==28 else x-q*y
    else:z={15:lambda:x+y,16:lambda:x-y,17:lambda:x*y}[k]()
    stack.append(calc(z,sp))
   elif k in (20,22):
    y,x=stack.pop(),stack.pop();assert not stack
    cond=x<y if k==20 else x>y
   elif k==11:
    assert cond is not None
    sel=not cond if mut=='reverse-branch' and not any(z[0]==9 and z[3]==sp for z in wire) else cond
    cond=None
    if not sel:pc=B;continue
   elif k in (9,12):pc=B;continue
   elif k==10:
    assert 2<=A<=B<=slots
    frame[A:B]=[None]*(B-A)
   elif k==30:assert pending is None;pending=[]
   elif k==31:assert pending is not None;pending.append(stack.pop())
   elif k==32:
    charge(sp);assert pending is not None and len(pending)==2
    v=execwork(A,pending[::-1] if mut=='swap-arguments' else pending.copy())
   elif k==33:pass
   elif k==34:
    if mut!='omit-post-poll':poll(sp)
   elif k==35:
    assert pending is not None and frame[B-1] is None
    frame[B-1]=v;pending=None;v=None
   elif k==13:
    assert mutation is None and pending is None and len(stack)==1
    poll(sp);return stack.pop()
   else:raise AssertionError(k)
   pc+=1
  raise AssertionError('missing return')
 try:
  poll(None);charge(root);v=execwork(0,[a,b]);poll(root)
  return 'ok',str(v),step,polls,None
 except Ref as e:return e.args[0],'',step,polls,e.args[1]
counts=collections.Counter();mutants=collections.Counter()
with (p/'model-input.tsv').open('w') as f:
 for row in map(json.loads,(p/'outcomes.jsonl').open()):
  id,a,b,bu,at=[row[k] for k in ('id','a','b','budget','cancel')];args=(specs[id],int(a),int(b),bu,at)
  st,v,steps,polls,sp=run(*args);actual=row['actual'];ast='ok' if actual['returned'] else (actual['code'] or 'host-cancel')
  if ast=='C1-R001':ast+='-budget' if actual['cause']=='execution step limit exceeded' else '-ceiling'
  assert (ast,actual['value'],actual['steps'],actual['polls'])==(st,v,steps,polls),(row,st,v,steps,polls)
  assert not actual['output'] and actual['calls']==0
  if sp:assert strict_equal(actual['span'],sp) and actual['source']=='cov2-witness.sic',(actual,sp)
  elif st=='host-cancel':assert actual['span']['Start']['Line']==0 and not actual['source']
  counts[st]+=1
  for mut in ['omit-loop-guard','omit-mutation-poll','reverse-branch','omit-post-poll','swap-arguments']:
   if run(*args,mut=mut)!=(st,v,steps,polls,sp):mutants[mut]+=1
  f.write('\t'.join(map(str,[id,a,b,bu,at,st,v,steps,polls,','.join(map(str,flat(sp))) if sp else '-']))+'\n')
assert all(mutants[k] for k in ['omit-loop-guard','omit-mutation-poll','reverse-branch','omit-post-poll','swap-arguments'])
print('FV1I_NUMERIC_ORACLE_PARITY',dict(counts),sum(counts.values()))
print('FV1I_RUNTIME_NEGATIVES',dict(mutants))
