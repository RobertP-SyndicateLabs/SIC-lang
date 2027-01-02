"""Deterministic generated DAG/typed source corpus, not an admission list."""
import sys,json,random
sys.set_int_max_str_digits(0)
HEAD='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL COVCalls.\nMODE CHANT.\nPROFILE CIVIL.\n'
TAIL='WORK MAIN:\nCEASE WORK.\n'
M=(1<<65536)-1
def work(name,params,ret,body):
 return f'WORK {name}'+(' WITH '+', '.join(f'SIGIL {n} AS {t}' for n,t in params) if params else '')+f' MUST YIELD {ret}:\n'+'\n'.join(body)+'\nCEASE WORK.\n'
def specs():
 rng=random.Random(137031)
 for i in range(32):
  n=1+i%5
  names=['Parent']+[f'Child{chr(65+j)}' for j in range(n-1)]
  params=[[('gate','BOOLEAN'),('x','INTEGER'),('d','INTEGER')]]
  returns=['BOOLEAN' if i%2 else 'INTEGER']
  for j in range(1,n):
   params.append([[('flag','BOOLEAN'),('z','INTEGER')],[('z','INTEGER'),('flag','BOOLEAN'),('q','INTEGER')],[('flag','BOOLEAN')],[('z','INTEGER')]][(j+i)%4])
   returns.append('BOOLEAN' if (i+j)%3 else 'INTEGER')
  bodies=[]
  for j,(name,ps,ret) in enumerate(zip(names,params,returns)):
   b=[x for x,t in ps if t=='BOOLEAN'];ints=[x for x,t in ps if t=='INTEGER']
   flag=b[0] if b else 'TRUE';x=ints[0] if ints else '1';d=ints[1] if len(ints)>1 else str(1+j)
   opts=[f'{flag} AND ({d} != 0 AND {x} / {d} > 0)',f'{flag} OR ({x} % {d} < 0)',f'NOT ({flag} EQUALS TRUE)',f'({x} < {d}) OR NOT {flag}']
   body=[f'SIGIL active AS BOOLEAN BE {opts[(i+j)%len(opts)]}',f'SIGIL acc AS INTEGER BE {x}']
   if j+1<n:
    for k in [j+1]+([j+2] if j+2<n and (i+j)%2==0 else []):
     args=[]
     for pname,typ in params[k]:
      if typ=='BOOLEAN':args.append('SIGIL active')
      else:args.append('SIGIL acc' if not args or args[0]!='SIGIL acc' else '2')
     c='res'+chr(65+k)
     body += [f'SUMMON WORK {names[k]} WITH '+', '.join(args)+f' TO YIELD SIGIL {c}']
     body += [f'active BECOMES {c} AND active' if returns[k]=='BOOLEAN' else f'acc BECOMES {c}']
   if (i+j)%4==1:
    body += ['SIGIL count BE 2','REPEAT WHILE active AND count > 0:','DISCERN active:','SIGIL inner BE acc + count','acc BECOMES inner','OTHERWISE:','acc BECOMES acc - 1','CEASE DISCERN','count BECOMES count - 1','CEASE REPEAT']
   elif (i+j)%4==2:
    body += ['DISCERN active:','SIGIL delta BE 2','acc BECOMES acc * delta','OTHERWISE:','SIGIL other BE 3','acc BECOMES acc + other','CEASE DISCERN']
   elif (i+j)%4==3:body += ['active BECOMES NOT active','acc BECOMES -acc']
   else:body += ['acc BECOMES acc + 1']
   bodies.append(work(name,ps,ret,body+['BESTOW '+('active OR (acc EQUALS 0)' if ret=='BOOLEAN' else 'acc')]))
  rng.shuffle(bodies)
  inputs=[[str(b).lower(),str(x),str(d)] for b,x,d in [(False,-6,0),(True,6,0),(False,-7,3),(True,7,-3),(True,6,2),(False,0,-1)]]
  inputs.extend([['true',str(M),'1'],['false',str(-M),'1']])
  yield dict(id=i,source=HEAD+''.join(bodies)+TAIL,inputs=inputs,grid=[4] if i%8==0 else [])
if __name__=='__main__':
 for s in specs():print(json.dumps(s,separators=(',',':')))
