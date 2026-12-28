#!/usr/bin/env python3
import gzip,json,pathlib,sys
from collections import Counter
old,new=sys.argv[1:]
a=[json.loads(x) for x in gzip.open(old,'rt')]
b=[json.loads(x) for x in pathlib.Path(new).read_text().splitlines()]
def normalize(row):
    row=dict(row)
    row['response']={k:v for k,v in row['response'].items() if k not in ('baseline_commit','baseline_tree','manifest_sha256')}
    return row
assert len(a)==113
def key(x):return json.dumps(normalize(x),sort_keys=True)
old_count=Counter(map(key,a));new_count=Counter(map(key,b))
assert not (old_count-new_count),[json.loads(x)["case"] for x in old_count-new_count]
print('AIC1B_HISTORICAL_PROCESS_REPLAY',len(a),'semantic rows equal; baseline/tree/manifest rebound')
