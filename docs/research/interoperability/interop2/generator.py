"""Emit ordinary Python/Go statements from independently admitted numeric
records. Numeric decoding and expression stack exist only at generation."""
from pathlib import Path
from semantics import verify,sptext
HERE=Path(__file__).resolve().parent
FUNS={15:'add',16:'sub',17:'mul',28:'div',29:'rem'}
CMPS={20:'<',22:'>'}
def emit_source(cert,lang):
 if lang not in ('py','go') or not verify(cert):raise ValueError('unadmitted artifact input')
 py=lang=='py';b=cert['bundle'];out=[(HERE/('runtime.py.in' if py else 'runtime.go.in')).read_text()]
 out.append(('ROOT=' if py else 'var root=')+sptext(b['Works'][0]['Span'])+'\n')
 for w in reversed(b['Works']):
  code=w['Code'];spans=w['Spans'];constants=w['Constants'];tempid=0
  def k(i):return code[i]['Kind']
  def A(i):return code[i]['A']
  def B(i):return code[i]['B']
  def sp(i):return sptext(spans[code[i]['Span']])
  def need(i,kind):
   if k(i)!=kind:raise ValueError(('record grammar',i,kind,k(i)))
  def emit(depth,s):out.append(' '*depth+s+'\n')
  def assign(depth,name,value,declare=False):emit(depth,name+('=' if py or not declare else ':=')+value)
  def tmp(depth,value):
   nonlocal tempid
   t='t'+str(tempid);tempid+=1;assign(depth,t,value,True);return t
  def charge(i,d):emit(d,'s.charge('+sp(i)+')')
  def poll(i,d):emit(d,'s.poll('+sp(i)+')')
  def block(d,head):emit(d,head+(':' if py else ' {'))
  def end(d):
   if not py:emit(d,'}')
  args=','.join('v'+str(i) for i in range(w['Parameters']))
  if py:out.append('def '+w['Name'].lower()+'(s,entry,'+args+'):\n')
  else:out.append('func '+w['Name'].lower()+'(s *state,entry span,'+args+' *big.Int)*big.Int {\n')
  emit(1,'s.charge(entry)')
  def expr(j,stop,d):
   stack=[]
   while k(j) not in stop:
    op=k(j)
    if op==1:charge(j,d)
    elif op==4:stack.append(constants[j] if py else 'big.NewInt('+constants[j]+')')
    elif op==5:stack.append('v'+str(A(j)))
    elif op in FUNS:
     y,x=stack.pop(),stack.pop();stack.append(tmp(d,'s.'+FUNS[op]+'('+x+','+y+','+sp(j)+')'))
    elif op in CMPS:
     y,x=stack.pop(),stack.pop()
     stack.append(x+CMPS[op]+y if py else x+'.Cmp('+y+')'+CMPS[op]+'0')
    else:raise ValueError(('expr opcode',op))
    j+=1
   if len(stack)!=1:raise ValueError('expression stack')
   return stack[0],j
  def scope(j,d):
   need(j,10)
   if py:
    for v in range(A(j),B(j)):emit(d,'v'+str(v)+'=None')
  def seq(j,hi,d):
   while j<hi:
    need(j,1);charge(j,d);n=k(j+1)
    if n==7: # mutation
     slot=A(j+1);need(j+2,2);poll(j+2,d)
     v,endp=expr(j+3,{8},d)
     if A(endp)!=slot:raise ValueError('mutation target')
     poll(endp,d);assign(d,'v'+str(slot),v);j=endp+1
    elif n==30: # staged calls; each freeze precedes next evaluation
     anchor=j+1;cap=A(anchor);arity=B(anchor);args=[];i=anchor+1
     for z in range(arity):
      need(i,2);poll(i,d);v,i=expr(i+1,{31},d)
      if A(i)!=anchor or B(i)!=z:raise ValueError('staging')
      args.append(v);i+=1
     need(i,32)
     if B(i)!=i+1:raise ValueError('continuation')
     target=next(x['Name'].lower() for x in b['Works'] if x['ID']==A(i))
     value=tmp(d,target+'(s,'+sp(i)+','+','.join(args)+')')
     need(i+1,33);need(i+2,34);need(i+3,35)
     if B(i+3)!=cap or any(A(z)!=anchor for z in (i+1,i+2,i+3)):raise ValueError('pending state')
     poll(i+2,d);assign(d,'v'+str(cap-1),value,True);j=i+4
    elif n==2: # two-way conditional
     poll(j+1,d);need(j+2,2);poll(j+2,d);need(j+3,2);poll(j+3,d)
     guard,skip=expr(j+4,{11},d);no=B(skip);need(no-1,12);exitpc=B(no-1);need(exitpc-1,12)
     if B(exitpc-1)!=exitpc:raise ValueError('branch join')
     block(d,'if '+guard)
     yend=no-1
     if k(yend-1)==10:yend-=1
     seq(skip+1,yend,d+1)
     if yend<no-1:scope(yend,d+1)
     emit(d,'else:' if py else '} else {')
     nend=exitpc-1
     if k(nend-1)==10:nend-=1
     seq(no,nend,d+1)
     if nend<exitpc-1:scope(nend,d+1)
     end(d);j=exitpc
    elif n==1: # loop: back edge targets charged guard, not entry
     block(d,'while True' if py else 'for')
     charge(j+1,d+1);need(j+2,2);poll(j+2,d+1);need(j+3,2);poll(j+3,d+1)
     g,skip=expr(j+4,{11},d+1);exitpc=B(skip);need(exitpc-2,10);need(exitpc-1,9)
     if B(exitpc-1)!=j+1:raise ValueError('loop back edge')
     block(d+1,'if '+('not ('+g+')' if py else '!('+g+')'))
     emit(d+2,'break');end(d+1)
     seq(skip+1,exitpc-2,d+1);scope(exitpc-2,d+1);end(d);j=exitpc
    elif n==3: # final return, publication check after expression
     poll(j+1,d);need(j+2,2);poll(j+2,d);v,i=expr(j+3,{13},d)
     poll(i,d);emit(d,'return '+v);j=i+1
    else:raise ValueError(('statement',j,n))
   if j!=hi:raise ValueError('structured region')
  seq(0,len(code),1)
  end(0)
 if py:out.append('if __name__=="__main__":main()\n')
 return ''.join(out).encode('ascii')
