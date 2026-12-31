import re
PAT=re.compile(r'\b(FIELD|APPEND|SPLIT|DECIMAL|OCTETS|HEXTEXT|BYTECOUNT|TAKEBYTES|DROPBYTES|JOINBYTES|BYTEEQUAL|(?:UN)?PACK[IU](?:8|16|32|64)(?:BE|LE)?)\(')
def convert(s):
 pos=0
 while m:=PAT.search(s,pos):
  j=m.end(); d=1; a=j; args=[]; quote=None
  while j<len(s):
   c=s[j]
   if quote:
    if s.startswith(quote,j): j+=len(quote);quote=None;continue
    if c=='\\':j+=2;continue
   elif s.startswith('\\"',j):quote='\\"';j+=2;continue
   elif c=='"':quote='"'
   elif c=='(':d+=1
   elif c==')':
    d-=1
    if d==0: args.append(s[a:j]);break
   elif c==',' and d==1:args.append(s[a:j]);a=j+1
   j+=1
  if d:pos=m.end();continue
  name=m[1]; args=[convert(x.strip()) for x in args]
  arity=2 if name in ('FIELD','APPEND','SPLIT','TAKEBYTES','DROPBYTES','JOINBYTES','BYTEEQUAL') else 1
  # Malformed compact calls deliberately remain rejected.
  if len(args)!=arity or any(not x for x in args):pos=m.end();continue
  def g(x):return '('+x+')'
  x=g(args[0]); y=g(args[1]) if arity==2 else ''
  table={'FIELD':f'ENSHRINE {x} WITH {y}','APPEND':f'AUGMENT {x} WITH {y}','SPLIT':f'SUNDER {x} AT {y}','DECIMAL':f'MANIFEST {x} AS DECIMAL TO YIELD FRACTION','OCTETS':f'MANIFEST {x} AS HEX TO YIELD BYTES','HEXTEXT':f'INSCRIBE {x} AS HEX','BYTECOUNT':f'COUNT OCTETS IN {x}','TAKEBYTES':f'DRAW FROM {x} FIRST {y} OCTETS','DROPBYTES':f'SHED FROM {x} FIRST {y} OCTETS','JOINBYTES':f'CONJOIN {x} WITH {y}','BYTEEQUAL':f'MATCH OCTETS {x} WITH {y}'}
  if name in table: z=table[name]
  else:
   mm=re.fullmatch(r'(UN)?PACK([IU])(8|16|32|64)(BE|LE)?',name)
   sign='SIGNED' if mm[2]=='I' else 'UNSIGNED'; en={'BE':' BIG ENDIAN','LE':' LITTLE ENDIAN',None:''}[mm[4]]
   z=('MANIFEST' if mm[1] else 'INSCRIBE')+f' {x} AS {sign} {mm[3]} BIT{en}'+(' TO YIELD INTEGER' if mm[1] else '')
  z=g(z)
  # Resume after replacement (nested already done).
  s=s[:m.start()]+z+s[j+1:];pos=m.start()+len(z)
 return s
if __name__=='__main__':
 import pathlib,sys
 for arg in sys.argv[1:]:
  p=pathlib.Path(arg);p.write_text(convert(p.read_text()))
