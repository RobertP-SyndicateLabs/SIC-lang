"""Exact source grammar and independent complete v3 record reconstruction.

Finite identified specimens, not a general SIC parser or semantic proof.
Every opcode, jump target, full end-exclusive span, constant and slot
is derived from source text, never trusted from the submitted record.
"""
import hashlib,json,re,sys,functools
from fixtures import HEAD,P,C,TAIL,CLOSE,specs
sys.set_int_max_str_digits(0)
FILE='cov2-witness.sic'
POLICY='entry:charge-before-depth/fresh-frame/by-value;return:owned-required/restore-on-all-exits;failure:unwind-without-continuation;success:restore-post-lifetime-finish;host:final-lifetime'
ARITH={'+':15,'-':16,'*':17,'/':28,'%':29}
CMP={'<':20,'>':22}
def pairs_hook(ps):
 d={}
 for k,v in ps:
  if k in d:raise ValueError('duplicate key')
  d[k]=v
 return d
def parse(raw):
 if isinstance(raw,bytes):raw=raw.decode('utf-8','strict')
 def number(s):
  if not re.fullmatch(r'0|[1-9][0-9]*',s):raise ValueError('noncanonical number')
  return int(s)
 return json.loads(raw,object_pairs_hook=pairs_hook,parse_int=number,parse_constant=lambda _:(_ for _ in ()).throw(ValueError('nonfinite')))
def equal(a,b):
 if type(a) is not type(b):return False
 if isinstance(a,dict):return a.keys()==b.keys() and all(equal(a[k],b[k]) for k in a)
 if isinstance(a,(list,tuple)):return len(a)==len(b) and all(equal(x,y) for x,y in zip(a,b))
 return a==b
def pos(s,n):return {'Offset':n,'Line':s.count('\n',0,n)+1,'Column':n-s.rfind('\n',0,n)}
def span(s,a,b):return {'Start':pos(s,a),'End':pos(s,b)}
ZERO={'Start':{'Offset':0,'Line':0,'Column':0},'End':{'Offset':0,'Line':0,'Column':0}}
def sp6(sp):return tuple(sp[k][j] for k in ('Start','End') for j in ('Offset','Line','Column'))
def sptext(sp):return 'sp('+','.join(map(str,sp6(sp)))+')'
WORD=r'[a-z]+'
ATOM=r'(?:[a-z]+|0|[1-9][0-9]*)'
FIXTURES={x['id']:x for x in specs()}
def ast(src):
 if type(src) is not str or not src.isascii() or not src.startswith(HEAD+P) or not src.endswith(TAIL):raise ValueError('source envelope')
 lines=src.splitlines(keepends=True);start=[0]
 for l in lines:start.append(start[-1]+len(l))
 def line(i):
  if not lines[i].endswith('\n'):raise ValueError('line ending')
  return lines[i][:-1]
 def extent(i):return span(src,start[i],start[i+1]-1)
 def sub(i,lo,hi):return span(src,start[i]+lo,start[i]+hi)
 def expr(i,lo,hi,guard=False):
  s=line(i)[lo:hi];sp=sub(i,lo,hi)
  if not guard and re.fullmatch(ATOM,s):return ('lit' if s.isdigit() else 'ref',sp,s)
  m=re.fullmatch(fr'({ATOM}) ([<>]) ({ATOM})' if guard else fr'({ATOM}) ([-+*/%]) ({ATOM})',s)
  if not m:raise ValueError('unsupported expression '+s)
  l=expr(i,lo+m.start(1),lo+m.end(1));r=expr(i,lo+m.start(3),lo+m.end(3))
  return ('binary',sp,m[2],l,r)
 def body(i,stop):
  out=[]
  while line(i) not in stop:
   s=line(i);sp=extent(i)
   m=re.fullmatch(fr'({WORD}) BECOMES (.+)',s)
   c=re.fullmatch(fr'SUMMON WORK Child WITH SIGIL ({WORD}), SIGIL ({WORD}) TO YIELD SIGIL ({WORD})',s)
   if m:
    out.append(('assign',sp,m[1],expr(i,m.start(2),m.end(2))));i+=1
   elif c:
    args=tuple(('ref',sub(i,c.start(k)-len('SIGIL '),c.end(k)),c[k]) for k in (1,2))
    out.append(('call',sp,'Child',c[3],args));i+=1
   elif s.startswith('DISCERN ') and s.endswith(':'):
    e=expr(i,len('DISCERN '),len(s)-1,True)
    yes,j=body(i+1,{'OTHERWISE:'});no,k=body(j+1,{'CEASE DISCERN'})
    out.append(('choose',span(src,start[i],start[k+1]-1),span(src,start[i],start[j]),span(src,start[j],start[k]),e,yes,no));i=k+1
   elif s.startswith('REPEAT WHILE ') and s.endswith(':'):
    e=expr(i,len('REPEAT WHILE '),len(s)-1,True);xs,j=body(i+1,{'CEASE REPEAT'})
    out.append(('loop',span(src,start[i],start[j+1]-1),e,xs));i=j+1
   else:raise ValueError('unsupported statement '+s)
  return out,i
 # Return can be expression but is required exactly once at each WORK end.
 result=[]
 i=len(HEAD.splitlines())
 for name,header,params in [('Parent',P,('a','b','c')),('Child',C,('x','y'))]:
  if line(i)+'\n'!=header:
   if name=='Child':break
   raise ValueError('parent header')
  begin=i
  # Find fixed final BESTOW delimiter; no early return in supported envelope.
  j=i+1
  while not line(j).startswith('BESTOW '):j+=1
  stop=line(j)
  b,k=body(i+1,{stop})
  if k!=j or line(j+1)!='CEASE WORK.':raise ValueError('return/end')
  ret=('return',extent(j),expr(j,len('BESTOW '),len(stop)))
  result.append(dict(name=name,params=params,span=span(src,start[begin],start[j+2]-1),body=b+[ret]))
  i=j+2
 if ''.join(lines[i:])!=TAIL:raise ValueError('trailing source')
 return result

@functools.lru_cache(maxsize=35)
def expected(src):
 works=ast(src);recordworks=[]
 for wid,w in enumerate(works):
  rec=[];spans=[];constants=[];nextslot=len(w['params'])
  def emit(k,sp,a=0,b=0,c=''):
   i=len(rec);rec.append({'Kind':k,'Reserved':0,'A':a,'B':b,'Span':i});spans.append(sp);constants.append(c);return i
  def expr(e,env):
   kind,sp=e[:2];emit(1,sp)
   if kind=='ref':emit(5,sp,env[e[2]])
   elif kind=='lit':emit(4,sp,c=e[2])
   else:
    _,_,op,l,r=e;expr(l,env);expr(r,env);emit((ARITH|CMP)[op],sp)
  def rooted(e,env):emit(2,e[1]);expr(e,env)
  def seq(nodes,env):
   nonlocal nextslot
   for n in nodes:
    kind,sp=n[:2];emit(1,sp)
    if kind=='assign':
     slot=env[n[2]];emit(7,sp,slot);rooted(n[3],env);emit(8,sp,slot)
    elif kind=='return':
     emit(3,sp);rooted(n[2],env);emit(13,sp)
    elif kind=='call':
     _,_,target,cap,args=n
     if cap in env or len(works)!=2 or target!='Child':raise ValueError('call scope')
     idx=nextslot+1;anchor=emit(30,sp,idx,len(args))
     for j,arg in enumerate(args):rooted(arg,env);emit(31,arg[1],anchor,j)
     entry=len(rec);emit(32,sp,1,entry+1)
     emit(33,sp,anchor);emit(34,sp,anchor);emit(35,sp,anchor,idx)
     env[cap]=nextslot;nextslot+=1
    elif kind=='choose':
     _,_,bs,os,e,y,nopath=n
     emit(2,bs);emit(2,bs);rooted(e,env);skip=emit(11,bs)
     first=nextslot;seq(y,dict(env))
     if nextslot!=first:emit(10,bs,first,nextslot)
     yesend=emit(12,bs);rec[skip]['B']=len(rec)
     first=nextslot;seq(nopath,dict(env))
     if nextslot!=first:emit(10,os,first,nextslot)
     noend=emit(12,os)
     rec[yesend]['B']=rec[noend]['B']=len(rec)
    elif kind=='loop':
     _,_,e,nodes=n
     guard=emit(1,sp);emit(2,sp);rooted(e,env);skip=emit(11,sp)
     first=nextslot;seq(nodes,dict(env));emit(10,sp,first,nextslot);emit(9,sp,b=guard)
     rec[skip]['B']=len(rec)
    else:raise ValueError('statement')
  seq(w['body'],dict(zip(w['params'],range(nextslot))))
  recordworks.append({'ID':wid,'Name':w['name'],'Span':w['span'],'Parameters':len(w['params']),'Slots':nextslot,'Code':rec,'Spans':spans,'Constants':constants})
 return {'Version':3,'Source':list(hashlib.sha256(src.encode('ascii')).digest()),'File':FILE,'RootName':'Parent','Policy':POLICY,'Root':0,'Works':recordworks}
def verify(c):
 try:
  return type(c) is dict and set(c)=={'id','source','bundle'} and type(c['id']) is int and c['source']==FIXTURES[c['id']]['source'] and equal(c['bundle'],expected(c['source']))
 except (KeyError,ValueError,TypeError,IndexError):return False
