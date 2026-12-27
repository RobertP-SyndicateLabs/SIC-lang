#!/usr/bin/env python3
"""Measure the frozen advice function in-memory only after heldout timing."""
import json,pathlib,statistics,time
from freeze import prediction,sha
here=pathlib.Path(__file__).resolve().parent
r=here/"results";p=json.loads((here/"predictions.json").read_text());c=json.loads((here/"corpus.json").read_text())
assert sha(here/"corpus.json")==p["corpus_sha256"]
assert "HELDOUT_TIMING_COMPLETE" in (r/"order.log").read_text()
sources={s["name"]:s["features"] for s in c["sources"]}
scenarios={s["name"]:([x["args"] for x in s["invocations"]],sources[s["source"]]) for s in c["scenarios"]}
rows=p["predictions"]
def matrix():
 out=[]
 for x in rows:
  args,f=scenarios[x["scenario"]]
  out.append(prediction(f,args,x["N"],p["training"]))
 return out
for x,z in zip(rows,matrix()):
 assert z=={k:v for k,v in x.items() if k not in ("scenario","source","N")}
samples=[]
iterations=1000
for _ in range(5):
 start=time.perf_counter_ns()
 for i in range(iterations):sink=matrix()
 stop=time.perf_counter_ns()
 assert len(sink)==28
 samples.append((stop-start)/(iterations*len(rows)))
data=dict(samples_per_decision_ns=samples,median_per_decision_ns=statistics.median(samples),matrix_decisions=28,matrices_per_repeat=iterations,repeats=5,excludes_io=True,runtime_selector=False)
(r/"overhead.json").write_text(json.dumps(data,indent=2,sort_keys=True)+"\n")
print(json.dumps(data,indent=2))
