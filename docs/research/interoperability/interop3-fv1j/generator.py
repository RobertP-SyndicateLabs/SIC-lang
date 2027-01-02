"""Emit ordinary typed Python/Go source; numeric control/stack only at generation."""
from pathlib import Path
import json
from semantics import verify,sptext,require
HERE=Path(__file__).resolve().parent
FUNS={15:'add',16:'sub',17:'mul',28:'div',29:'rem'};CMPS={18:'==',19:'!=',20:'<',21:'<=',22:'>',23:'>='}
def emit_source(cert,lang):
 require(lang in ('py','go') and verify(cert),'unadmitted input')
 py=lang=='py';b=cert['bundle'];byid={w['ID']:w for w in b['Works']};root=byid[b['Root']]
 out=[(HERE/('runtime.py.in' if py else 'runtime.go.in')).read_text()]
 dtype=lambda t:'bool' if t=='BOOLEAN' else '*big.Int'
 roottypes=root['Types'][:root['Parameters']]
 out.append(('ROOT=' if py else 'var root=')+sptext(root['Span'])+'\n')
 out.append(('ROOT_TYPES=' if py else 'var rootTypes=[]string{')+(json.dumps(roottypes) if py else ','.join(map(json.dumps,roottypes))+'}')+'\n')
 if py:out.append(f'def invoke_root(s,entry,v):return w{root["ID"]}(s,entry,*v)\n')
 else:
  args=''.join(f',v[{i}].({dtype(t)})' for i,t in enumerate(roottypes));f=f'w{root["ID"]}(s,entry{args})'
  out.append('func invokeRoot(s *state,entry span,v []any) string {return '+('strconv.FormatBool('+f+')' if root['Return']=='BOOLEAN' else f+'.String()')+'}\n')
 for w in b['Works']:
  code=w['Code'];spans=w['Spans'];constants=w['Constants'];types=w['Types'];tempid=0
  def k(i):return code[i]['Kind']
  def A(i):return code[i]['A']
  def B(i):return code[i]['B']
  def sp(i):return sptext(spans[code[i]['Span']])
  def need(i,kind):require(k(i)==kind,('record grammar',i,kind,k(i)))
  def emit(d,s):out.append(' '*d+s+'\n')
  def assign(d,name,value,declare=False):emit(d,name+('=' if py or not declare else ':=')+value)
  def tmp(d,value,t):
   nonlocal tempid
   name='t'+str(tempid);tempid+=1;assign(d,name,value,True);return(name,t)
  def charge(i,d):emit(d,'s.charge('+sp(i)+')')
  def poll(i,d):emit(d,'s.poll('+sp(i)+')')
  def block(d,head):emit(d,head+(':' if py else ' {'))
  def end(d):
   if not py:emit(d,'}')
  def inv(x):return ('not (' if py else '!(')+x+')'
  nargs=w['Parameters'];args=''.join(',v'+str(i)+((' '+dtype(t)) if not py else '') for i,t in enumerate(types[:nargs]))
  if py:out.append(f'def w{w["ID"]}(s,entry{args}):\n')
  else:out.append(f'func w{w["ID"]}(s *state,entry span{args}) {dtype(w["Return"])} {{\n')
  emit(1,'s.charge(entry)')
  if not py:
   for i in range(nargs,len(types)):emit(1,f'var v{i} {dtype(types[i])}; _=v{i}')
  def expression(j,stop,d,hi=None):
   stack=[]
   while (hi is None or j<hi) and k(j) not in stop:
    op=k(j)
    if op==1:charge(j,d)
    elif op==4:
     q=constants[j];stack.append((q if py else 'lit('+json.dumps(q)+')','INTEGER'))
    elif op==5:stack.append(('v'+str(A(j)),types[A(j)]))
    elif op in (36,37):stack.append((('True' if op==37 else 'False') if py else ('true' if op==37 else 'false'),'BOOLEAN'))
    elif op==38:
     x,t=stack.pop();require(t=='BOOLEAN','not type');stack.append(tmp(d,inv(x),'BOOLEAN'))
    elif op==14:
     x,t=stack.pop();require(t=='INTEGER','neg type');stack.append(tmp(d,'s.neg('+x+','+sp(j)+')','INTEGER'))
    elif op in FUNS:
     (y,ty),(x,tx)=stack.pop(),stack.pop();require(ty==tx=='INTEGER','arithmetic type');stack.append(tmp(d,'s.'+FUNS[op]+'('+x+','+y+','+sp(j)+')','INTEGER'))
    elif op in CMPS:
     (y,ty),(x,tx)=stack.pop(),stack.pop();require(tx==ty,'cmp type')
     stack.append(tmp(d,x+CMPS[op]+y if py or tx=='BOOLEAN' else x+'.Cmp('+y+')'+CMPS[op]+'0','BOOLEAN'))
    elif op in (39,40):
     x,t=stack.pop();require(t=='BOOLEAN' and j<B(j),'logical region')
     v,_=tmp(d,x,t);block(d,'if '+(v if op==39 else inv(v)));rhs,st=expression(j+1,set(),d+1,hi=B(j))
     require(st==B(j) and rhs[1]=='BOOLEAN','logical join');assign(d+1,v,rhs[0]);end(d);stack.append((v,'BOOLEAN'));j=B(j);continue
    else:raise ValueError(('expression opcode',op))
    j+=1
   require(len(stack)==1,('expression stack',stack,j));return stack[0],j
  def scope(j,d):
   need(j,10)
   for i in range(A(j),B(j)):assign(d,'v'+str(i),'None' if py else ('false' if types[i]=='BOOLEAN' else 'nil'))
  def seq(j,hi,d):
   while j<hi:
    need(j,1);charge(j,d);n=k(j+1)
    if n==7:
     slot=A(j+1);need(j+2,2);poll(j+2,d);v,i=expression(j+3,{8},d)
     require(A(i)==slot and v[1]==types[slot],'mutation destination');poll(i,d);assign(d,'v'+str(slot),v[0]);j=i+1
    elif n==30:
     anchor=j+1;cap=A(anchor);arity=B(anchor);args=[];i=anchor+1
     for z in range(arity):
      need(i,2);poll(i,d);v,i=expression(i+1,{31},d);require(A(i)==anchor and B(i)==z,'staging');args.append(tmp(d,v[0],v[1]));i+=1
     need(i,32);require(B(i)==i+1,'continuation');target=byid[A(i)];require([x[1] for x in args]==target['Types'][:target['Parameters']],'argument domains')
     val=tmp(d,f'w{target["ID"]}(s,'+sp(i)+''.join(','+v[0] for v in args)+')',target['Return'])
     need(i+1,33);need(i+2,34);need(i+3,35);require(B(i+3)==cap and all(A(z)==anchor for z in (i+1,i+2,i+3)) and cap and types[cap-1]==val[1],'pending')
     poll(i+2,d);assign(d,'v'+str(cap-1),val[0]);j=i+4
    elif n==2:
     poll(j+1,d)
     if k(j+2)==2 and k(j+3)==2:
      poll(j+2,d);poll(j+3,d);g,skip=expression(j+4,{11},d);require(g[1]=='BOOLEAN','condition')
      no=B(skip);need(no-1,12);exitpc=B(no-1);need(exitpc-1,12);require(B(exitpc-1)==exitpc,'branch join')
      block(d,'if '+g[0]);yend=no-1
      if k(yend-1)==10:yend-=1
      seq(skip+1,yend,d+1)
      if yend<no-1:scope(yend,d+1)
      emit(d,'else:' if py else '} else {');nend=exitpc-1
      if k(nend-1)==10:nend-=1
      seq(no,nend,d+1)
      if nend<exitpc-1:scope(nend,d+1)
      end(d);j=exitpc
     else:
      v,i=expression(j+2,{6},d);require(v[1]==types[A(i)],'binding domain');assign(d,'v'+str(A(i)),v[0]);j=i+1
    elif n==1:
     block(d,'while True' if py else 'for');charge(j+1,d+1);need(j+2,2);poll(j+2,d+1);need(j+3,2);poll(j+3,d+1)
     g,skip=expression(j+4,{11},d+1);require(g[1]=='BOOLEAN','loop')
     exitpc=B(skip);need(exitpc-2,10);need(exitpc-1,9);require(B(exitpc-1)==j+1,'back edge')
     block(d+1,'if '+inv(g[0]));emit(d+2,'break');end(d+1)
     seq(skip+1,exitpc-2,d+1);scope(exitpc-2,d+1);end(d);j=exitpc
    elif n==3:
     poll(j+1,d);need(j+2,2);poll(j+2,d);v,i=expression(j+3,{13},d);require(v[1]==w['Return'],'return type');poll(i,d);emit(d,'return '+v[0]);j=i+1
    else:raise ValueError(('statement',j,n))
   require(j==hi,'structured region')
  seq(0,len(code),1);end(0)
 if py:out.append('if __name__=="__main__":main()\n')
 else:out.append('func lit(s string)*big.Int {v,ok:=new(big.Int).SetString(s,10);if !ok{panic("unadmitted literal")};return v}\n')
 return ''.join(out).encode('ascii')
