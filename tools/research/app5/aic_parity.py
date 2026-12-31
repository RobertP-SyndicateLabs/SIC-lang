#!/usr/bin/env python3
import sys,json,pathlib
ref,new=map(pathlib.Path,sys.argv[1:])
omit={"baseline_commit","baseline_tree","manifest_sha256"}
def read(p):
 rows=[]
 for line in p.read_text().splitlines():
  row=json.loads(line)
  for key in omit: del row["response"][key]
  rows.append(row)
 return rows
a,b=read(ref),read(new)
assert len(a)==175 and len(b)==180
extra={"examples/invoice_data_preview.sic","app5-valid","app5-wrong-member","app5-bad-operand","app5-malformed-arity"}
existing=[x for x in b if x["case"] not in extra]
assert len(existing)==175
for x,y in zip(a,existing):assert x==y,(x,y)
newrows=[x for x in b if x["case"] in extra]
assert {x["case"] for x in newrows}==extra
for x in newrows:assert (x["outcome"]=="pass")== (x["case"] in {"examples/invoice_data_preview.sic","app5-valid"}),x
print("APP5_AIC_HISTORICAL_PARITY",len(a),"new",len(newrows))
