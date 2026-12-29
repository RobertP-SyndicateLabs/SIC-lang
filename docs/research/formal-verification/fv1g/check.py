import json,sys,pathlib,collections
sys.set_int_max_str_digits(0)
p=pathlib.Path(sys.argv[1])
def pos(s,o):
 return {'Offset':o,'Line':s.count('\n',0,o)+1,'Column':o-s.rfind('\n',0,o)}
def span(s,a,b): return {'Start':pos(s,a),'End':pos(s,b)}
def flat(s): return [s[k][j] for k in ['Start','End'] for j in ['Offset','Line','Column']]
def sh(s): return '(span '+ ' '.join(map(str,flat(s)))+')'
def wire(w): return [(r['Kind'],r['A'],r['B'],w['Spans'][r['Span']],w['Constants'][i]) for i,r in enumerate(w['Code'])]
def rec(k,s,a=0,b=0,c=''):return (k,a,b,s,c)
def assert_wire(w,expected):
 assert len(w['Code'])==len(w['Spans'])==len(w['Constants'])==len(expected)
 assert all(r['Span']==i and r['Reserved']==0 and set(r)=={'Kind','A','B','Span','Reserved'} for i,r in enumerate(w['Code']))
 assert wire(w)==expected,(wire(w),expected)
def expr(s,lo,hi,kind,v):
 sp=span(s,lo,hi)
 if kind=='lit': return [rec(1,sp),rec(4,sp,c=str(v))], f'(.literal {sh(sp)} {v})'
 return [rec(1,sp),rec(5,sp,a=v)], f'(.ref {sh(sp)} .'+('capacity' if v==0 else 'demand')+')'
def binary(s,lo,hi,op,l,r):
 sp=span(s,lo,hi)
 return [rec(1,sp)]+l[0]+r[0]+[rec({'+':15,'-':16,'*':17,'/':28,'%':29}[op],sp)], f'(.binary {sh(sp)} .'+{'+':'add','-':'sub','*':'mul','/':'quo','%':'rem'}[op]+f' {l[1]} {r[1]})'
def line(s,t): a=s.index(t);return a,s.index('\n',a)
import copy
defs=[];specs={};total=0
prefix='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
for x in map(json.loads,(p/'records.jsonl').open()):
 i=x['id'];s=x['source'];layout=i//2;op=['/','%'][i%2];n=[2,3,4,3,4][layout]
 assert i not in specs
 expected=prefix
 names=['Parent']+[f'W{j}' for j in range(1,n)]
 for j,name in enumerate(names):
  expected+=f'WORK {name} WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\n'
  if j==n-1:expected+=f'BESTOW (a {op} b) + 1\n'
  else:
   expected+=f'SUMMON WORK W{j+1} WITH SIGIL a, SIGIL b TO YIELD SIGIL r\n'
   last='r'
   if layout>=3 and j==0:expected+=f'SUMMON WORK W{n-1} WITH SIGIL a, SIGIL r TO YIELD SIGIL s\n';last='s'
   expected+=f'BESTOW a - {last}\n'
  expected+='CEASE WORK.\n'
 expected+='WORK MAIN:\nCEASE WORK.\n'
 assert s==expected and len(x['works'])==n
 bodies={};wires={};roots={}
 for j,name in enumerate(names):
  w=x['works'][j];start=s.index('\nWORK '+name+' WITH')+1;end=s.index('\nCEASE WORK.',start)+len('\nCEASE WORK.')
  root=span(s,start,end);roots[j]=root
  assert w['Span']==root
  calls=[];records=[];lastslot=1
  if j!=n-1:
   start1=s.index('SUMMON WORK',start)
   for k,target in enumerate([j+1]+([n-1] if layout>=3 and j==0 else [])):
    ca=start1;ce=s.index('\n',ca);cs=span(s,ca,ce)
    a1=s.index('SIGIL a',ca);a2=s.index('SIGIL '+('b' if k==0 else 'r'),a1+7)
    a=expr(s,a1,a1+7,'ref',0);b=expr(s,a2,a2+7,'ref',lastslot)
    anchor=len(records)+1;capture=3+k
    records += [rec(1,cs),rec(30,cs,capture,2),rec(2,a[0][0][3])]+a[0]+[rec(31,a[0][0][3],anchor,0),rec(2,b[0][0][3])]+b[0]+[rec(31,b[0][0][3],anchor,1),rec(32,cs,target,anchor+10),rec(33,cs,anchor),rec(34,cs,anchor),rec(35,cs,anchor,capture)]
    calls.append((cs,a[1],b[1],target))
    lastslot=capture-1;start1=ce+1
  ra=s.index('BESTOW ',start);re=s.index('\n',ra);rs=span(s,ra,re)
  if j==n-1:
   a=expr(s,ra+8,ra+9,'ref',0);b=expr(s,ra+12,ra+13,'ref',1)
   xy=binary(s,ra+7,ra+14,op,a,b);e=binary(s,ra+7,re,'+',xy,expr(s,re-1,re,'lit',1))
  else:
   a=expr(s,ra+7,ra+8,'ref',0);b=expr(s,re-1,re,'ref',lastslot);e=binary(s,ra+7,re,'-',a,b)
  records += [rec(1,rs),rec(3,rs),rec(2,e[0][0][3])]+e[0]+[rec(13,rs)]
  bodies[j]=(calls, f'(.ret {sh(rs)} {e[1]})')
  assert (w['Name'],w['ID'],w['Parameters'],w['Slots'])==(name,j,2,lastslot+1)
  assert_wire(w,records)
  wires[j]=wire(w);total+=len(records)
  for k in range(len(records)):
   for field in ['Kind','Reserved','A','B','Span']:
    bad=copy.deepcopy(w);bad['Code'][k][field]+=1
    try:assert_wire(bad,records)
    except (AssertionError,IndexError):pass
    else:raise AssertionError('mutant survived '+field)
   bad=copy.deepcopy(w);bad['Spans'][k]['Start']['Column']+=1
   try:assert_wire(bad,records)
   except AssertionError:pass
   else:raise AssertionError('span mutant')
   bad=copy.deepcopy(w);bad['Constants'][k]+='0'
   try:assert_wire(bad,records)
   except AssertionError:pass
   else:raise AssertionError('constant mutant')
 def body(j):
  calls,tail=bodies[j]
  for cs,a,b,target in reversed(calls):
   tail=f'(.call {sh(cs)} {a} {b} {body(target)} {tail})'
  return tail
 defs.append(f'def spec{i} : Span × Body := ({sh(roots[0])}, {body(0)})')
 specs[i]=roots[0],wires
assert set(specs)==set(range(10))
print(f'FV1G_RECORD_CERTIFICATES {len(specs)} records={total} mutated_fields={7*total}')
class Ref(Exception):pass
def run(spec,a,b,budget,at):
 root,wires=spec;step=poll=0; cap=1<<65536
 def check(sp):
  nonlocal poll
  poll+=1
  if at and poll>=at:raise Ref('host-cancel' if sp is None else 'C1-R018',sp)
 def charge(sp):
  nonlocal step
  check(sp)
  if step>=budget:raise Ref('C1-R001-budget',sp)
  step+=1
 def calc(v,sp):
  if not -cap<v<cap:raise Ref('C1-R001-ceiling',sp)
  return v
 def recs(target,frame):
  stack=[];pending=None
  for k,A,B,sp,c in wires[target]:
   if k==1:charge(sp)
   elif k in (2,3):check(sp)
   elif k==4:stack.append(calc(int(c),sp))
   elif k==5:stack.append(frame[A])
   elif k in (15,16,17,28,29):
    y,x=stack.pop(),stack.pop()
    if k in (28,29):
     if y==0:raise Ref("C1-R010",sp)
     q=abs(x)//abs(y)*(-1 if (x<0)!=(y<0) else 1)
     v=q if k==28 else x-q*y
    else:v={15:lambda:x+y,16:lambda:x-y,17:lambda:x*y}[k]()
    stack.append(calc(v,sp))
   elif k==30:pending=[]
   elif k==31:pending.append(stack.pop())
   elif k==32:charge(sp);v=recs(A,pending.copy())
   elif k==33:pass
   elif k==34:check(sp)
   elif k==35:
    assert B==len(frame)+1
    frame.append(v);pending=None
   elif k==13:check(sp);return stack.pop()
   else:raise AssertionError(k)
  raise AssertionError('missing return')
 try:
  check(None);charge(root);v=recs(0,[a,b]);check(root);return 'ok',str(v),step,poll,None
 except Ref as e:return e.args[0],'',step,poll,e.args[1]
f=(p/'model-input.tsv').open('w')
cnt=collections.Counter()
for row in map(json.loads,(p/'outcomes.jsonl').open()):
 i,a,b,bu,at=[row[k] for k in ('id','a','b','budget','cancel')]
 st,v,steps,polls,sp=run(specs[i],int(a),int(b),bu,at)
 actual=row['actual']; ast='ok' if actual['returned'] else (actual['code'] or 'host-cancel')
 if ast=='C1-R001':ast+='-budget' if actual['cause']=='execution step limit exceeded' else '-ceiling'
 assert (ast,actual['value'],actual['steps'],actual['polls'])==(st,v,steps,polls),(row,st,v,steps,polls)
 assert not actual['output'] and actual['calls']==0
 if sp: assert actual['span']==sp
 elif st=='host-cancel':assert actual['span']['Start']['Line']==0
 cnt[st]+=1
 f.write('\t'.join(map(str,[i,a,b,bu,at,st,v,steps,polls,','.join(map(str,flat(sp))) if sp else '-']))+'\n')
f.close()
print('FV1G_PYTHON_PARITY',dict(cnt),sum(cnt.values()))
(p/'Specs.lean').write_text('import FV1g\nopen SIC.FV1f SIC.FV1g\n'+'\n'.join(defs)+'\ndef specs : Array (Span × Body) := #['+','.join(f'spec{i}' for i in specs)+']\n')
