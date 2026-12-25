import csv,collections,statistics,sys,pathlib
root=pathlib.Path(sys.argv[1]);rows=[r for p in sorted(root.glob('session-*.csv')) for r in csv.DictReader(p.open())]
assert len({tuple(r[k] for k in ('session','boundary','contract','workload','n','block','lane')) for r in rows})==len(rows)
groups=collections.defaultdict(list)
for r in rows:
 if r['block']!='0':groups[tuple(r[k] for k in ('boundary','contract','workload','n','lane'))].append(r)
out=csv.writer(sys.stdout)
out.writerow(['boundary','contract','workload','n','lane','pairs','median_ns_per_call','session1_median','session2_median','median_pc_over_lane','session1_ratio','session2_ratio','pc_wins','min_ratio','max_ratio'])
for key,rs in sorted(groups.items()):
 b,m,w,n,l=key; ref=groups.get((b,m,w,n,'pc'),[])
 vals=[float(r['ns_per_call']) for r in rs]
 med=lambda x:round(statistics.median(x),6) if x else ''
 by={(r['session'],r['block']):float(r['ns_per_call']) for r in ref}
 ratios=[(r['session'],by[(r['session'],r['block'])]/float(r['ns_per_call'])) for r in rs if (r['session'],r['block']) in by]
 # pc_over_lane > 1: comparator faster; pc wins for ratio < 1.
 out.writerow([*key,len(rs),med(vals),med([float(r['ns_per_call']) for r in rs if r['session']=='1']),med([float(r['ns_per_call']) for r in rs if r['session']=='2']),med([v for _,v in ratios]),med([v for s,v in ratios if s=='1']),med([v for s,v in ratios if s=='2']),sum(v<1 for _,v in ratios),min([v for _,v in ratios],default=''),max([v for _,v in ratios],default='')])
print(f'raw={len(rows)} retained={sum(map(len,groups.values()))} cells={len(groups)}',file=sys.stderr)
