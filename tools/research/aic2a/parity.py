"""Independent CLI and CPython compile parity for public synthetic cases."""
import base64,hashlib,json,pathlib,subprocess,sys,tempfile,collections,warnings
warnings.simplefilter('ignore')
root=pathlib.Path(sys.argv[1]).resolve(); cli=pathlib.Path(sys.argv[2]).resolve();first=pathlib.Path(sys.argv[3]).read_bytes()
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for lang in ('sic','python'):
 for i in range(32):
  for bad in (False,True):
   if lang=='sic':
    src=first.replace(b'120',str(1000+i).encode(),1) if not bad else first.replace(b'BESTOW',('BAD_'+str(i)).encode(),1)
    with tempfile.TemporaryDirectory() as d:
     p=pathlib.Path(d)/'synthetic.sic';p.write_bytes(src)
     r=subprocess.run([str(cli),'analyze','--canonical',str(p)],capture_output=True)
     expected='static_pass' if r.returncode==0 else 'static_refusal'
     assert r.returncode in (0,1),(r.returncode,r.stdout)
   else:
    src=(f'def f(x):\n return x+{i}\n' if not bad else f'def f{i}(:\n pass').encode()
    try:compile(src,'source','exec',dont_inherit=True,optimize=0);expected='static_pass'
    except SyntaxError:expected='static_refusal'
   req=json.dumps(dict(schema_version='sic-aic-matched/1',language=lang,manifest_sha256=sha((root/'manifest.json').read_bytes()),source_sha256=sha(src),source_b64=base64.b64encode(src).decode())).encode()
   r=subprocess.run([sys.executable,str(root/'matched.py'),'check'],input=req,capture_output=True)
   actual=json.loads(r.stdout)['status'];assert expected==actual,(lang,i,bad,expected,actual)
   rows.append(dict(language=lang,index=i,negative=bad,sha256=sha(src),expected=expected,actual=actual))
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
