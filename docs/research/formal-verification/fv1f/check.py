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
defs=[]; specs={}; total=0
for x in map(json.loads,(p/'records.jsonl').open()):
 i=x['id'];s=x['source'];op=['/','%'][i%2];c=i//2+1
 expected='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'+f'WORK Parent WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:\nSUMMON WORK Pair WITH SIGIL a, SIGIL b TO YIELD SIGIL r\nBESTOW a - r\nCEASE WORK.\nWORK Pair WITH SIGIL x AS INTEGER, SIGIL y AS INTEGER MUST YIELD INTEGER:\nBESTOW (x {op} y) + {c}\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n'
 assert s==expected
 ca,ce=line(s,'SUMMON WORK Pair'); cs=span(s,ca,ce)
 pa,pe=line(s,'BESTOW a'); ps=span(s,pa,pe)
 da,de=line(s,'BESTOW (x'); ds=span(s,da,de)
 root=span(s,s.index('WORK Parent'),s.index('\nWORK Pair'))
 child=span(s,s.index('\nWORK Pair')+1,s.index('WORK MAIN')-1)
 a1=s.index('SIGIL a',ca);a2=s.index('SIGIL b',a1+7)
 m=expr(s,a1,a1+7,'ref',0);n=expr(s,a2,a2+7,'ref',1)
 aa=expr(s,pa+7,pa+8,'ref',0);rr=expr(s,pe-1,pe,'ref',2)
 pp=binary(s,pa+7,pe,'-',aa,rr)
 xx=expr(s,da+8,da+9,'ref',0);yy=expr(s,da+12,da+13,'ref',1)
 xy=binary(s,da+7,da+14,op,xx,yy);cc=expr(s,de-1,de,'lit',c)
 ch=binary(s,da+7,de,'+',xy,cc)
 parent=[rec(1,cs),rec(30,cs,3,2),rec(2,m[0][0][3])]+m[0]+[rec(31,m[0][0][3],1,0),rec(2,n[0][0][3])]+n[0]+[rec(31,n[0][0][3],1,1),rec(32,cs,1,11),rec(33,cs,1),rec(34,cs,1),rec(35,cs,1,3),rec(1,ps),rec(3,ps),rec(2,pp[0][0][3])]+pp[0]+[rec(13,ps)]
 childr=[rec(1,ds),rec(3,ds),rec(2,ch[0][0][3])]+ch[0]+[rec(13,ds)]
 assert x['parent']['Span']==root and x['child']['Span']==child
 for name,w,nameid,slots,expected in [('parent',x['parent'],('Parent',0),3,parent),('child',x['child'],('Pair',1),2,childr)]:
  assert (w['Name'],w['ID'])==nameid and w['Parameters']==2 and w['Slots']==slots
  assert_wire(w,expected)
  total+=len(expected)
  # All fields independently checked; explicit negative controls for every opcode/operand/index/reserved/constant/span.
  import copy
  for j in range(len(expected)):
   for field in ['Kind','Reserved','A','B','Span']:
    bad=copy.deepcopy(w);bad['Code'][j][field]+=1
    try:assert_wire(bad,expected)
    except (AssertionError,IndexError):pass
    else:raise AssertionError('mutant survived')
   bad=copy.deepcopy(w);bad['Spans'][j]['Start']['Column']+=1
   try:assert_wire(bad,expected)
   except AssertionError:pass
   else:raise AssertionError('span mutant')
   bad=copy.deepcopy(w);bad['Constants'][j]+='0'
   try:assert_wire(bad,expected)
   except AssertionError:pass
   else:raise AssertionError('constant mutant')
 defs.append(f'def spec{i} : Composition := ⟨{sh(root)}, {sh(cs)}, {sh(ds)}, {sh(ps)}, {m[1]}, {n[1]}, {ch[1]}, {pp[1]}⟩')
 specs[i]=root,cs,ds,ps,wire(x['parent']),wire(x['child'])
print(f'FV1F_ACTUAL_RECORD_CERTIFICATES {len(specs)} records={total} mutated_fields={7*total}')
# independent interpreter of actual numeric records, using Python integers and a fresh child frame.
class Ref(Exception):pass
def run(spec,a,b,budget,at):
 root,call,ds,ps,parent,child=spec;step=poll=0; cap=1<<65536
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
 def recs(code,frame):
  stack=[];pending=None
  for k,A,B,sp,c in code:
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
   elif k==32:charge(sp);v=recs(child,pending.copy())
   elif k==33:pass
   elif k==34:check(sp)
   elif k==35:frame.append(v);pending=None
   elif k==13:check(sp);return stack.pop()
   else:raise AssertionError(k)
  raise AssertionError('missing return')
 try:
  check(None);charge(root);v=recs(parent,[a,b]);check(root);return 'ok',str(v),step,poll,None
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
print('FV1F_PYTHON_NUMERIC_MACHINE_PARITY',dict(cnt),sum(cnt.values()))
(p/'Specs.lean').write_text('import FV1f\nopen SIC.FV1f\n'+'\n'.join(defs)+'\ndef specs : Array Composition := #['+','.join(f'spec{i}' for i in specs)+']\n')
