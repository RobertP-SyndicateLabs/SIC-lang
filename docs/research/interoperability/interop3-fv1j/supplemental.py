"""Actually execute typed call-order and post-call-poll faults on heldout case."""
from pathlib import Path
import sys,re,subprocess,tempfile
from semantics import parse,require,equal
from qualify import output,wire
D=Path(sys.argv[1]).resolve()
s=next(x for x in (parse(l) for l in (D/'specs.jsonl').open('rb')) if x['id']==2)
rows=[x for x in (parse(l) for l in (D/'rows.jsonl').open('rb')) if x['id']==2]
data=b''.join(wire(s['inputs'][r['input_index']],r) for r in rows)
for lang in ('py','go'):
 src=(D/'artifacts'/f'program2.{lang}').read_bytes()
 m=re.search(rb'(?m)^ (t\d+:?=w\d+\(s,(sp\([^\n)]+\)),(t\d+),(t\d+),(t\d+),(t\d+)\))\n s.poll\(\2\)\n',src)
 require(m,'expected actual four-argument captured call')
 old=m[0];swapped=old.replace(b','+m[5]+b','+m[6]+b')',b','+m[6]+b','+m[5]+b')',1)
 omitted=old.split(b'\n')[0]+b'\n'
 for name,target in [('swap_same_domain_arguments',swapped),('omit_nested_post_call_poll',omitted)]:
  changed=src[:m.start()]+target+src[m.end():];require(changed!=src,'mutant identity')
  with tempfile.TemporaryDirectory(dir=D) as tmp:
   p=Path(tmp)/('candidate.'+lang);p.write_bytes(changed)
   if lang=='go':
    binary=p.with_suffix('');subprocess.run(['go','build','-buildvcs=false','-pgo=off','-o',str(binary),str(p)],check=True,timeout=120);cmd=[str(binary)]
   else:cmd=[sys.executable,str(p)]
   got=output(cmd,data).splitlines();require(len(got)==len(rows),'mutant output cardinality')
   differences=sum(not equal(parse(g),r['expected']) for g,r in zip(got,rows));require(differences>0,('undetected',lang,name))
   print('INTEROP3_CALL_MUTANT_CAUGHT',lang,name,differences)
