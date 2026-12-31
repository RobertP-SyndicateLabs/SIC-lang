import sys,pathlib,subprocess,tempfile
frozen,candidate=sys.argv[1:]
head='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL AliasCheck.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Probe WITH SIGIL data AS BYTES:\n'
tail='\nCEASE WORK.\nWORK MAIN:\nCEASE WORK.\n'
forms=['FIELD("x",1)','APPEND(SPLIT("a|b","|"),"c")','SPLIT("a|b","|")','DECIMAL("1.25")','OCTETS("00")','HEXTEXT(data)','BYTECOUNT(data)','TAKEBYTES(data,1)','DROPBYTES(data,1)','JOINBYTES(data,data)','BYTEEQUAL(data,data)']
for sign in 'IU':
 for width in [8,16,32,64]:
  for en in ([''] if width==8 else ['BE','LE']):
   forms += [f'PACK{sign}{width}{en}(7)',f'UNPACK{sign}{width}{en}(data)']
assert len(forms)==39
with tempfile.TemporaryDirectory() as d:
 p=pathlib.Path(d)/'alias.sic'
 for x in forms:
  p.write_text(head+'SIGIL result BE '+x+tail)
  a=subprocess.run([frozen,'analyze','--canonical',p],capture_output=True)
  b=subprocess.run([candidate,'analyze','--canonical',p],capture_output=True)
  assert a.returncode==0 and b.returncode==1 and not b.stdout,(x,a,b)
print('IX_FROZEN_VALID_COMPACT_ALIASES_REFUSED',len(forms))
