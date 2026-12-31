#!/usr/bin/env python3
import json,pathlib,sys
def read(p): return [json.loads(x) for x in pathlib.Path(p).read_text().splitlines()]
keys={'baseline_commit','baseline_tree','manifest_sha256'}
def clean(x):
 if isinstance(x,dict):return {k:clean(v) for k,v in x.items() if k not in keys}
 if isinstance(x,list):return [clean(v) for v in x]
 return x
a,b=map(read,sys.argv[1:])
assert len(a)==len(b)==175
assert all(clean(x)==clean(y) for x,y in zip(a,b))
print(f'FRESH8_AIC_PREVIOUS_PROCESS_ROWS_EXACT {len(a)}')
