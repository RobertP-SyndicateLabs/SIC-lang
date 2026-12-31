#!/usr/bin/env python3
import hashlib,json,pathlib,struct,subprocess,sys,tempfile,os,signal,time
base,candidate=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:3])
monitor=pathlib.Path(__file__).with_name('monitor.sic').read_text()
single=monitor.replace('    OTHERWISE:\n        SAY: "NOT ENOUGH MEMORY"\n','')
assert 'OTHERWISE' not in single
def source(threshold,cycles,wait,one=True):
 return (single if one else monitor).replace('threshold BE 300000',f'threshold BE {threshold}').replace('LESS THAN 3',f'LESS THAN {cycles}').replace('AWAIT 1 SECONDS',f'AWAIT {wait} SECONDS')
def invoke(bin,args,stdin=None,**kw):
 return subprocess.run([str(bin),*map(str,args)],input=stdin,timeout=50,**kw)
def read_journal(d,r=None):
 rows=[];head=b'\0'*32;sizes=[]
 for i,p in enumerate(sorted(d.glob('slots-*.bin')),1):
  data=p.read_bytes();sizes.append(len(data));assert data[:8]==b'SICCV001' and data[32:64]==head
  ordinal,start,count=struct.unpack('>QQI',data[8:28]);assert ordinal==i and start==len(rows)+1 and 1<=count<=128 and len(data)==64+24576*count
  for j in range(count):
   b=data[64+j*24576:64+(j+1)*24576];seq,gen,accepted,deadline=struct.unpack('>QQqq',b[:32]);dep,visible=b[32:34];n=struct.unpack('>I',b[36:40])[0]
   assert seq==len(rows)+1 and gen>=1 and dep in (0,1) and visible in (0,1) and n<=23827 and not any(b[40+n:]) and (visible or n==0)
   assert not dep or accepted<=deadline
   rows.append((seq,gen,dep,visible,b[40:40+n].decode()))
  head=hashlib.sha256(data).digest()
 if r: assert len(rows)==r['committed_slots'] and head.hex()==r['head_sha256'] and len(sizes)==r['chunks']
 return rows,sizes
def verify(rows,threshold,cycles,one=True,complete=True):
 n=2*cycles+2;assert len(rows)==n if complete else len(rows)<n
 samples={}
 for seq,g,dep,visible,text in rows:
  if seq==1 or seq%2==0 and seq<n:
   assert visible and dep and text.startswith('free memory (kB): ')
   samples[g]=int(text.split(': ')[1])
  elif seq==n:
   assert visible and not dep and text=='DONE'
  else:
   decision=samples[g]>threshold
   assert dep and visible==int(decision or not one) and text==('STARTING BIG JOB' if decision else '' if one else 'NOT ENOUGH MEMORY')
 return sum(x[3] for x in rows)
def receipt_stream(r,rows):
 pos=0
 for x in r:
  assert x['sequence']>pos
  if x['kind']=='historical-telemetry-gap':
   assert x['gap_start']==pos+1 and x['sequence']<=len(rows)
   subs=rows[pos:x['sequence']]
   assert x.get('missed_visible',0)==sum(z[3] for z in subs) and x.get('silent_slots',0)==sum(not z[3] for z in subs)
   assert x.get('text') is None and x['claim']=='audit-not-alert'
  else:
   assert x['sequence']==pos+1 and rows[pos][3]
   if x['claim'] in ('expired','retired'):assert x.get('text') is None
   else:assert x['text']==rows[pos][4] and x['claim'] in ('independent','fresh-at-owned-claim')
  pos=x['sequence']
 assert pos==len(rows), (pos,len(rows))
with tempfile.TemporaryDirectory() as tmp:
 root=pathlib.Path(tmp);p=root/'m.sic'
 sizes=[]
 for name,threshold,cycles,wait in [('visible',0,600,0),('silent',10**50,600,0),('long',10**50,2500,0)]:
  p.write_text(source(threshold,cycles,wait));d=root/name
  q=invoke(candidate,['renewal-convergence-research',p,d,2*cycles+2],capture_output=True);assert q.returncode==0 and not q.stderr,q.stderr
  receipts=list(map(json.loads,q.stdout.splitlines()));r=receipts.pop()
  rows,extent=read_journal(d,r);count=verify(rows,threshold,cycles)
  assert r['accepted_slots']==2*cycles+2==r['committed_slots'] and r['steps']==19+26*cycles and r['generations']==cycles+1 and r['visible_events']==count
  receipt_stream(receipts,rows);sizes.append(extent)
  print('CONVERGENCE_CLI',name,'slots',len(rows),'visible',count,'steps',r['steps'],'chunks',len(extent))
 assert sizes[0]==sizes[1]
 # actual 3 real waits crossing old deadline; early telemetry before conclusion
 p.write_text(source(10**50,3,6));d=root/'waits'
 t=time.monotonic();proc=subprocess.Popen([str(candidate),'renewal-convergence-research',str(p),str(d),'8'],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 first=json.loads(proc.stdout.readline());assert first['kind']=='historical-simulated-telemetry' and first['sequence']==1 and first['claim']=='fresh-at-owned-claim' and time.monotonic()-t<6
 out,err=proc.communicate(timeout=30);assert proc.returncode==0 and not err
 rs=[first]+list(map(json.loads,out.splitlines()));r=rs.pop();rows,_=read_journal(d,r);assert r['accepted_slots']==8 and r['steps']==97 and r['visible_events']==5;verify(rows,10**50,3);receipt_stream(rs,rows)
 assert any(x.get('sequence')==8 and x.get('claim')=='independent' and x.get('text')=='DONE' for x in rs)
 assert any(x.get('sequence')==6 and x.get('claim')=='fresh-at-owned-claim' and x.get('text','').startswith('free memory (kB): ') for x in rs)
 print('CONVERGENCE_REAL_WAITS_EARLY_CLAIM_PASS')
 # Real host cancellation after first owned frame preserves already accepted journal, not a false success.
 d=root/'canceled';proc=subprocess.Popen([str(candidate),'renewal-convergence-research',str(p),str(d),'8'],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 first=json.loads(proc.stdout.readline());assert first['sequence']==1 and first['text']
 proc.send_signal(signal.SIGINT)
 out,err=proc.communicate(timeout=10);assert proc.returncode==130,(proc.returncode,err)
 r=json.loads(out.splitlines()[-1]);rows,_=read_journal(d,r)
 assert r['accepted_slots']==1 and r['committed_slots']==1 and len(rows)==1 and rows[0][4].startswith('free memory (kB): ')
 print('CONVERGENCE_REAL_SIGINT_PREFIX_PASS')

 # Existing balanced report route retained; ordinary non-renewal unchanged via old code.
 p.write_text(source(0,3,0,False))
 for b in (base,candidate):
  q=invoke(b,['renewal-preview',p],capture_output=True);r=json.loads(q.stdout);assert q.returncode==0 and r['steps']==97 and len(r['events'])==8
 p.write_text(source(10**50,3,0));q=invoke(candidate,['renewal-preview',p],capture_output=True);assert q.returncode==0 and len(json.loads(q.stdout)['events'])==5
 for args in (['run',p],['runic',p,'Reassess','0'],['runic-nested',p,'Reassess','0'],['stream',p]):
  q=invoke(candidate,args,b'{}\n',capture_output=True);assert q.returncode!=0 and not q.stdout
 # Invalid input and directory ownership before provider use.
 bad=root/'bad';p.write_text('invalid')
 q=invoke(candidate,['renewal-convergence-research',p,bad,8],capture_output=True);assert q.returncode!=0 and not bad.exists()
 print('CONVERGENCE_OLD_ROUTES_AND_ADMISSION_PASS')
 if sys.platform.startswith('linux') and len(sys.argv)<4:
  import resource
  def capped():
   resource.setrlimit(resource.RLIMIT_FSIZE,(1024,1024));signal.signal(signal.SIGXFSZ,signal.SIG_IGN)
  for th in (0,10**50):
   p.write_text(source(th,600,0));d=root/f'limit-{th}'
   q=invoke(candidate,['renewal-convergence-research',p,d,1202],capture_output=True,preexec_fn=capped,restore_signals=False)
   assert q.returncode!=0
   r=json.loads(q.stdout.splitlines()[-1]);assert r['journal_status']=='transfer-failed' and r['accepted_slots']==128 and r['committed_slots']==0 and r['untransferred_slots']==128 and len(r['untransferred_slot_audit'])==128 and not list(d.glob('slots-*.bin'))
   assert sum(x['visible'] for x in r['untransferred_slot_audit'])==(128 if th==0 else 65)
   print('CONVERGENCE_KERNEL_TRANSFER_FAILURE_PASS', 'visible' if th==0 else 'silent')
   # A real telemetry writer failure cannot cancel producer later authority.
   d=root/f'devfull-{th}'
   with open('/dev/full','wb',buffering=0) as out:
    q=invoke(candidate,['renewal-convergence-research',p,d,1202],stdout=out,stderr=subprocess.PIPE)
   assert q.returncode!=0 and b'telemetry output' in q.stderr
   rows,_=read_journal(d);assert len(rows)==1202;verify(rows,th,600)
   print('CONVERGENCE_REAL_OUTPUT_FAILURE_PRODUCER_COMPLETED_PASS', 'visible' if th==0 else 'silent')
 else: print('CONVERGENCE_LINUX_PROCESS_FAULTS_NOT_RUN')
print('CONVERGENCE_CLI_ORACLE_PASS')
