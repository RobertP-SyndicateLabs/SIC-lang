#!/usr/bin/env python3
from pathlib import Path
import csv,json,statistics as s,sys,collections as c
root=Path(sys.argv[1]);meta=json.loads((root/'run.json').read_text())
with (root/'order.csv').open() as f:order={int(r['order']):r for r in csv.DictReader(f)}
assert sorted(order)==list(range(1,304));raw=root/'raw.jsonl'
txt=raw.read_text() if raw.exists() else ''.join(x.read_text() for x in sorted(root.glob('raw.jsonl.part-*')))
good={}
for l in txt.splitlines():
 r=json.loads(l);assert r['campaign_id']==meta['campaign_id'] and r['host_label']==meta['host_label'];k=r['order'];want=order[k]
 assert (r['trial'],r['shape'],r['lane'],r['plans'])==(int(want['trial']),want['shape'],want['lane'],int(want['plans']))
 if r['status']!=0 or r['memory'] is None:continue
 assert k not in good;rows=[json.loads(x.split(',',1)[1]) for x in r['stdout'].splitlines() if x.startswith('MEMORY_JSON,')]
 assert rows==[r['memory']] and 'PASS' in r['stdout'].splitlines()
 m=r['memory'];assert m['BeforeGC']==m['HoldGC'] and m['AfterGC']>m['HoldGC']
 if m['Plans']>0:assert m['AllocatedBytes']>0 and m['AllocatedObjects']>0
 assert (m['Plans'],m['Trial'],m['Shape'],m['Lane'])==(r['plans'],r['trial'],r['shape'],r['lane'])
 assert m['NumericSize']==16 and m['SlotSize']==8 and m['PrivateClass']>0 and m['VariantClass']>0;good[k]=r
assert len(good)==303
fields='host_label campaign_id order trial shape lane plans before_heap_bytes noGC_hold_delta_bytes retained_heap_delta_bytes allocated_bytes allocated_objects code_length_bytes_per_plan code_capacity_bytes_per_plan code_rounded_class_bytes_per_plan domain_capacity_bytes_per_plan private_objects_per_plan private_size_bytes variant_size_bytes bound_size_bytes private_class_bytes variant_class_bytes bound_class_bytes_per_plan before_gc hold_gc after_gc proc_rss_kib proc_hwm_kib wait4_peak_rss_kib'.split()
out=[]
for k,r in sorted(good.items()):
 m=r['memory'];row=[r[x] for x in fields[:7]]+[m['BeforeHeap'],m['HoldHeap']-m['BeforeHeap'],m['RetainedHeap']-m['BeforeHeap'],m['AllocatedBytes'],m['AllocatedObjects'],m['CodeLen'],m['CodeCapacity'],m['CodeClassBytes'],m['BoundCapacity'],m['PlanObjects'],m['PrivateSize'],m['VariantSize'],m['BoundSize'],m['PrivateClass'],m['VariantClass'],m['BoundClass'],m['BeforeGC'],m['HoldGC'],m['AfterGC'],m['ProcRSSKiB'],m['ProcHWMKiB'],r['wait4_peak_rss_kib']]
 out.append(dict(zip(fields,row)))
def write(name,header,rows):
 with (root/name).open('w',newline='') as f:w=csv.DictWriter(f,fieldnames=header,lineterminator='\n');w.writeheader();w.writerows(rows)
baseline=[r for r in out if r['plans']==0];out=[r for r in out if r['plans']>0];assert len(baseline)==3 and len(out)==300
write('memory.csv',fields,out);write('baseline.csv',fields,baseline)
groups=c.defaultdict(list)
for row in out:groups[row['shape'],row['lane'],row['plans']].append(row)
metrics='noGC_hold_delta_bytes retained_heap_delta_bytes allocated_bytes allocated_objects proc_rss_kib proc_hwm_kib wait4_peak_rss_kib'.split();cells=[]
for (shape,lane,n),rows in sorted(groups.items()):
 assert len(rows)==3;z=dict(shape=shape,lane=lane,plans=n)
 for key in metrics:
  vals=[r[key] for r in rows if r[key] is not None and (key not in ('proc_rss_kib','proc_hwm_kib') or r[key]>=0)]
  for suffix,fn in [('median',s.median),('min',min),('max',max)]:z[key+'_'+suffix]=fn(vals) if vals else ''
 for key in fields[12:23]:
  vals={r[key] for r in rows};assert len(vals)==1;z[key]=vals.pop()
 cells.append(z)
write('cell-summary.csv',list(cells[0]),cells);fits=[]
for shape,lane in sorted({(r['shape'],r['lane']) for r in cells}):
 rows=[r for r in cells if (r['shape'],r['lane'])==(shape,lane)];xs=[r['plans'] for r in rows];assert xs==[31,64,127,128,257]
 for metric in metrics[:4]:
  ys=[r[metric+'_median'] for r in rows];slope=s.median((ys[j]-ys[i])/(xs[j]-xs[i]) for i in range(len(xs)) for j in range(i+1,len(xs)))
  intercept=s.median(y-slope*x for x,y in zip(xs,ys));mx=s.mean(xs);my=s.mean(ys);ols=sum((x-mx)*(y-my) for x,y in zip(xs,ys))/sum((x-mx)**2 for x in xs);oi=my-ols*mx;res=[y-oi-ols*x for x,y in zip(xs,ys)];den=sum((y-my)**2 for y in ys)
  fits.append(dict(shape=shape,lane=lane,metric=metric,theil_sen_slope=slope,theil_sen_intercept=intercept,ols_slope=ols,ols_intercept=oi,ols_max_abs_residual=max(map(abs,res)),ols_r2=1-sum(x*x for x in res)/den if den else ''))
write('fit-summary.csv',list(fits[0]),fits);slopes={(r['shape'],r['lane']):r['theil_sen_slope'] for r in fits if r['metric']=='retained_heap_delta_bytes'};by={(r['shape'],r['lane']):r for r in cells if r['plans']==128};models=[]
for shape in sorted({r['shape'] for r in cells}):
 def b(lane):return by[shape,lane]['code_rounded_class_bytes_per_plan']
 def d(lane):return by[shape,lane]['domain_capacity_bytes_per_plan']
 for l1,l2 in (('D','A'),('D','E'),('E','C')):
  q1,q2=by[shape,l1],by[shape,l2];metadata=q1['private_objects_per_plan']*q1['private_class_bytes']-q2['private_objects_per_plan']*q2['private_class_bytes']
  metadata+=(q1['variant_class_bytes'] if d(l1) else 0)-(q2['variant_class_bytes'] if d(l2) else 0)+q1['bound_class_bytes_per_plan']-q2['bound_class_bytes_per_plan']
  model=b(l1)-b(l2)+metadata;delta=slopes[shape,l1]-slopes[shape,l2]
  models.append(dict(shape=shape,contrast=l1+'-'+l2,code_class_difference=b(l1)-b(l2),metadata_difference=metadata,model_retained_slope_difference=model,measured_retained_slope_difference=delta,model_error_bytes=delta-model))
write('slope-model.csv',list(models[0]),models);print(f'PASS {len(out)} isolated plan batches + {len(baseline)} zero-plan controls; {len(cells)} cells, {len(fits)} fits, {len(models)} model contrasts')
