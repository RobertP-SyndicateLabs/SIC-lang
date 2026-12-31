import pathlib,sys,tempfile,subprocess,itertools
base,old,new=map(pathlib.Path,sys.argv[1:])
with tempfile.TemporaryDirectory() as tmp:
 p=pathlib.Path(tmp)/'fixture.sic'
 results=[0,0,0]
 for n,f,m,d,wrap in itertools.product(['draw','Draw','DRAW','dRaW','shed','Shed','SHED','sHeD'],['first','First','FIRST','fIrSt'],['MERGE','merge','MeRgE'],['FROM','from','FrOm'],[False,True]):
  selector=f'({n})' if wrap else n
  p.write_text(f"""LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Qualification.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
SIGIL {n} BE "a"
SIGIL {f} BE MANIFEST "{{\\"a\\":1}}" AS JSON TO YIELD CODEX
SIGIL second BE MANIFEST "{{}}" AS JSON TO YIELD CODEX
SAY: EXTRACT {selector} {d} {m} {f} WITH second TO YIELD INTEGER
CEASE WORK.
""")
  for i,b in enumerate((base,old,new)):
   q=subprocess.run([b,'run',p],capture_output=True)
   if q.returncode==0 and q.stdout==b'1\n':results[i]+=1
   elif i!=1:raise AssertionError((i,p.read_text(),q.stderr))
 assert results==[576,288,576],results
 print('IX_REPAIR_ADJACENT_COMPATIBILITY',results)
