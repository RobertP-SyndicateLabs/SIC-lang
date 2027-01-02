"""Independent bounded source recognizer and exact v4 record checker.
No specimen lookup; no import of fixture generator or target emitter.
"""
import hashlib,json,re,sys,functools
sys.set_int_max_str_digits(0)
FILE='cov2-witness.sic'
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
TAIL='WORK MAIN:\nCEASE WORK.\n'
POLICY='typed-boolean-v4;entry:charge-before-depth/fresh-frame/by-value;return:owned-required/restore-on-all-exits;failure:unwind-without-continuation;success:restore-post-lifetime-finish;host:final-lifetime'
ARITH={'+':15,'-':16,'*':17,'/':28,'%':29};CMP={'EQUALS':18,'!=':19,'<':20,'<=':21,'>':22,'>=':23}
PREC={'OR':1,'AND':2,**{k:4 for k in CMP},'+':5,'-':5,'*':6,'/':6,'%':6}
NAME=r'[a-z][a-zA-Z0-9]{0,31}';WORK=r'[A-Z][A-Za-z0-9]{0,31}';TYPE=r'INTEGER|BOOLEAN'
# Frozen lexical reservation list from maintained canonical/token.go.
RESERVED=set("""LANGUAGE GRAMMAR CANONICAL SCROLL MODE CHANT PROFILE CIVIL
SIGIL BE AS SET TO INVISIBLE EPHEMERAL WORK SUMMON WITH MUST YIELD BESTOW SEALED SEAL BY
DISCERN OTHERWISE REPEAT WHILE CEASE CHAMBER CLAIM CORE RELEASE IS EQUALS DOES NOT EQUAL
GREATER LESS THAN AT LEAST MOST AND OR INTEGER TEXT BOOLEAN TRUE FALSE
SAY RAISE OMEN FALLS RUIN WEAVE CHOIR ALTAR ROUTE ANSWER GET POST PUT DELETE SUSTAIN MAIN""".split())
def ordinary(n):return n.upper() not in RESERVED
def require(x,why='invalid'):
 if not x:raise ValueError(why)
def pairs_hook(ps):
 d={}
 for k,v in ps:require(k not in d,'duplicate key');d[k]=v
 return d
def parse(raw):
 if isinstance(raw,bytes):raw=raw.decode('utf-8','strict')
 def number(s):require(bool(re.fullmatch(r'0|[1-9][0-9]*',s)),'noncanonical number');return int(s)
 def reject(_):raise ValueError('numeric wire domain')
 return json.loads(raw,object_pairs_hook=pairs_hook,parse_int=number,parse_float=reject,parse_constant=reject)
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
def ast(src):
 require(type(src) is str and len(src)<=65536 and src.isascii() and src.startswith(HEAD) and src.endswith(TAIL),'source envelope')
 lines=src.splitlines(keepends=True);start=[0];require(len(lines)<=2000,'line count')
 for l in lines:
  require(l.endswith('\n') and not l[:-1].endswith(' ') and not any(ord(x)<32 for x in l[:-1]),'line form');start.append(start[-1]+len(l))
 def line(i):return lines[i][:-1]
 def extent(i):return span(src,start[i],start[i+1]-1)
 def sub(i,a,b):return span(src,start[i]+a,start[i]+b)
 def expr(i,lo,hi):
  st=line(i)[lo:hi];ts=[];p=0
  while p<len(st):
   if st[p]==' ':p+=1;continue
   m=re.match(r'[a-zA-Z][a-zA-Z0-9]*|[0-9]+|!=|<=|>=|[-+*/%<>()]',st[p:])
   require(m is not None,'token');ts.append((m[0],lo+p,lo+p+len(m[0])));p+=len(m[0])
  require(0<len(ts)<=128,'expression tokens');at=0
  def take():
   nonlocal at
   require(at<len(ts),'missing operand');t=ts[at];at+=1;return t
  def walk(minimum):
   nonlocal at
   token,a,b=take()
   def end(x):return x[1]['End']['Offset']-start[i]
   def begin(x):return x[1]['Start']['Offset']-start[i]
   if token=='(':
    left=walk(1);cl=take();require(cl[0]==')','group');left=(left[0],sub(i,a,cl[2]),*left[2:])
   elif token in ('NOT','-'):
    require(token!='NOT' or minimum<=3,'NOT grouping');child=walk(3 if token=='NOT' else 7);left=('unary',sub(i,a,end(child)),token,child)
   elif token in ('TRUE','FALSE'):left=('bool',sub(i,a,b),token)
   elif re.fullmatch(r'0|[1-9][0-9]*',token):
    require(len(token)<=19729 and int(token).bit_length()<=65536,'literal ceiling');left=('lit',sub(i,a,b),token)
   else:require(re.fullmatch(NAME,token) is not None,'reference');left=('ref',sub(i,a,b),token)
   compared=False
   while at<len(ts) and PREC.get(ts[at][0],0)>=minimum:
    op,_,_=take();p=PREC[op];require(not(op in CMP and compared),'comparison chain');compared|=op in CMP
    rhs=walk(p+1);left=('binary',sub(i,begin(left),end(rhs)),op,left,rhs)
   return left
  res=walk(1);require(at==len(ts),'trailing expression');return res
 def body(i,stop,depth=0):
  require(depth<=8,'structure depth');out=[]
  while line(i) not in stop and not line(i).startswith('BESTOW '):
   s=line(i);sp=extent(i)
   m=re.fullmatch(fr'SIGIL ({NAME})(?: AS ({TYPE}))? BE (.+)',s)
   a=re.fullmatch(fr'({NAME}) BECOMES (.+)',s)
   c=re.fullmatch(fr'SUMMON WORK ({WORK})(?: WITH (.+))? TO YIELD SIGIL ({NAME})',s)
   if m:out.append(('bind',sp,m[1],m[2],expr(i,m.start(3),m.end(3))));i+=1
   elif a:out.append(('assign',sp,a[1],expr(i,a.start(2),a.end(2))));i+=1
   elif c:
    args=[]
    if c[2] is not None:
     p=c.start(2)
     for raw in c[2].split(', '):
      if re.fullmatch(fr'SIGIL {NAME}',raw):args.append(('ref',sub(i,p,p+len(raw)),raw[6:]))
      elif raw in ('TRUE','FALSE'):args.append(('bool',sub(i,p,p+len(raw)),raw))
      elif re.fullmatch(r'0|[1-9][0-9]*',raw):args.append(('lit',sub(i,p,p+len(raw)),raw))
      else:raise ValueError('argument')
      p+=len(raw)+2
    out.append(('call',sp,c[1],c[3],tuple(args)));i+=1
   elif s.startswith('DISCERN ') and s.endswith(':'):
    e=expr(i,len('DISCERN '),len(s)-1);yes,j=body(i+1,{'OTHERWISE:'},depth+1);require(line(j)=='OTHERWISE:','alternative')
    no,k=body(j+1,{'CEASE DISCERN'},depth+1);require(line(k)=='CEASE DISCERN' and yes and no,'discern')
    out.append(('choose',span(src,start[i],start[k+1]-1),span(src,start[i],start[j]),span(src,start[j],start[k]),e,yes,no));i=k+1
   elif s.startswith('REPEAT WHILE ') and s.endswith(':'):
    e=expr(i,len('REPEAT WHILE '),len(s)-1);xs,j=body(i+1,{'CEASE REPEAT'},depth+1);require(line(j)=='CEASE REPEAT' and xs,'repeat')
    out.append(('loop',span(src,start[i],start[j+1]-1),e,xs));i=j+1
   else:raise ValueError('unsupported statement '+s)
  return out,i
 works=[];names=set();i=len(HEAD.splitlines())
 while line(i)!='WORK MAIN:':
  m=re.fullmatch(fr'WORK ({WORK})(?: WITH (.+))? MUST YIELD ({TYPE}):',line(i));require(m and m[1] not in names and ordinary(m[1]),'WORK header')
  names.add(m[1]);begin=i;params=[]
  for p in m[2].split(', ') if m[2] else []:
   q=re.fullmatch(fr'SIGIL ({NAME}) AS ({TYPE})',p);require(q and q[1] not in [x[0] for x in params] and ordinary(q[1]),'parameters');params.append((q[1],q[2]))
  require(len(params)<=4,'arity');nodes,j=body(i+1,{'CEASE WORK.'})
  require(line(j).startswith('BESTOW ') and line(j+1)=='CEASE WORK.','final return')
  ret=('return',extent(j),expr(j,len('BESTOW '),len(line(j))))
  works.append(dict(name=m[1],params=params,return_type=m[3],span=span(src,start[begin],start[j+2]-1),body=nodes+[ret]));i=j+2
 require(''.join(lines[i:])==TAIL and 0<len(works)<=32 and 'Parent' in names,'root/MAIN')
 return works
@functools.lru_cache(maxsize=64)
def expected(src):
 works=ast(src);ids={w['name']:i for i,w in enumerate(works)};recordworks=[];edges={i:set() for i in range(len(works))}
 for wid,w in enumerate(works):
  rec=[];spans=[];constants=[];types=[p[1] for p in w['params']]
  def emit(k,sp,a=0,b=0,c=''):
   i=len(rec);rec.append({'Kind':k,'Reserved':0,'A':a,'B':b,'Span':i});spans.append(sp);constants.append(c);return i
  def expr(e,env):
   kind,sp=e[:2];emit(1,sp)
   if kind=='ref':s=env[e[2]];emit(5,sp,s);return types[s]
   if kind=='lit':require(len(e[2])<=19729 and int(e[2]).bit_length()<=65536,'ceiling');emit(4,sp,c=e[2]);return 'INTEGER'
   if kind=='bool':emit(37 if e[2]=='TRUE' else 36,sp);return 'BOOLEAN'
   if kind=='unary':
    _,_,op,x=e;t=expr(x,env);require((op,t) in [('NOT','BOOLEAN'),('-','INTEGER')],'unary type');emit(38 if op=='NOT' else 14,sp);return t
   _,_,op,l,r=e;left=expr(l,env)
   if op in ('AND','OR'):
    require(left=='BOOLEAN','logical left');q=emit(39 if op=='AND' else 40,sp)
    require(expr(r,env)=='BOOLEAN','logical right');rec[q]['B']=len(rec);return 'BOOLEAN'
   right=expr(r,env);require(left==right and (left=='INTEGER' or op in ('EQUALS','!=')),'binary type')
   emit((ARITH|CMP)[op],sp);return 'INTEGER' if op in ARITH else 'BOOLEAN'
  def rooted(e,env,want=None):
   emit(2,e[1]);t=expr(e,env);require(want is None or want==t,'rooted type');return t
  def define(env,name,t):
   require(name not in env and ordinary(name),'fresh binding');s=len(types);types.append(t);env[name]=s;return s
  def seq(nodes,env):
   for n in nodes:
    kind,sp=n[:2];emit(1,sp)
    if kind=='bind':t=rooted(n[4],env,n[3]);s=define(env,n[2],t);emit(6,sp,s)
    elif kind=='assign':slot=env[n[2]];emit(7,sp,slot);rooted(n[3],env,types[slot]);emit(8,sp,slot)
    elif kind=='return':emit(3,sp);rooted(n[2],env,w['return_type']);emit(13,sp)
    elif kind=='call':
     _,_,target,cap,args=n;j=ids[target];edges[wid].add(j);tw=works[j]
     require(len(args)==len(tw['params']) and cap not in env,'arity/binding');idx=len(types)+1;anchor=emit(30,sp,idx,len(args))
     for k,(arg,(_,t)) in enumerate(zip(args,tw['params'])):rooted(arg,env,t);emit(31,arg[1],anchor,k)
     entry=len(rec);emit(32,sp,j,entry+1);emit(33,sp,anchor);emit(34,sp,anchor);emit(35,sp,anchor,idx)
     require(define(env,cap,tw['return_type'])+1==idx,'capture')
    elif kind=='choose':
     _,_,bs,os,e,y,no=n;emit(2,bs);emit(2,bs);rooted(e,env,'BOOLEAN');skip=emit(11,bs)
     first=len(types);seq(y,dict(env))
     if len(types)!=first:emit(10,bs,first,len(types))
     yesend=emit(12,bs);rec[skip]['B']=len(rec);first=len(types);seq(no,dict(env))
     if len(types)!=first:emit(10,os,first,len(types))
     noend=emit(12,os);rec[yesend]['B']=rec[noend]['B']=len(rec)
    elif kind=='loop':
     _,_,e,nodes=n;guard=emit(1,sp);emit(2,sp);rooted(e,env,'BOOLEAN');skip=emit(11,sp)
     first=len(types);seq(nodes,dict(env));emit(10,sp,first,len(types));emit(9,sp,b=guard);rec[skip]['B']=len(rec)
    else:raise ValueError('statement')
  seq(w['body'],dict((x[0],i) for i,x in enumerate(w['params'])))
  require(len(rec)<=4096 and len(types)<=128,'profile storage')
  recordworks.append({'ID':wid,'Name':w['name'],'Span':w['span'],'Parameters':len(w['params']),'Slots':len(types),'Code':rec,'Spans':spans,'Constants':constants,'Types':types,'Return':w['return_type']})
 root=ids['Parent'];seen=set();pending=set()
 def dfs(i):
  require(i not in pending,'cycle')
  if i in seen:return
  pending.add(i)
  for j in edges[i]:dfs(j)
  pending.remove(i);seen.add(i)
 dfs(root);require(seen==set(range(len(works))),'all WORKs reachable')
 require(sum(len(w['Code']) for w in recordworks)<=16384 and sum(w['Slots'] for w in recordworks)<=8192,'aggregate bounds')
 return {'Version':4,'Source':list(hashlib.sha256(src.encode('ascii')).digest()),'File':FILE,'RootName':'Parent','Policy':POLICY,'Root':root,'Works':recordworks}
def verify(c):
 try:return type(c) is dict and set(c)=={'id','source','bundle'} and type(c['id']) is int and c['id']>=0 and equal(c['bundle'],expected(c['source']))
 except (KeyError,ValueError,TypeError,IndexError,RecursionError,OverflowError):return False
