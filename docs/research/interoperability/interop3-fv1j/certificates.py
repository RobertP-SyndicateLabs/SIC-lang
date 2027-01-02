"""Project actual v4 Boolean initializer records to FV.1j normalized code.
Source side independently projects parsed expression; integer comparisons
and typed references are abstracted primitive computations, not proved.
"""
from semantics import parse,verify,ast,sp6,require
from pathlib import Path
import sys
def sp(s):return '(SIC.FV1f.span '+' '.join(map(str,sp6(s)))+')'
def bv(b):return 'true' if b else 'false'
def sid(s):return str(s['Start']['Offset'])
def src(e):
 k,s=e[:2];p=sp(s)
 if k=='bool':return f'(.constant {p} {bv(e[2]=="TRUE")})'
 if k=='unary' and e[2]=='NOT':return f'(.negate {p} {src(e[3])})'
 if k=='binary' and e[2] in ('AND','OR'):return f'(.{"both" if e[2]=="AND" else "either"} {p} {src(e[3])} {src(e[4])})'
 return f'(.atom {p} {sid(s)})'
def tick(s,v):return f'(.tick {sp(s)} {v})'
def physical(w):
 code=w['Code'];spans=w['Spans'];types=w['Types'];require(code[0]['Kind']==1 and code[1]['Kind']==2,'first initializer')
 end=next(i for i,c in enumerate(code) if c['Kind']==6)
 def region(a,b):
  stack=[];i=a
  def symbol(t,v):stack.append((t,v))
  while i<b:
   r=code[i];k=r['Kind'];s=spans[r['Span']]
   if k==1:pass # exact source/charge record equality verified before normalization
   elif k==4:symbol('INTEGER',None)
   elif k==5:
    t=types[r['A']];symbol(t,tick(s,f'(.atom {sid(s)})') if t=='BOOLEAN' else None)
   elif k in (36,37):symbol('BOOLEAN',tick(s,f'(.literal {bv(k==37)})'))
   elif k==14:
    x=stack.pop();require(x[0]=='INTEGER');symbol('INTEGER',None)
   elif k in (15,16,17,28,29):
    x,y=stack.pop(),stack.pop();require(x[0]==y[0]=='INTEGER');symbol('INTEGER',None)
   elif 18<=k<=23:
    x,y=stack.pop(),stack.pop();require(x[0]==y[0]);symbol('BOOLEAN',tick(s,f'(.atom {sid(s)})'))
   elif k==38:
    t,v=stack.pop();require(t=='BOOLEAN');symbol(t,tick(s,f'(.negate {v})'))
   elif k in (39,40):
    t,l=stack.pop();require(t=='BOOLEAN' and i<r['B']<=b)
    t,v=region(i+1,r['B']);require(t=='BOOLEAN')
    yes,no=(v,'(.literal false)') if k==39 else ('(.literal true)',v)
    symbol(t,tick(s,f'(.choose {l} {yes} {no})'));i=r['B'];continue
   else:raise ValueError(('not expression',k))
   i+=1
  require(len(stack)==1,'typed stack');return stack.pop()
 t,v=region(2,end);require(t=='BOOLEAN' and types[code[end]['A']]=='BOOLEAN','initializer domain')
 return v
def main(inp,out):
 lines=['import FV1j','open SIC.FV1j'];ids=[]
 for line in Path(inp).open('rb'):
  c=parse(line);require(verify(c),'physical admission');works=ast(c['source'])
  for w in c['bundle']['Works']:
   a=works[w['ID']]['body'][0];require(a[0]=='bind' and a[3] in (None,'BOOLEAN'),'source first init')
   i=f'cert{c["id"]}_{w["ID"]}';ids.append(i)
   lines.append(f'theorem {i} : compile {src(a[4])} = {physical(w)} := by decide')
 lines.extend('#print axioms '+i for i in ids)
 Path(out).write_text('\n'.join(lines)+'\n')
 print('FV1J_CERTIFICATES',len(ids))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
