import pathlib,csv,statistics,sys
d=pathlib.Path(sys.argv[1])
def rows(stage):
 return [r for p in (d/f'{stage}-raw').glob('session-*.csv') for r in csv.DictReader(p.open()) if r['block']!='0']
primary=rows('primary');pilot=rows('pilot')
def get(rs,b,c,w,n,l):
 return {(r['session'],r['block']):float(r['ns_per_call']) for r in rs if (r['boundary'],r['contract'],r['workload'],r['n'],r['lane'])==(b,c,w,str(n),l)}
def med(a):return statistics.median(a)
def ratio(a,b):
 assert a.keys()==b.keys() and len(a)==8
 return med(a[k]/b[k] for k in a)
lanes=['canonical','original','numeric','pc','python','node','go','c','cpp']
print('## Primary prepared results, median microseconds per validated call')
for n in (512,10000):
 print(f'\n### n={n} (alternating n and n+1)')
 print('|WORK|'+'|'.join(lanes)+'|')
 print('|---|'+'---:|'*len(lanes))
 for w in ('counter','accum','conditional','local','nested','wide'):
  a=[med(get(primary,'warm','raw',w,n,l).values())/1000 for l in lanes]
  print('|'+w+'|'+'|'.join(f'{v:.4f}' for v in a)+'|')
print('\n## Primary paired ratios at n=10000')
print('Raw external speedup over governed prepared PC Runic; >1 favors the external implementation. No equivalent-governance claim.')
print('|WORK|Python|Node|Go|C|C++|PC vs canonical|')
print('|---|---:|---:|---:|---:|---:|---:|')
for w in ('counter','accum','conditional','local','nested','wide'):
 a=get(primary,'warm','raw',w,10000,'pc')
 vals=[ratio(a,get(primary,'warm','raw',w,10000,l)) for l in lanes[4:]]
 vals.append(ratio(get(primary,'warm','raw',w,10000,'canonical'),a))
 print('|'+w+'|'+'|'.join(f'{v:.2f}' for v in vals)+'|')
print('\n## Positive wide, ceiling checked; median microseconds')
print('|n|Python|Node|Go|C|C++|')
print('|---|---:|---:|---:|---:|---:|')
for n in (512,10000):
 print(f'|{n}|'+'|'.join(f'{med(get(primary,"warm","ceiling","wide",n,l).values())/1000:.3f}' for l in lanes[4:])+'|')
print('\n## Pilot complete fresh SIC admission, median milliseconds')
print('|WORK (10k)|canonical|original|numeric|PC|paired canonical/PC|')
print('|---|---:|---:|---:|---:|---:|')
for w in ('counter','accum','conditional','local','nested','wide'):
 a=[get(pilot,'fresh','governed',w,10000,l) for l in lanes[:4]]
 print('|'+w+'|'+'|'.join(f'{med(v.values())/1e6:.3f}' for v in a)+f'|{ratio(a[0],a[3]):.2f}|')
print('\n## Pilot OS process, median milliseconds per process (two validated invocations)')
print('|WORK|'+ '|'.join(lanes)+'|')
print('|---|'+'---:|'*len(lanes))
for w,n in [('counter',0),('nested',512)]:
 print(f'|{w} {n}|'+'|'.join(f'{2*med(get(pilot,"process","raw",w,n,l).values())/1e6:.3f}' for l in lanes)+'|')
print('\n## Placebo')
for rs,stage,b,c in [(primary,'primary','warm','raw'),(pilot,'pilot','fresh','governed')]:
 p=[]
 for n in (512,10000):
  for w in ('counter','accum','conditional','local','nested','wide'):
   p.append(ratio(get(rs,b,c,w,n,'pc'),get(rs,b,c,w,n,'pc-placebo')))
 print(f'{stage} identical PC labels, cell median paired ratios {min(p):.3f}–{max(p):.3f}, median {med(p):.3f}.')
print('\n## Targeted positive-wide ceiling confirmation, median microseconds')
r=rows('ceiling')
print('|n|PC SIC|PC placebo|Python|Node|Go|C|C++|')
print('|---|---:|---:|---:|---:|---:|---:|---:|')
for n in (512,10000):
 print(f'|{n}|'+'|'.join(f'{med(get(r,"warm","ceiling","wide",n,l).values())/1000:.3f}' for l in ['pc','pc-placebo']+lanes[4:])+'|')
print('\nPaired external/PC ratios >1 favor PC (14 retained pairs).')
for n in (512,10000):
 p=get(r,'warm','ceiling','wide',n,'pc')
 for l in ['pc-placebo']+lanes[4:]:
  z=get(r,'warm','ceiling','wide',n,l)
  assert p.keys()==z.keys() and len(p)==14
  v=[z[k]/p[k] for k in p]
  print(f'- {n} {l}: {med(v):.3f}x; session medians '+', '.join(f'{med(z[k]/p[k] for k in p if k[0]==s):.3f}' for s in ('1','2'))+f'; PC wins {sum(x>1 for x in v)}/14; range {min(v):.3f}–{max(v):.3f}.')

print('\n## Corrected positive-wide ceiling confirmation, median microseconds')
r=rows('ceiling-hoisted')
print('|n|PC SIC|PC placebo|Python|Node (hoisted)|Go|C|C++|')
print('|---|---:|---:|---:|---:|---:|---:|---:|')
for n in (512,10000):
 print(f'|{n}|'+'|'.join(f'{med(get(r,"warm","ceiling","wide",n,l).values())/1000:.3f}' for l in ['pc','pc-placebo']+lanes[4:])+'|')
print('\nPaired PC/external ratios >1 favor external (14 retained pairs).')
for n in (512,10000):
 p=get(r,'warm','ceiling','wide',n,'pc')
 for l in ['pc-placebo']+lanes[4:]:
  z=get(r,'warm','ceiling','wide',n,l)
  assert p.keys()==z.keys() and len(p)==14
  v=[p[k]/z[k] for k in p]
  print(f'- {n} {l}: {med(v):.3f}x; session medians '+', '.join(f'{med(p[k]/z[k] for k in p if k[0]==s):.3f}' for s in ('1','2'))+f'; PC wins {sum(x<1 for x in v)}/14; range {min(v):.3f}–{max(v):.3f}.')
