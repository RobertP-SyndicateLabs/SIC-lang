#!/usr/bin/env python3
"""Independent oracle + real process controls. NOT an application dependency."""
import collections, hashlib, json, pathlib, signal, subprocess, sys, tempfile, time
exe, manuscript, sample, path = map(pathlib.Path,sys.argv[1:])
exe,manuscript,sample,path=map(lambda p:p.resolve(),(exe,manuscript,sample,path))
raw=path.read_bytes()
assert hashlib.sha256(raw).hexdigest()=="2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8"
lines=raw.splitlines(keepends=True)
assert len(lines)==32276 and all(x.endswith(b'\n') for x in lines)
def pairs(p):
    d={}
    for k,v in p:
        assert k not in d
        d[k]=v
    return d
def strict(s):
    return json.loads(s,object_pairs_hook=pairs,parse_constant=lambda _: (_ for _ in ()).throw(ValueError()))
def shape(d,fields):
    assert type(d) is dict and d.keys()==fields.keys()
    assert all(type(d[k]) is t for k,t in fields.items())
def outcome(o):
    shape(o,dict(value=str,code=str,cause=str,source=str,output=str,span=dict,steps=int,polls=int,calls=int,returned=bool))
    shape(o['span'],dict(Start=dict,End=dict))
    for p in o['span'].values():shape(p,dict(Offset=int,Line=int,Column=int))
    assert o['output']==''
    if o['returned']:
        assert o['code']==o['cause']==o['source']=='' and o['value']!=''
        return 'success'
    assert o['value']==''
    key=(o['code'],o['cause'],o['source'])
    return {('C1-R001','execution step limit exceeded','cov2-witness.sic'):'budget',
            ('C1-R018','context canceled','cov2-witness.sic'):'source_cancel',
            ('','context canceled',''):'host_cancel',
            ('C1-R010','INTEGER division by zero','cov2-witness.sic'):'zero'}[key]
counts=collections.Counter();groups=collections.OrderedDict()
for line in lines:
    r=strict(line)
    shape(r,dict(label=str,budget=int,cancel_at=int,actual=dict,expected=dict))
    a,b=outcome(r['actual']),outcome(r['expected'])
    assert a==b and r['actual']==r['expected']
    counts[a]+=1
    groups.setdefault(r['label'],[]).append((r['budget'],r['cancel_at']))
assert len(groups)==24
for seq in groups.values():
    height=max(q[0] for q in seq)+1;width=max(q[1] for q in seq)+1
    assert seq==[(a,b) for a in range(height) for b in range(width)]
assert counts==dict(budget=16282,source_cancel=15344,host_cancel=554,success=64,zero=32)
expected=b'EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32\n'
print(json.dumps(dict(control='oracle',rows=len(lines),bytes=len(raw),groups=len(groups),counts=counts),sort_keys=True),flush=True)
def run(name, args, data=None, status=0, expected_out=b'',reason=b''):
    p=subprocess.run([str(exe)]+[str(x) for x in args],input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=180)
    assert p.returncode==status and p.stdout==expected_out and (reason in p.stderr if reason else p.stderr==b''), (name,p.returncode,p.stdout,p.stderr)
    print(json.dumps(dict(control=name,status=p.returncode,stdout=p.stdout.decode(),reason=reason.decode()),sort_keys=True),flush=True)
run('native-file',['stream',manuscript,path],expected_out=expected)
run('native-stdin',['stream',manuscript],raw,expected_out=expected)
run('generic-sum',['stream',sample],b'{"amount":-7}\n{"amount":9007199254740993}\n',expected_out=b'9007199254740986\n')
run('default-main',['run',manuscript],expected_out=b'')
def reject(name,data,reason):
    run(name,['stream',manuscript],data,status=1,reason=reason)
row=lines[0]; second=lines[1]
def mutated(fn,idx=0):
    x=strict(lines[idx]);fn(x);return json.dumps(x,separators=(',',':')).encode()+b'\n'
def both(fn):
    return lambda x:[fn(x[k]) for k in ('actual','expected')]
reject('missing-case',row,b'missing_case')
reject('empty-eof',b'',b'missing_case')
reject('truncated-row',row[:-1],b'missing LF')
reject('duplicate-row',row+row,b'case_key_or_order')
reject('reordered-row',second+row,b'case_key_or_order')
reject('missing-first',second,b'case_key_or_order')
reject('duplicate-decoded-key',row.replace(b'"budget":0',b'"budget":0,"b\\u0075dget":0'),b'invalid or out-of-domain')
reject('typed-boolean-as-integer',mutated(lambda r:r.update(budget=False)),b'member_domain_mismatch')
reject('typed-float-as-integer',mutated(lambda r:r.update(budget=0.0)),b'invalid or out-of-domain')
reject('typed-nested-boolean',mutated(both(lambda r:r['span']['Start'].update(Line=False))),b'member_domain_mismatch')
reject('typed-nested-float',mutated(both(lambda r:r['span']['Start'].update(Line=6.0))),b'invalid or out-of-domain')
reject('unknown-row-member',mutated(lambda r:r.update(other=0)),b'unexpected_member')
reject('unknown-outcome-member',mutated(both(lambda r:r.update(other=0))),b'unexpected_member')
reject('unknown-endpoint-member',mutated(both(lambda r:r['span']['Start'].update(other=0))),b'unexpected_member')
reject('missing-outcome-member',mutated(both(lambda r:r.pop('calls'))),b'missing_member')
reject('value-domain',mutated(both(lambda r:r.update(returned=0))),b'member_domain_mismatch')
reject('false-blank-success',mutated(both(lambda r:r.update(code='',cause='',source=''))),b'unknown_outcome')
reject('late-mismatch',b''.join(lines[:1000])+mutated(lambda r:r['actual']['span']['Start'].update(Line=888),1000),b'stream record 1001:')
reject('invalid-utf8',b'{"a":"\xff"}\n',b'invalid or out-of-domain')
reject('extra-json-value',row.strip()+b'{}\n',b'invalid or out-of-domain')
reject('blank-line',row+b'\n',b'invalid or out-of-domain')
reject('oversize',row.strip()+b' '*16384+b'\n',b'record byte limit')
with tempfile.TemporaryDirectory(prefix='app2-test-') as d:
    d=pathlib.Path(d)
    effect=d/'effect.sic';effect.write_text(manuscript.read_text().replace('WORK MAIN:\n','WORK MAIN:\n    SAY: 7\n'))
    run('nonempty-main',['stream',effect],b'',status=1,reason=b'excludes WORK')
    effect.write_text(manuscript.read_text()+'\nWORK Forbidden:\n    SAY: 1\nCEASE WORK.\n')
    run('unreachable-effect',['stream',effect],b'',status=1,reason=b'excludes WORK')
    run('missing-file',['stream',manuscript,d/'missing.jsonl'],status=1,reason=b'no such file')
    run('directory-input',['stream',manuscript,d],status=1,reason=b'regular file')
# Keep writer open on a real pipe. Interrupt before any data and after
# successful records (including entire valid input, with EOF withheld).
for sig,limit in ((signal.SIGINT,0),(signal.SIGTERM,1),(signal.SIGINT,100),(signal.SIGINT,len(lines))):
    p=subprocess.Popen([str(exe),'stream',str(manuscript)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    try:
        p.stdin.write(b''.join(lines[:limit]));p.stdin.flush()
        time.sleep(.5);p.send_signal(sig);p.wait(timeout=10)
        out,err=p.stdout.read(),p.stderr.read()
        assert p.returncode==130 and not out and b'context canceled' in err,(limit,p.returncode,out,err)
        print(json.dumps(dict(control='blocked-'+sig.name,records_supplied=limit,status=p.returncode,stdout=''),sort_keys=True),flush=True)
    finally:
        if p.poll() is None:p.kill();p.wait()
        p.stdin.close()
print('APP2_NATIVE_CLI_QUALIFICATION_PASS',flush=True)
