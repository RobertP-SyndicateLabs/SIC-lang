import json,sys,pathlib
keys={"baseline_commit","baseline_tree","manifest_sha256"}
def read(p):
 rows=[json.loads(x) for x in pathlib.Path(p).read_text().splitlines()]
 for r in rows:
  for k in keys:del r["response"][k]
 return rows
a,b=map(read,sys.argv[1:]);assert len(a)==len(b)==180, (len(a),len(b));assert a==b,"historical static behavior drift"
print("COV5_AIC_IX_EXACT",len(a))
