#!/usr/bin/env python3
"""Optional independent JSON Schema validator; not needed to execute CHECK."""
from jsonschema import Draft202012Validator
import json, pathlib, base64, hashlib, sys, importlib.metadata

root=pathlib.Path(sys.argv[2])/"docs/aic"
req=json.load(open(root/'schemas/check-request.schema.json'))
resp=json.load(open(root/'schemas/check-response.schema.json'))
Draft202012Validator.check_schema(req);Draft202012Validator.check_schema(resp)
vr=Draft202012Validator(resp)
rows=[json.loads(line) for line in pathlib.Path(sys.argv[1]).read_text().splitlines()]
for row in rows:vr.validate(row['response'])
source=b'LANGUAGE "SIC 1.0".'
q={k:v['const'] for k,v in req['properties'].items() if 'const' in v}
q.update(source_sha256=hashlib.sha256(source).hexdigest(),source_b64=base64.b64encode(source).decode())
Draft202012Validator(req).validate(q)
for mutate in [lambda v:v.update(extra="invalid"),lambda v:v.update(schema_version="sic-aic/2"),lambda v:v.update(source_sha256="not-a-hash")]:
    q0=dict(q);mutate(q0);assert not Draft202012Validator(req).is_valid(q0)
for mutate in [lambda v:v.update(work_count=-1),lambda v:v.update(status="executed"),lambda v:v.update(source_sha256="not-a-hash")]:
    j=dict(next(row["response"] for row in rows if row["outcome"]=="pass"));mutate(j);assert not vr.is_valid(j)
print("jsonschema "+importlib.metadata.version("jsonschema"))
print(f'AIC_MAINTAINED_SCHEMA_SELF_AND_RESPONSE_VALIDATION_PASS {len(rows)}; 6 negative schema witnesses')
