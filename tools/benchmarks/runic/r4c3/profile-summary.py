#!/usr/bin/env python3
import tarfile,re,csv,sys
from pathlib import Path
root=Path(sys.argv[1])
def ms(v):
 if v.endswith('ms'):return float(v[:-2])
 if v.endswith('s'):return 1000*float(v[:-1])
 return float(v)
completed={}
for i in (1,2):
 for line in (root/f'profile-session-{i}.txt').read_text().splitlines():
  if line.startswith('PROFILE,'):
   _,sh,lane,reps,out=line.split(',')
   completed[i,sh,lane]=int(reps)
assert len(completed)==12
rows=[]
with tarfile.open(root/'profiles.tar.gz') as z:
 for f in z.getmembers():
  if not f.name.endswith('.top.txt'):continue
  sess,sh,lane=Path(f.name).name.removesuffix('.top.txt').split('-',2)
  key=int(sess),sh,lane
  s=z.extractfile(f).read().decode()
  sample=ms(re.search(r'Total samples = (\S+)',s)[1])
  evalflat=ms(next(x.strip().split()[0] for x in s.splitlines() if ').executeR4c' in x and 'flat' not in x))
  reps=completed.pop(key)
  rows.append([*key,reps,sample,evalflat,sample/reps,evalflat/reps])
assert not completed and len(rows)==12
with (root/'profile-summary.csv').open('w',newline='') as f:
 w=csv.writer(f)
 w.writerow(['session','shape','lane','invocations','sampled_cpu_ms','evaluator_flat_ms','sampled_cpu_ms_per_invocation','evaluator_flat_ms_per_invocation'])
 w.writerows(sorted(rows))
print('CPU PROFILES',len(rows),'normalized completed invocations')
