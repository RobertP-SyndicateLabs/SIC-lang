import csv,pathlib,statistics as st,sys
p=pathlib.Path(sys.argv[1])
rows=[r for f in sorted(p.glob('session-*.csv')) for r in csv.DictReader(f.open())]
expected=2*4*10*9
assert len(rows)==expected,(len(rows),expected)
keys={tuple(r[k] for k in ('session','group','block','lane')) for r in rows}
assert len(keys)==len(rows)
assert len({r['cpu'] for r in rows})==2
for s in ('1','2'):
 assert len({r['cpu'] for r in rows if r['session']==s})==1
for r in rows:
 assert int(r['calls'])>0 and int(r['elapsed_ns'])>0
 assert int(r['position']) in range(9)
ret=[r for r in rows if r['block']!='0']
for s in ('1','2'):
 for g in ('signed-transition','wide','limit-success','intermediate-refusal'):
  for l in ('canonical','original','pc','pc-placebo','python','node','go','c','cpp'):
   assert sorted(int(r['position']) for r in ret if r['session']==s and r['group']==g and r['lane']==l)==list(range(9))
data={(r['session'],r['group'],r['block'],r['lane']):int(r['elapsed_ns'])/int(r['calls']) for r in ret}
print(f"Raw rows: {len(rows)}; retained: {len(ret)}. Positive nonzero timings, unique keys verified.")
print("\nMedian of measured lane observations (ns/call), followed by paired external-over-PC speedup (PC latency / comparator latency) and PC wins. Ratios above 1 favor the comparator. The PC placebo is the identical evaluator under a second label.\n")
print("|Group|Lane|Median ns/call|Paired external/PC speedup|Session 1|Session 2|PC wins|")
print("|---|---|---:|---:|---:|---:|---:|")
for g in ('signed-transition','wide','limit-success','intermediate-refusal'):
 for l in ('canonical','original','pc','pc-placebo','python','node','go','c','cpp'):
  v=[data[s,g,str(b),l] for s in ('1','2') for b in range(1,10)]
  r=[[data[s,g,str(b),'pc']/data[s,g,str(b),l] for b in range(1,10)] for s in ('1','2')]
  print(f"|{g}|{l}|{st.median(v):,.1f}|{st.median(r[0]+r[1]):.3f}×|{st.median(r[0]):.3f}×|{st.median(r[1]):.3f}×|{sum(x<1 for x in r[0]+r[1])}/18|")
