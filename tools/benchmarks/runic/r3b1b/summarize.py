import csv,statistics as s,sys,pathlib
root=pathlib.Path(sys.argv[1])
for stage in ('noise','matrix','focus'):
 rows=list(csv.DictReader((root/(stage+'-summary.csv')).open()))
 print('## '+stage)
 for label,b,c in [('PC → lazy','1','2'),('original → lazy','0','2')]:
  for fresh in ('false','true'):
   r=[x for x in rows if x['base']==b and x['candidate']==c and x['fresh']==fresh]
   ratios=[float(x['ratio']) for x in r]
   print(f'- {label} fresh={fresh}: median cell {s.median(ratios):.3f}x; min/max {min(ratios):.3f}–{max(ratios):.3f}; {sum(int(x["wins"]) for x in r)}/{sum(int(x["pairs"]) for x in r)} paired wins; {sum(float(x["session1"])>1 and float(x["session2"])>1 for x in r)}/{len(r)} both session medians favorable')
 if stage!='noise':
  print('|workload|n|boundary|PC ms|lazy ms|paired ratio|wins|session 1 / 2|')
  print('|---|---:|---|---:|---:|---:|---:|---:|')
  for r in rows:
   if r['base']!='1' or r['candidate']!='2' or (stage=='matrix' and int(r['n']) not in (512,10000)):continue
   print(f'|{r["workload"]}|{r["n"]}|{"fresh" if r["fresh"]=="true" else "prepared"}|{float(r["base_ns"])/1e6:.4f}|{float(r["candidate_ns"])/1e6:.4f}|{float(r["ratio"]):.3f}|{r["wins"]}/{r["pairs"]}|{float(r["session1"]):.3f}/{float(r["session2"]):.3f}|')
print('## Crossover, fresh canonical versus lazy')
r=list(csv.DictReader((root/'crossover-summary.csv').open()))
for x in r:
 if x['candidate']=='2':print(f'- {x["workload"]} {x["n"]}: {float(x["ratio"]):.3f}x; {x["wins"]}/{x["pairs"]} pairs; sessions {float(x["session1"]):.3f}/{float(x["session2"]):.3f}')
