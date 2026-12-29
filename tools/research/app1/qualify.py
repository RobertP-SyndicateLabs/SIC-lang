#!/usr/bin/env python3
"""Independent recount, ordered-key grid verification, negative end-to-end controls."""
import collections, gzip, hashlib, json, pathlib, subprocess, sys, tempfile
ROOT=pathlib.Path(__file__).resolve().parent
binary=pathlib.Path(sys.argv[1]).resolve(); path=pathlib.Path(sys.argv[2])
data=gzip.open(path,'rb').read() if path.suffix=='.gz' else path.read_bytes()
assert hashlib.sha256(data).hexdigest()=="2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8"
rows=[json.loads(s) for s in data.splitlines()]
classes={('C1-R001',False,'execution step limit exceeded'):0,('C1-R018',False,'context canceled'):1,('',False,'context canceled'):2,('',True,''):3,('C1-R010',False,'INTEGER division by zero'):4}
counts=[0]*5; keys=set(); groups={}
for r in rows:
    key=(r['label'],r['budget'],r['cancel_at']); assert key not in keys; keys.add(key)
    groups.setdefault(key[0],[]).append(key[1:])
    assert r['actual']==r['expected']
    a=r['actual']; counts[classes[(a['code'],a['returned'],a['cause'])]]+=1
for label,coordinates in groups.items():
    max_b,max_c=max(x for x,y in coordinates),max(y for x,y in coordinates)
    assert coordinates==[(x,y) for x in range(max_b+1) for y in range(max_c+1)]
assert len(groups)==24 and len(keys)==32276 and counts==[16282,15344,554,64,32]
expected='EVIDENCE_AGREEMENT|'+'|'.join(map(str,[len(keys)]+counts))
print(json.dumps({'control':'independent_oracle','rows':len(keys),'groups':len(groups),'counts':counts,'sha256':hashlib.sha256(data).hexdigest()}),flush=True)
def run(name, payload, match):
    with tempfile.TemporaryDirectory() as d:
        f=pathlib.Path(d)/'rows.jsonl'; f.write_bytes(payload)
        p=subprocess.run([sys.executable,str(ROOT/'audit.py'),str(binary),str(f)],text=True,capture_output=True,timeout=300)
        if match is None: assert p.returncode==0 and p.stdout.strip()==expected and not p.stderr,(name,p)
        else: assert p.returncode!=0 and p.stdout=='' and match in p.stderr,(name,p.returncode,p.stdout,p.stderr)
        print(json.dumps(dict(control=name,status=p.returncode,stdout=p.stdout.strip(),expected_refusal=match)),flush=True)
def pack(rows):return b''.join(json.dumps(r,separators=(',',':')).encode()+b'\n' for r in rows)
def copy(r):return json.loads(json.dumps(r))
# Use full corpus for success; early negatives operate on first batch or short prefix.
run('full_public_corpus',data,None)
r=copy(rows[0]);r['actual']['polls']+=1
run('field_mismatch',pack([r]+rows[1:256]),'outcome_mismatch')
run('duplicate_key',pack([rows[0],rows[0]]+rows[1:255]),'case_key_or_order')
run('missing_early_key',pack(rows[1:257]),'case_key_or_order')
run('missing_tail',pack(rows[:256]),'missing_case')
r=copy(rows[0]); r['actual']['cause']=r['expected']['cause']='unexpected'
run('unknown_outcome',pack([r]+rows[1:256]),'unknown_outcome')
r=copy(rows[1]);r['actual']['returned']=r['expected']['returned']=True
run('blank_code_false_success',pack([rows[0],r]+rows[2:256]),'invalid_success')
s=next(i for i,r in enumerate(rows) if r['actual']['returned'])
h=1
swapped=[copy(r) for r in rows[:max(s,h)+1]]
swapped[h]['actual'],swapped[s]['actual']=swapped[s]['actual'],swapped[h]['actual']
assert collections.Counter((r['actual']['code'],r['actual']['returned'],r['actual']['cause']) for r in swapped)==collections.Counter((r['actual']['code'],r['actual']['returned'],r['actual']['cause']) for r in rows[:len(swapped)])
run('same_count_swap',pack(swapped+rows[len(swapped):max(len(swapped),256)]),'outcome_mismatch')
r=copy(rows[0]); del r['actual']['span']['Start']['Column']
run('malformed_schema',pack([r]),'malformed schema')
run('duplicate_json_member',b'{"label":"a","label":"b"}\n','duplicate JSON member')
r=copy(rows[0]);r['actual']['steps']=True
run('wrong_domain',pack([r]),'malformed schema')
# After a complete successful batch: the transport must suppress prior summaries.
r=copy(rows[256]);r['actual']['span']['End']['Column']+=1
run('late_span_mismatch',pack(rows[:256]+[r]),'outcome_mismatch')
print('APP1_QUALIFICATION_PASS',flush=True)
