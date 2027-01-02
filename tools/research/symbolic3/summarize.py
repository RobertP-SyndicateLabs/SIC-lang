#!/usr/bin/env python3
import sys, statistics as st, collections as c
from pathlib import Path
p=Path(sys.argv[1]); sizes=c.defaultdict(list); src={}
for l in (p/'focused.log').read_text().splitlines():
    if 'SIZE,' not in l:continue
    name,lane,s,f,n,w,code,meta,heap=l.split('SIZE,')[1].split(',')
    s,f,n,w,code,meta,heap=map(int,(s,f,n,w,code,meta,heap))
    assert w==code+meta
    assert name not in src or src[name]==(s,f)
    src[name]=(s,f);sizes[lane].append((n,w,code,meta,heap))
assert len(src)==64 and all(len(v)==64 for v in sizes.values())
source=sum(v[0] for v in src.values())
file=sum(v[1] for v in src.values())
print('CORPUS source',source,'file',file,'source+file+WorkName',source+file+7*64)
for lane,rows in sizes.items():
    n,w,code,meta,heap=(sum(v[i] for v in rows) for i in range(5))
    print('SIZE_TOTAL',lane,'records',n,'wire',w,'code',code,'metadata',meta,'decoded_owned_estimate',heap,'full_source_bound_bytes',w+source+file)
def report(log,phasecounts):
    data={}
    for l in log.read_text().splitlines():
        if 'MEASURE,' not in l:continue
        fi,phase,block,pos,lane,n,ns,b,a=l.split('MEASURE,')[1].split(',')
        key=fi,phase,int(block),lane
        assert key not in data and int(n)==100
        data[key]=(float(ns),int(b),int(a))
    assert len(data)==sum(phasecounts.values())
    print('SESSION',log.name,'rows',len(data))
    for phase,count in phasecounts.items():
        assert sum(k[1]==phase for k in data)==count
        for lane in ('source','packed','delta','dictionary','offsets','offset-dictionary'):
            rows=[v for k,v in data.items() if k[1]==phase and k[3]==lane]
            if not rows:continue
            ratios=[data[(*k[:3],'source')][0]/v[0] for k,v in data.items() if k[1]==phase and k[3]==lane and (*k[:3],'source') in data]
            ratios= [round(x,6) for x in ratios]
            packed_ratios=[data[(*k[:3],'packed')][0]/v[0] for k,v in data.items() if k[1]==phase and k[3]==lane and (*k[:3],'packed') in data]
            dict_ratios=[data[(*k[:3],'dictionary')][0]/v[0] for k,v in data.items() if k[1]==phase and k[3]==lane and (*k[:3],'dictionary') in data]
            print('PHASE',phase,lane,'n',len(rows),'ns',round(st.median(v[0] for v in rows),1),'allocated_B',st.median(v[1] for v in rows),'allocs',st.median(v[2] for v in rows),'paired_source_ratio',round(st.median(ratios),3) if ratios else '-','paired_packed_ratio',round(st.median(packed_ratios),3) if packed_ratios else '-', 'paired_dictionary_ratio',round(st.median(dict_ratios),3) if dict_ratios else '-')
for log in sorted(p.glob('measurement*.log')):
    report(log,{x:150 for x in ('decode','admit','fresh','prepared')})
for log in sorted(p.glob('production*.log')):
    report(log,{'encode':125,'full-roundtrip':150})
if (p/'heap.log').exists():
    data=c.defaultdict(list)
    for l in (p/'heap.log').read_text().splitlines():
        if 'HEAP,' not in l:continue
        fi,phase,lane,run,n,b=l.split('HEAP,')[1].split(',')
        assert int(n)==256
        data[phase,lane].append(int(b))
    assert len(data)==12 and all(len(v)==3 for v in data.values())
    for (phase,lane),v in data.items(): print('HEAP',phase,lane,'median_retained_B',st.median(v),'observations',v)
