import base64,hashlib,json,pathlib,subprocess,sys
p=pathlib.Path(__file__).resolve().parent
base_exe, candidate_exe, root = map(lambda a:pathlib.Path(a).resolve(),sys.argv[1:])
root.mkdir(parents=True,exist_ok=True)
expected=json.loads((p/'expected-cli-matrix.json').read_text())
rows=[]
for r in expected:
    if r['binary']=='vi-before':continue
    exe=base_exe if r['binary']=='vii-before' else candidate_exe
    o=subprocess.run([str(exe),'run',r['case']],cwd=p/'specimens',capture_output=True,text=True,timeout=15)
    actual=dict(case=r['case'],binary=r['binary'],status=o.returncode,stdout=o.stdout,stderr=o.stderr)
    assert actual==r,(actual,r)
    rows.append(actual)
for binary in ('sic','compat-sic'):
    for args in [('run','all_routes.sic'),('runic','all_routes.sic','Combine','7','2','3'),('runic-nested','all_routes.sic','Combine','7','2','3')]:
        o=subprocess.run([str(base_exe if binary=='sic' else candidate_exe),*args],cwd=p/'specimens',capture_output=True,text=True,timeout=15)
        assert (o.returncode,o.stdout,o.stderr)==(0,'13\n',''),(binary,args,o)
        rows.append(dict(case='all_routes.sic',binary=binary,argv=list(args),status=o.returncode,stdout=o.stdout,stderr=o.stderr))
print('CONTEXTUAL_CLI_REPLAY_PASS',len(rows))
(root/'compat-cli-matrix.json').write_text(json.dumps(rows,indent=2)+'\n')
old=json.loads((p/'expected-aic-contextual.json').read_text())
exe=candidate_exe
caps=subprocess.check_output([str(exe),'aic','capabilities'])
m=json.loads(caps);sha=lambda b:hashlib.sha256(b).hexdigest()
out=[]
for r in old:
    src=(p/'specimens'/r['case']).read_bytes()
    req=dict(schema_version=m['schema_version'],operation='check',baseline_commit=m['baseline_commit'],baseline_tree=m['baseline_tree'],manifest_sha256=sha(caps),source_sha256=sha(src),source_b64=base64.b64encode(src).decode())
    result=subprocess.run([str(exe),'aic','check'],input=json.dumps(req).encode(),capture_output=True,timeout=30)
    response=json.loads(result.stdout)
    assert not result.stderr
    actual=dict(case=r['case'],status=result.returncode,response=response)
    out.append(actual)
    # The previous independent canonical-matched rows are replayed exactly except binding.
    def norm(v):
        v=dict(v);v['response']={k:x for k,x in v['response'].items() if k not in ('baseline_commit','baseline_tree','manifest_sha256')};return v
    assert norm(actual)==norm(r),(r,actual)
(root/'compat-aic-contextual.json').write_text(json.dumps(out,indent=2)+'\n')
print('CONTEXTUAL_AIC_REPLAY_PASS',len(out))
