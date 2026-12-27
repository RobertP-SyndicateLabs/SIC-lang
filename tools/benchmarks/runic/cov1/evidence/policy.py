import json,pathlib,subprocess,sys,tempfile
w=pathlib.Path(sys.argv[1]).resolve()
rows=json.loads(pathlib.Path(sys.argv[2]).read_text())
assert [f["Limit"] for f in rows]==[0,17,128,256,511,512]
with tempfile.TemporaryDirectory() as d:
 for f in rows:
  p=pathlib.Path(d)/f'{f["Limit"]}.sic';p.write_text(f["Source"])
  observed=[]
  for lane in ("baseline","candidate"):
   ans=subprocess.run([str(w/f"{lane}-cli"),"run",str(p)],stdin=subprocess.DEVNULL,capture_output=True,timeout=40)
   ok=f["Status"]=="ok"
   assert ans.stdout==f["Output"].encode()
   assert (ans.returncode==0 and not ans.stderr) if ok else (ans.returncode==1 and b"C1-R008" in ans.stderr and f["Status"].encode() in ans.stderr)
   observed.append((ans.returncode,ans.stdout,ans.stderr))
  assert observed[0]==observed[1]
  print("COV1_POLICY_PARITY",f["Limit"],f["Status"])
