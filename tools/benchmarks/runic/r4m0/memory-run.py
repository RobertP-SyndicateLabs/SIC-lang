#!/usr/bin/env python3
"""One fresh OS process per independently permuted plan batch; preserve raw rows."""
from pathlib import Path
import argparse,csv,hashlib,itertools,json,os,platform,random,re,secrets,subprocess
from datetime import datetime,timezone
p=argparse.ArgumentParser();p.add_argument('bench',type=Path);p.add_argument('source_manifest',type=Path);p.add_argument('output',type=Path);p.add_argument('--host-label',required=True);p.add_argument('--seed',type=int);p.add_argument('--resume',action='store_true');a=p.parse_args()
a.output.mkdir(parents=True,exist_ok=True);assert re.fullmatch(r'[A-Za-z0-9_-]{1,64}',a.host_label)
sha=lambda x:hashlib.sha256(x.read_bytes()).hexdigest()
command=lambda *x:subprocess.check_output(x,text=True).strip()
k=re.match(r'\d+\.\d+\.\d+',platform.release())
current=dict(host_label=a.host_label,toolchain=command('go','version'),go_os_arch=command('go','env','GOOS','GOARCH').splitlines(),machine=platform.machine(),kernel_family=k.group() if k else 'unavailable',python=platform.python_version(),source_manifest_sha256=sha(a.source_manifest),benchmark_sha256=sha(a.bench),pgo='off',gomaxprocs=1,source_pin='53ad8c6da465849d6908f65bc61ec2f9c1a097a0',clock_date_utc=datetime.now(timezone.utc).date().isoformat(),runtime_env='GOMEMLIMIT/GOGC/GODEBUG defaults; automatic GC disabled in holding interval',peak_rss_unit='KiB on Linux/Android; absolute child process, not per-plan',rss_measurement='os.wait4 when available; proc VmRSS/VmHWM inside child')
try:current['cpu_affinity']=sorted(os.sched_getaffinity(0))
except (AttributeError,OSError):current['cpu_affinity']='unavailable'
m=a.output/'run.json'
if m.exists():
 assert a.resume;meta=json.loads(m.read_text())
 for k,v in current.items():
  if k!='clock_date_utc':assert meta[k]==v,(k,'identity changed; new campaign required')
 assert a.seed is None or meta['seed']==a.seed
else:
 assert not a.resume
 meta=dict(current,seed=a.seed if a.seed is not None else secrets.randbits(63),campaign_id=secrets.token_hex(12));m.write_text(json.dumps(meta,indent=2,sort_keys=True)+'\n')
rng=random.Random(int.from_bytes(hashlib.sha256(f"{meta['host_label']}:{meta['seed']}".encode()).digest(),'big'))
rows=[]
for trial in (1,2,3):
 cells=list(itertools.product(('counter','dense','nested','wide'),('A','B','C','D','E'),(31,64,127,128,257)))+[('baseline','baseline',0)];rng.shuffle(cells)
 for shape,lane,n in cells:rows.append((len(rows)+1,trial,shape,lane,n))
assert len(rows)==303;order=a.output/'order.csv'
if order.exists():
 with order.open() as f:assert list(csv.reader(f))==[['order','trial','shape','lane','plans']]+[[str(x) for x in r] for r in rows]
else:
 with order.open('w',newline='') as f:w=csv.writer(f,lineterminator='\n');w.writerow(['order','trial','shape','lane','plans']);w.writerows(rows)
raw=a.output/'raw.jsonl';done=set()
if raw.exists():
 for line in raw.read_text().splitlines():
  rec=json.loads(line)
  if rec['status']==0 and rec.get('memory') is not None:done.add(rec['order'])
env=os.environ.copy()
for k in list(env):
 if k.startswith('SIC_R4') or k.startswith('SIC_R3') or k in ('GOMEMLIMIT','GOGC','GODEBUG'):env.pop(k)
env.update(GOMAXPROCS='1',GOWORK='off',GOTOOLCHAIN='local',GOTELEMETRY='off')
for seq,trial,shape,lane,n in rows:
 if seq in done:continue
 e=dict(env,SIC_R4M0_MEMORY='1',SIC_R4M0_TRIAL=str(trial),SIC_R4M0_SHAPE=shape,SIC_R4M0_LANE=lane,SIC_R4M0_PLANS=str(n))
 cmd=[str(a.bench.resolve()),'-test.run','^TestR4M0MemoryBatch$','-test.count=1','-test.v']
 if hasattr(os,'wait4'):
  child=subprocess.Popen(cmd,env=e,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);data=child.stdout.read();child.stdout.close();pid,status,usage=os.wait4(child.pid,0);assert pid==child.pid
  child.returncode=os.waitstatus_to_exitcode(status);status=child.returncode;peak=usage.ru_maxrss
 else:
  r=subprocess.run(cmd,env=e,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);data=r.stdout;status=r.returncode;peak=None
 out=data.decode('utf-8','strict');matches=[x.split(',',1)[1] for x in out.splitlines() if x.startswith('MEMORY_JSON,')];row=json.loads(matches[0]) if status==0 and len(matches)==1 else None
 if row is not None:assert (row['Trial'],row['Shape'],row['Lane'],row['Plans'])==(trial,shape,lane,n)
 rec=dict(campaign_id=meta['campaign_id'],host_label=a.host_label,order=seq,trial=trial,shape=shape,lane=lane,plans=n,status=status,wait4_peak_rss_kib=peak,memory=row,stdout=out)
 with raw.open('a') as f:f.write(json.dumps(rec,sort_keys=True,separators=(',',':'))+'\n');f.flush();os.fsync(f.fileno())
 if row is None:raise SystemExit(f'child failed at order {seq}: {out}')
 if seq%20==0 or seq==303:print(f'BATCH {seq}/303',flush=True)
print('MEMORY_CAMPAIGN_COMPLETE',flush=True)
