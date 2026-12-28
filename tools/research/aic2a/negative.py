import pathlib, tempfile, shutil, importlib.util, json, base64, sys
root=pathlib.Path(sys.argv[1]).resolve()
spec=importlib.util.spec_from_file_location('matched',root/'matched.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
src=b'raise RuntimeError("SENTINEL_DO_NOT_ECHO")'
def req(p):
 return json.dumps(dict(schema_version=m.VERSION,language='python',manifest_sha256=m.sha((p/'manifest.json').read_bytes()),source_sha256=m.sha(src),source_b64=base64.b64encode(src).decode())).encode()
with tempfile.TemporaryDirectory() as w:
 p=pathlib.Path(w)
 for f in root.iterdir():
  if f.is_file():shutil.copyfile(f,p/f.name)
 assert m.run(p,req(p))['status']=='static_pass'
 (p/'python-check.py').write_text('raise RuntimeError("must not execute")')
 assert m.run(p,req(p))['status']=='tool_error'
 # A deliberate omitted commitment check would call the modified checker.
 # Marker via trusted host callback, without executing modified checker.
 called=[]
 orig=m.feedback
 m.feedback=lambda *args: called.append(True) or m.response('static_pass')
 assert m.run(p,req(p))['status']=='tool_error' and not called
 m.feedback=orig
 # test malformed native result and diagnostic injection via fault harness.
 orig=m.native;m.native=lambda *args:(0,b'{"status":"static_refusal","category":"SENTINEL_DO_NOT_ECHO"}',b'')
 assert m.feedback(root,'python',src)==m.response('tool_error')
 m.native=lambda *args:(0,b'{"status":"static_pass"}',b'SENTINEL_DO_NOT_ECHO')
 assert m.feedback(root,'python',src)==m.response('tool_error')
 m.native=orig
 print('NEGATIVES_PASS changed checker hash, blocked dispatch, unknown native diagnostic, stderr injection')
