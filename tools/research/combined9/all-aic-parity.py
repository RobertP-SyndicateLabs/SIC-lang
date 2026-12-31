#!/usr/bin/env python3
import pathlib,sys,json
def load(p):
 rows=[]
 for line in pathlib.Path(p).read_text().splitlines():
  row=json.loads(line)
  for key in ("baseline_commit","baseline_tree","manifest_sha256"): del row["response"][key]
  rows.append(row)
 return rows
main=load(sys.argv[1]);assert len(main)==180
added={"examples/invoice_data_preview.sic","app5-valid","app5-wrong-member","app5-bad-operand","app5-malformed-arity"}
historical=[r for r in main if r["case"] not in added];assert len(historical)==175
for p,wanted in zip(sys.argv[2:],[175,180,175,175]):
 prior=load(p);assert len(prior)==wanted
 reference=main if wanted==180 else historical
 for i,(a,b) in enumerate(zip(prior,reference)):assert a==b,(i,a,b)
 print("COMBINED_AIC_PACKET_PARITY",wanted)
print("COMBINED_ALL_AIC_PACKET_PARITY_PASS")
