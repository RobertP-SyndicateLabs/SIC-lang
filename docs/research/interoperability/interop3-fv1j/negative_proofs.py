"""Actual Lean mutants must break the existing theorem rather than syntax."""
import os,subprocess,sys
from pathlib import Path
m,e=map(Path,sys.argv[1:]);m=m.resolve();e=e.resolve()
src=(m/'FV1j.lean').read_text()
faults={
 'reverse-and':('(.choose (compile l) (compile r) (.literal false))','(.choose (compile l) (.literal false) (compile r))'),
 'reverse-or':('(.choose (compile l) (.literal true) (compile r))','(.choose (compile l) (compile r) (.literal true))'),
 'omit-parent-charge':('.both s l r => .tick s (.choose (compile l) (compile r) (.literal false))','.both s l r => .choose (compile l) (compile r) (.literal false)'),
}
for i,(name,(old,new)) in enumerate(faults.items()):
 assert src.count(old)==1,(name,src.count(old))
 path=m/f'Fault{i}.lean';path.write_text(src.replace(old,new))
 r=subprocess.run(['lean',str(path)],cwd=m,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,timeout=30,env=dict(os.environ,LEAN_PATH='.'))
 (e/(name+'.log')).write_text(r.stdout)
 assert r.returncode!=0 and ('unsolved goals' in r.stdout or 'type mismatch' in r.stdout),(name,r.returncode,r.stdout)
 # No missing import or parser-only error may masquerade as fault sensitivity.
 assert 'unknown module' not in r.stdout.lower() and 'unexpected token' not in r.stdout.lower()
 print('FV1J_NEGATIVE_PROOF_CAUGHT',name)
