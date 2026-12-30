"""Exact preserved Interop.1 archive comparison; only record version may
change. No rewriting historical evidence or pretending it used v3."""
import gzip,sys
from pathlib import Path
from semantics import parse,equal
old=Path(sys.argv[1]);b=Path(sys.argv[2]);r=Path(sys.argv[3])
oldb=list(map(parse,gzip.open(old/'bundles.jsonl.gz','rb')))
newb=[x for l in b.open('rb') if (x:=parse(l))['id']<25]
assert len(oldb)==len(newb)==25
for a,c in zip(oldb,newb):
 assert a['bundle']['Version']==2 and c['bundle']['Version']==3
 a['bundle']['Version']=3
 assert equal(a,c),a['id']
oldr=list(map(parse,gzip.open(old/'rows.jsonl.gz','rb')))
newr=[x for l in r.open('rb') if (x:=parse(l))['id']<25]
assert len(oldr)==len(newr)==9864
for i,(a,c) in enumerate(zip(oldr,newr)):assert equal(a,c),i
print('INTEROP2_PRIOR_EXACT_PASS bundles=25 rows=9864 version=2->3 only')
