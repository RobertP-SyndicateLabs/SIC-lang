#!/usr/bin/env python3
import base64,hashlib,json,pathlib,re,subprocess,sys,tempfile
sic,repo,out=map(lambda s:pathlib.Path(s).resolve(),sys.argv[1:])
def proc(args,data=None):return subprocess.run([str(x) for x in args],input=data,capture_output=True,timeout=30)
sha=lambda b:hashlib.sha256(b).hexdigest()
cap=proc([sic,"aic","capabilities"])
assert cap.returncode==0 and not cap.stderr and cap.stdout==(repo/"internal/aic/capabilities.json").read_bytes()
manifest=json.loads(cap.stdout)
header='LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL APP6Static.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'
def src(expr):return (header+expr+'\nCEASE WORK.\n').encode()
fixtures=[("real", (repo/"examples/seismic_rank_research.sic").read_bytes(),True)]
for op in ["ORDERROWS","GROUPROWS","TOTALROWS"]:
    pre='SIGIL rows BE MANIFEST "[{}]" AS JSON TO YIELD LITANY\n'
    fixtures.extend([
        (op+"-static-valid",src(pre+f'SIGIL result BE {op}(rows,"PRIVATE_SENTINEL")'),True),
        (op+"-static-wrong-type",src(pre+f'SIGIL result BE {op}(rows,1)'),False),
        (op+"-static-wrong-row-type",src(f'SIGIL result BE {op}("PRIVATE_SENTINEL","x")'),False),
        (op+"-static-malformed",src(pre+f'SIGIL result BE {op}(rows,)'),False),
        (op+"-static-legacy",src(f'SIGIL {op} BE 7\nSAY: {op}'),True),
        (op+"-static-protected",src('INVISIBLE SIGIL rows BE MANIFEST "[{}]" AS JSON TO YIELD LITANY\n'+f'SIGIL result BE {op}(rows,"PRIVATE_SENTINEL")'),True),
    ])
rows=[]; out.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(dir=out) as td:
    p=pathlib.Path(td)/"PRIVATE_SENTINEL.sic"
    for label,b,success in fixtures:
        p.write_bytes(b);cli=proc([sic,"analyze","--canonical",p])
        q=dict(schema_version=manifest["schema_version"],operation="check",baseline_commit=manifest["baseline_commit"],baseline_tree=manifest["baseline_tree"],manifest_sha256=sha(cap.stdout),source_sha256=sha(b),source_b64=base64.b64encode(b).decode("ascii"))
        response=proc([sic,"aic","check"],json.dumps(q).encode())
        assert b"PRIVATE_SENTINEL" not in response.stdout+response.stderr and not response.stderr
        j=json.loads(response.stdout)
        assert j["source_sha256"]==sha(b) and j["manifest_sha256"]==sha(cap.stdout)
        if success:
            assert cli.returncode==response.returncode==0 and not cli.stderr and j["status"]=="check_passed"
            assert int(re.fullmatch(rb"canonical analyze OK works=(\d+)\n",cli.stdout)[1])==j["work_count"]
        else:
            assert cli.returncode==response.returncode==1 and not cli.stdout and j["status"]=="check_refused"
            m=re.fullmatch(re.escape(str(p).encode())+rb":(\d+):(\d+): (C1-[LPS]\d{3}): (.+)\n",cli.stderr)
            assert m and m[3].decode()==j["diagnostic"]["code"] and m[4].decode()==j["diagnostic"]["message"]
            assert int(m[1])==j["diagnostic"]["span"]["start"]["line"] and int(m[2])==j["diagnostic"]["span"]["start"]["column"]
        rows.append(dict(case=label,response=j))
    with (out/"new-process-rows.jsonl").open("w") as f:
        for row in rows:f.write(json.dumps(row,sort_keys=True,ensure_ascii=True)+"\n")
print("APP6_AIC_NEW_PARITY",len(rows),sha((out/"new-process-rows.jsonl").read_bytes()))
try:
    from jsonschema import Draft202012Validator
except ImportError:
    print("SCHEMA_VALIDATOR_UNAVAILABLE")
else:
    schema=json.loads((repo/"docs/aic/schemas/check-response.schema.json").read_bytes())
    validator=Draft202012Validator(schema)
    for r in rows:validator.validate(r["response"])
    inherited=[json.loads(line) for line in (out.parent/"aic-prior/process-rows.jsonl").read_text().splitlines()]
    for r in inherited:validator.validate(r["response"])
    bad=dict(rows[0]["response"],manifest_sha256="0"*64)
    assert list(validator.iter_errors(bad))
    print("APP6_AIC_SCHEMA",len(rows)+len(inherited),"1 negative identity")
