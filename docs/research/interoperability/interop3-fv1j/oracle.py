"""Independent source AST scheduler and mathematical oracle (not record interpreter)."""
from semantics import ast,parse,equal,FILE,ZERO,require
class Refusal(Exception):pass
def run(works,values,budget,cutoff,trace=False):
 f=dict(value='',code='',cause='',source='',output='',span=ZERO,steps=0,polls=0,calls=0,returned=False);events=[]
 def event(kind,span):
  if trace:events.append({'kind':kind,'span':span})
 def refuse(code,cause,span):
  f.update(code=code,cause=cause,source=FILE if code else '',span=span);raise Refusal()
 def poll(span):
  f['polls']+=1;event('poll',span)
  if cutoff==f['polls']:refuse('C1-R018' if span!=ZERO else '','context canceled',span)
 def charge(span):
  poll(span)
  if budget==f['steps']:refuse('C1-R001','execution step limit exceeded',span)
  f['steps']+=1;event('charge',span)
 def checked(z,span):
  if abs(z)>=1<<65536:refuse('C1-R001','INTEGER resource ceiling exceeded',span)
  return z
 def calc(op,x,y,span):
  if op=='<':return x<y
  if op=='>':return x>y
  if op=='<=':return x<=y
  if op=='>=':return x>=y
  if op=='EQUALS':return type(x) is type(y) and x==y
  if op=='!=':return not(type(x) is type(y) and x==y)
  if op=='+':z=x+y
  elif op=='-':z=x-y
  elif op=='*':z=x*y
  else:
   if y==0:refuse('C1-R010','INTEGER division by zero',span)
   q,r=divmod(x,y)
   if r and (x<0)!=(y<0):q+=1
   z=q if op=='/' else x-y*q
  return checked(z,span)
 def e(x,frame):
  kind,span=x[:2];charge(span)
  if kind=='lit':return checked(int(x[2]),span)
  if kind=='bool':return x[2]=='TRUE'
  if kind=='ref':return frame[x[2]]
  if kind=='unary':
   a=e(x[3],frame);return not a if x[2]=='NOT' else checked(-a,span)
  lhs=e(x[3],frame);op=x[2]
  if op=='AND':return lhs and e(x[4],frame)
  if op=='OR':return lhs or e(x[4],frame)
  return calc(op,lhs,e(x[4],frame),span)
 def work(w,args,entry):
  charge(entry);env=dict(zip([x[0] for x in w['params']],args))
  def branch(nodes):
   inherited=set(env);seq(nodes)
   for v in set(env)-inherited:del env[v]
  def seq(nodes):
   for n in nodes:
    kind,span=n[:2];charge(span)
    if kind=='bind':x=n[4];poll(x[1]);env[n[2]]=e(x,env)
    elif kind=='assign':x=n[3];poll(x[1]);z=e(x,env);poll(span);env[n[2]]=z
    elif kind=='call':
     _,_,target,cap,args=n;values=[]
     for x in args:poll(x[1]);values.append(e(x,env))
     z=work(next(x for x in works if x['name']==target),values,span);poll(span);env[cap]=z
    elif kind=='choose':
     _,_,bs,os,g,y,no=n;poll(bs);poll(bs);poll(g[1]);branch(y if e(g,env) else no)
    elif kind=='loop':
     _,_,g,b=n
     while True:
      charge(span);poll(span);poll(g[1])
      if not e(g,env):break
      branch(b)
    elif kind=='return':poll(span);x=n[2];poll(x[1]);v=e(x,env);poll(span);return v
    else:raise ValueError(kind)
  return seq(w['body'])
 root=next(w for w in works if w['name']=='Parent')
 try:
  poll(ZERO);v=work(root,values,root['span']);poll(root['span']);f.update(value=str(v).lower() if type(v) is bool else str(v),returned=True)
 except Refusal:pass
 return (f,events) if trace else f
def inputs(work,args):
 require(len(work['params'])==len(args),'arity');v=[]
 for (_,t),x in zip(work['params'],args):
  if t=='BOOLEAN':require(x in ('true','false'),'bool');v.append(x=='true')
  else:v.append(int(x))
 return v
