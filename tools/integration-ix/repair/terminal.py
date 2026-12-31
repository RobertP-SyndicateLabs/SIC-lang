import json,pathlib,sys,tempfile,subprocess
old,new,monitor=map(pathlib.Path,sys.argv[1:])
specimen=monitor.read_text().replace('threshold BE 300000','threshold BE 0').replace('AWAIT 1 SECONDS','AWAIT 0 SECONDS')
def trial(bin,p,d):
 q=subprocess.run([bin,'renewal-convergence-research',p,d,'8'],capture_output=True,timeout=15)
 assert q.returncode==0 and not q.stderr,q.stderr
 records=list(map(json.loads,q.stdout.splitlines()))
 r=records.pop()
 assert r['accepted_slots']==r['committed_slots']==8 and r['visible_events']==8 and r['steps']==97 and r['generations']==4
 return any(x.get('sequence')==7 and x.get('claim')=='fresh-at-owned-claim' and x.get('text')=='STARTING BIG JOB' for x in records) and any(x.get('sequence')==8 and x.get('claim')=='independent' and x.get('text')=='DONE' for x in records)
with tempfile.TemporaryDirectory() as tmp:
 root=pathlib.Path(tmp);p=root/'m.sic';p.write_text(specimen)
 results=[sum(trial(bin,p,root/f'{i}-{j}') for j in range(40)) for i,bin in enumerate((old,new))]
 assert results[0]<40 and results[1]==40,results
 print('IX_REPAIR_TERMINAL_CLI_PASS old_final_both',results[0],'corrected_final_both',results[1])
