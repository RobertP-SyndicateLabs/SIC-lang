import base64,hashlib,json,pathlib,subprocess,sys,os,collections,importlib.util
root=pathlib.Path(sys.argv[1]).resolve()
out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
spec=importlib.util.spec_from_file_location('matched',root/'matched.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
manifest=(root/'manifest.json').read_bytes()
def envelope(l,s):return json.dumps(dict(schema_version=m.VERSION,language=l,manifest_sha256=m.sha(manifest),source_sha256=m.sha(s),source_b64=base64.b64encode(s).decode())).encode()
def invoke(l,s,raw=None):
    p=subprocess.run([sys.executable,str(root/'matched.py'),'check'],input=envelope(l,s) if raw is None else raw,capture_output=True,timeout=15)
    r=json.loads(p.stdout); assert not p.stderr and p.returncode==m.STATUS[r['status']] and len(p.stdout)<=512
    assert b'SENTINEL_DO_NOT_ECHO' not in p.stdout and b'/workspace/' not in p.stdout
    return r
cases=[]
def add(l,label,s,expect):cases.append((l,label,s.encode() if isinstance(s,str) else s,expect))
first=pathlib.Path(sys.argv[3]).read_bytes()
for i in range(32):
    add('python',f'valid-{i}',f'def f(x):\n return x+{i}\n','static_pass')
    add('go',f'valid-{i}',f'package p\nfunc F(x int) int {{return x+{i}}}\n','static_pass')
    # Vary independently supplied arithmetic literal, canonical source known.
    add('sic',f'valid-{i}',first.replace(b'120',str(1000+i).encode(),1),'static_pass')
for i in range(16):
    add('python',f'bad-{i}',f'def SENTINEL_DO_NOT_ECHO{i}(:\n pass','static_refusal')
    add('go',f'bad-{i}',f'package p; func F() int {{return SENTINEL_DO_NOT_ECHO{i}}}','static_refusal')
    add('sic',f'bad-{i}',first.replace(b'BESTOW',f'SENTINEL_DO_NOT_ECHO{i}'.encode(),1),'static_refusal')
for l,s in [('python','raise RuntimeError("SENTINEL_DO_NOT_ECHO")'),('go','package p; func init(){panic("SENTINEL_DO_NOT_ECHO")}'),('sic',first)]:
    add(l,'runtime-not-run',s,'static_pass')
add('python','import','import os','unsupported_request');add('go','import','package p; import "os"; var _ = os.Exit','unsupported_request')
add('go','directive','package p\n//go:generate SENTINEL_DO_NOT_ECHO\n','unsupported_request')
add('python','attempt-execution','open("/tmp/SENTINEL_DO_NOT_ECHO","w").write("bad")','static_pass')
add('go','attempt-execution','package p; func init(){panic("SENTINEL_DO_NOT_ECHO")}','static_pass')
add('python','runtime-name','x = SENTINEL_DO_NOT_ECHO','static_pass')
add('python','compile-semantic','return 1','static_refusal')
add('go','parse','package p; func F(','static_refusal')
for l,s in [('python',b'#'),('go',b'package p\n//'),('sic',first+b'\n')]:
    if l!='sic':add(l,'exact-limit',s+b' '*(m.MAX-len(s)),'static_pass')
    add(l,'over-limit',b' '*(m.MAX+1),'resource_limit')
    add(l,'non-ascii',b'\xc3\xa9','unsupported_request')
rows=[]
for l,label,s,expected in cases:
    r=invoke(l,s);assert r['status']==expected,(l,label,r,expected)
    if expected in ('static_pass','static_refusal','unsupported_request') and s.isascii():
        rc,b,e=m.native(root,l,s);assert not e,(l,label,e)
        d=json.loads(b)
        status={'check_passed':'static_pass','check_refused':'static_refusal'}.get(d['status'],d['status'])
        assert status==r['status'],(l,label,status,r)
    rows.append(dict(language=l,case=label,source_sha256=m.sha(s),expected=expected,response=r))
for l in ('sic','python','go'):
    s=b'x'
    d=json.loads(envelope(l,s))
    controls=[('duplicate',envelope(l,s)[:-1]+b',"language":"go"}','request_error'),('extra',json.dumps(dict(d,path='/etc/passwd')).encode(),'request_error'),('stale',json.dumps(dict(d,manifest_sha256='0'*64)).encode(),'request_error'),('wronghash',json.dumps(dict(d,source_sha256='0'*64)).encode(),'request_error'),('invalid64',json.dumps(dict(d,source_b64='eA')).encode(),'request_error'),('trailing',envelope(l,s)+b'{}','request_error'),('version',json.dumps(dict(d,schema_version='old')).encode(),'unsupported_request'),('request-ceiling',b' '*(m.REQ+1),'resource_limit')]
    for label,raw,expected in controls:
        r=invoke(l,s,raw);assert r['status']==expected,(l,label,r)
        rows.append(dict(language=l,case=label,expected=expected,response=r))
# trusted host probes (not submitted programs) executed under same process caps
assert m.limited(['/usr/bin/sleep','2'],b'',timeout=.05)[0]=='resource_limit'
assert m.limited(['/usr/bin/yes'],b'')[0]=='resource_limit'
assert m.limited(['/does-not-exist'],b'')[0]=='tool_error'
# same namespace shape, trusted Python probe: test actual restricted filesystem and network namespace
cmd=m.sandbox(root,'python')[:-1]+['-c','import os,socket,json; print(json.dumps({"home":os.path.exists("/home/agent"),"workspace":os.path.exists("/workspace"),"route_count":max(0,len(open("/proc/net/route").read().splitlines())-1),"cores":len(os.sched_getaffinity(0)),"tmp":os.listdir("/tmp"),"netns":os.readlink("/proc/self/ns/net")}))']
rc,b,e=m.limited(cmd,b'');assert rc==0 and not e,(rc,b,e)
probe=json.loads(b);assert probe.pop("netns")!=os.readlink("/proc/self/ns/net");assert probe==dict(home=False,workspace=False,route_count=0,cores=1,tmp=[]),probe
(out/'probe.json').write_text(json.dumps(probe,sort_keys=True)+'\n')
(out/'rows.jsonl').write_text(''.join(json.dumps(r,sort_keys=True,separators=(',',':'))+'\n' for r in rows))
print('QUALIFIED',len(rows),dict(collections.Counter((r['response']['status']) for r in rows)))
print('RESOURCE_AND_ISOLATION_PROBES_PASS',probe)
