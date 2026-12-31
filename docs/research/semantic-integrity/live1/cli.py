#!/usr/bin/env python3
"""Independent process-level wire/timing checks; normalize real sample values."""
import datetime, json, pathlib, re, selectors, signal, subprocess, sys, time
candidate, base, output=map(lambda s:pathlib.Path(s).resolve(),sys.argv[1:]);output.mkdir(parents=True,exist_ok=True)
source=pathlib.Path(__file__).with_name('monitor.sic').resolve()

def run(binary,*args):
 return subprocess.run([str(binary),*map(str,args)],capture_output=True,timeout=30)

def stamp(s):return datetime.datetime.fromisoformat(s.replace('Z','+00:00'))
def parse(stdout):return [json.loads(x) for x in stdout.splitlines()]
def first(p):
 sel=selectors.DefaultSelector();sel.register(p.stdout,selectors.EVENT_READ)
 try:assert sel.select(4),'first live frame not visible during wait';return p.stdout.readline()
 finally:sel.close()

def assert_receipt(row,seq):
 assert set(row)<= {'kind','sequence','generation','claim','text','accepted','deadline','claimed'}
 assert row['kind']=='historical-simulated-telemetry' and row['sequence']==seq
 assert stamp(row['claimed'])>=stamp(row['accepted'])
 assert row['claim'] in ('fresh-at-owned-claim','independent') and isinstance(row['text'],str)
 if row['claim']=='fresh-at-owned-claim':
  assert stamp(row['claimed'])<=stamp(row['deadline'])
 else:assert row['deadline'] is None

def live(cancel=False):
 t=time.monotonic();p=subprocess.Popen([str(candidate),'renewal-live-research',str(source)],stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 try:
  head=first(p);latency=time.monotonic()-t;row=json.loads(head);assert p.poll() is None and latency<4,latency
  assert_receipt(row,1);assert row['generation']==1 and re.fullmatch(r'initial available KiB: [0-9]+',row['text'])
  if cancel:p.send_signal(signal.SIGINT)
  tail,err=p.communicate(timeout=25);duration=time.monotonic()-t
  if cancel:
   assert p.returncode==130 and tail==b'' and b'canceled' in err,(p.returncode,tail,err)
   print('LIVE1_CLI_SIGINT_PASS historical_first_frame_retained no_next_frame')
   return
  assert p.returncode==0 and not err,(p.returncode,err)
  assert duration>=6,(duration,latency)
  rows=[row]+parse(tail);assert len(rows)==5,rows
  for j,r in enumerate(rows[:-1],1):assert_receipt(r,j)
  assert [r['generation'] for r in rows[:-1]]==[1,2,2,2]
  assert re.fullmatch(r'available KiB: [0-9]+',rows[1]['text'])
  value=int(rows[1]['text'].split()[-1]);assert rows[2]['text']==('RECOMMEND START (SIMULATED)' if value>300000 else 'RECOMMEND DEFER (SIMULATED)')
  assert rows[2]['deadline']==rows[1]['deadline']
  assert rows[3]['text']=='MONITOR COMPLETE' and rows[3]['deadline'] is None
  summary=rows[-1];assert summary=={'kind':'historical-telemetry-summary','status':'completed','accepted_events':4,'generations':2,'steps':30},summary
  # Persist only scrubbed proof of ordering; no real values or wall timestamps.
  record={'early_first_frame':latency<4,'duration_at_least_six_seconds':duration>=6,'generations':[r['generation'] for r in rows[:-1]],'claims':[r['claim'] for r in rows[:-1]],'summary':summary,'real_decision_matches_threshold':True}
  (output/'live-normalized.json').write_text(json.dumps(record,sort_keys=True,indent=2)+'\n')
  print('LIVE1_CLI_EARLY_FRAME_PASS 4 events / 2 generations; first frame before completion; decision matches real memory')
 finally:
  if p.poll() is None:p.kill();p.wait()

live();live(True)
# Verify maintained pathways do not silently gain live authority. The before/
# after canonical ordinary output and error bytes match for a simple manuscript.
normal=output/'ordinary.sic';normal.write_text('LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Ordinary.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n SAY: 7\nCEASE WORK.\n')
a,b=run(base,'run',normal),run(candidate,'run',normal);assert (a.returncode,a.stdout,a.stderr)==(b.returncode,b.stdout,b.stderr)==(0,b'7\n',b'')
for args in [('run',source),('stream',source),('runic',source,'Assess','1'),('runic-nested',source,'Assess','1')]:
 a,b=run(base,*args),run(candidate,*args)
 assert a.returncode==b.returncode!=0 and a.stdout==b.stdout and a.stderr==b.stderr,(args,a,b)
print('LIVE1_CLI_ROUTES_PRESERVED ordinary execution and 4 renewal-route refusals exact')
# Compare original and new binary historical route structural report counts and
# interpret each real reading independently; actual samples/times need not match.
fast=output/'fast.sic';fast.write_text(source.read_text().replace('6 SECONDS','0 MILLISECONDS'))
for exe in (base,candidate):
 a=run(exe,'renewal-preview',fast);assert a.returncode==0 and not a.stderr
 r=json.loads(a.stdout);assert r['kind']=='historical-simulated-actions' and r['generations']==2 and len(r['events'])==4 and r['steps']==30,r
 assert [e['generation'] for e in r['events']]==[1,2,2,2]
 val=int(r['events'][1]['text'].split()[-1]);assert r['events'][2]['text']==('RECOMMEND START (SIMULATED)' if val>300000 else 'RECOMMEND DEFER (SIMULATED)')
print('LIVE1_CLI_HISTORICAL_PARITY preserved kind/count/gens/steps and decisions on independent real snapshots')
for label,payload in [('empty',''),('invalid','NOT SIC'),('ordinary',normal.read_text())]:
 p=output/(label+'-refused.sic');p.write_text(payload);r=run(candidate,'renewal-live-research',p)
 assert r.returncode!=0 and r.stderr and parse(r.stdout)==[{'kind':'historical-telemetry-summary','status':'refused','accepted_events':0,'generations':0,'steps':0}],(label,r)
for args in [[],[output/'missing.sic'],[output],['--help','extra']]:
 r=run(candidate,'renewal-live-research',*args);assert r.returncode!=0 and not r.stdout and r.stderr
print('LIVE1_CLI_PREINPUT_REFUSALS 7; no false completed summary or telemetry')
print('LIVE1_CLI_PASS')
