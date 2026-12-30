"""Separate source-directed exact-byte artifact acceptance. Does not import
the numeric emitter or inspect actual numeric operations/jump destinations.
Its source interpretation and language templates are trusted components."""
from pathlib import Path
from semantics import verify,ast,sptext
HERE=Path(__file__).resolve().parent
FUNS={'+':'add','-':'sub','*':'mul','/':'div','%':'rem'}
def source_artifact(src,lang):
 py=lang=='py';works=ast(src)
 buf=[(HERE/('runtime.py.in' if py else 'runtime.go.in')).read_text(),('ROOT=' if py else 'var root=')+sptext(works[0]['span'])+'\n']
 for w in reversed(works):
  temp=0;nextslot=len(w['params'])
  params=','.join('v'+str(i) for i in range(nextslot));fname=w['name'].lower()
  buf.append('def '+fname+'(s,entry,'+params+'):\n' if py else 'func '+fname+'(s *state,entry span,'+params+' *big.Int)*big.Int {\n')
  def emit(level,line):buf.append(' '*level+line+'\n')
  def bind(level,slot,rhs,declare=False):emit(level,slot+('=' if py or not declare else ':=')+rhs)
  def ch(level,span):emit(level,'s.charge('+sptext(span)+')')
  def poll(level,span):emit(level,'s.poll('+sptext(span)+')')
  def fresh(level,rhs):
   nonlocal temp
   name='t'+str(temp);temp+=1;bind(level,name,rhs,True);return name
  def header(level,line):emit(level,line+(':' if py else ' {'))
  def end(level):
   if not py:emit(level,'}')
  def e(level,x,env):
   kind,span=x[:2];ch(level,span)
   if kind=='ref':return env[x[2]]
   if kind=='lit':return x[2] if py else 'big.NewInt('+x[2]+')'
   op=x[2];l=e(level,x[3],env);r=e(level,x[4],env)
   if op in FUNS:return fresh(level,'s.'+FUNS[op]+'('+l+','+r+','+sptext(span)+')')
   return l+op+r if py else l+'.Cmp('+r+')'+op+'0'
  def clear(level,old):
   if py:
    for i in range(old,nextslot):bind(level,'v'+str(i),'None')
  def seq(level,body,env):
   nonlocal nextslot
   for node in body:
    kind,span=node[:2];ch(level,span)
    if kind=='assign':
     x=node[3];poll(level,x[1]);rhs=e(level,x,env);poll(level,span)
     bind(level,env[node[2]],rhs)
    elif kind=='return':
     poll(level,span);x=node[2];poll(level,x[1]);v=e(level,x,env);poll(level,span);emit(level,'return '+v)
    elif kind=='call':
     _,_,target,cap,args=node;vs=[]
     for x in args:poll(level,x[1]);vs.append(e(level,x,env))
     v=fresh(level,target.lower()+'(s,'+sptext(span)+','+','.join(vs)+')')
     poll(level,span);name='v'+str(nextslot);nextslot+=1;env[cap]=name;bind(level,name,v,True)
    elif kind=='choose':
     _,_,branch,otherwise,guard,yes,no=node
     poll(level,branch);poll(level,branch);poll(level,guard[1])
     cond=e(level,guard,env);header(level,'if '+cond)
     first=nextslot;seq(level+1,yes,dict(env));clear(level+1,first)
     emit(level,'else:' if py else '} else {')
     first=nextslot;seq(level+1,no,dict(env));clear(level+1,first);end(level)
    elif kind=='loop':
     _,_,guard,body=node
     header(level,'while True' if py else 'for');ch(level+1,span);poll(level+1,span);poll(level+1,guard[1])
     cond=e(level+1,guard,env)
     header(level+1,'if '+('not ('+cond+')' if py else '!('+cond+')'))
     emit(level+2,'break');end(level+1)
     first=nextslot;seq(level+1,body,dict(env));clear(level+1,first);end(level)
    else:raise ValueError(kind)
  emit(1,'s.charge(entry)');seq(1,w['body'],{p:'v'+str(i) for i,p in enumerate(w['params'])});end(0)
 if py:buf.append('if __name__=="__main__":main()\n')
 return ''.join(buf).encode('ascii')
def check(c,data,lang):
 return lang in ('py','go') and verify(c) and data==source_artifact(c['source'],lang)
