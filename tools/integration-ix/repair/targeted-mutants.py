import pathlib,subprocess,json,sys
repo,root=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:]);root.mkdir()
for name,f,test in [('adjacent-first-regression','canonical/expression.go','TestGrammar9AdjacentFirstIdentifier'),('obsolete-diagnostic-recommendations','canonical/validate.go','TestGrammar9RepairedDiagnostics')]:
 path=root/(name+'.go');path.write_bytes(subprocess.check_output(['git','show','61604021d47bc99456a26266ece0d9d804ffe488:'+f],cwd=repo))
 overlay=root/(name+'.json');overlay.write_text(json.dumps({'Replace':{str(repo/f):str(path)}}))
 q=subprocess.run(['go','test','-overlay',str(overlay),'-count=1','-v','-run','^'+test+'$','./compiler'],cwd=repo,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=90)
 (root/(name+'.log')).write_bytes(q.stdout)
 assert q.returncode!=0 and ('--- FAIL: '+test).encode() in q.stdout and b'[build failed]' not in q.stdout,(name,q.stdout[-1000:])
 print('IX_REPAIR_TARGET_MUTANT_CAUGHT',name)
print('IX_REPAIR_TARGET_MUTANTS_PASS',2)
