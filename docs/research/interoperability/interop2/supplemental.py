"""Independent execution negative controls for exact failure ordering.
Runs altered foreign source artifacts, not malformed/invalid compilation."""
from pathlib import Path
from collections import defaultdict
import os,re,sys
from semantics import parse,equal,FIXTURES
from artifact_check import check
from qualify import process,go_build,require
def main():
 bp,rp,art,out=map(Path,sys.argv[1:]);out.mkdir()
 cases={r['id']:r for l in bp.open('rb') if (r:=parse(l))}
 grouped=defaultdict(list)
 ids=[0,26,31]
 for l in rp.open('rb'):
  r=parse(l)
  if r['id'] in ids:grouped[r['id']].append(r)
 for i in ids:
  rows=grouped[i];wire=''.join(' '.join([*FIXTURES[i]['inputs'][r['input_index']],str(r['budget']),str(r['cancel_at'])])+'\n' for r in rows).encode()
  expected=[r['expected'] for r in rows]
  for lang in ('py','go'):
   f=art/f'program{i:02}.{lang}';raw=f.read_bytes();py=lang=='py';mutants=[]
   if i==0:
    if py:
     mutants += [('budget-before-cancel',b'  self.poll(span)\n  if self.result["steps"]>=self.budget:self.fail("C1-R001","execution step limit exceeded",span)',b'  if self.result["steps"]>=self.budget:self.fail("C1-R001","execution step limit exceeded",span)\n  self.poll(span)'),
                 ('publish-before-host-capture',b'  s.poll(ROOT)\n  s.result.update(value=str(v),returned=True)',b'  s.result.update(value=str(v),returned=True)\n  s.poll(ROOT)')]
    else:
     mutants += [('budget-before-cancel',b's.poll(p);if s.r.Steps>=s.budget{s.fail("C1-R001","execution step limit exceeded",p)}',b'if s.r.Steps>=s.budget{s.fail("C1-R001","execution step limit exceeded",p)};s.poll(p)'),
                 ('publish-before-host-capture',b';s.poll(root)\n s.r.Value=v.String();s.r.Returned=true;return',b'\n s.r.Value=v.String();s.r.Returned=true;s.poll(root);return')]
    # Actual bounded trace harness refuses oversize budget without output.
    if py:cmd=[sys.executable,str(f)]
    else:bin=out/'baseline';go_build(f,bin);cmd=[str(bin.resolve())]
    p=process(cmd,b'1 2 3 10001 0\n',True);require(p.returncode==2 and not p.stdout,'trace cap')
    print('INTEROP2_TRACE_BOUND_PASS',lang)
   elif i==26:
    m=re.search(rb'(\n  s\.poll\(sp\([^\n]+\)\)\n)(  v0=t[0-9]+)',raw)
    require(m is not None,'mutation checkpoint anchor');mutants.append(('omit-mutation-checkpoint',m[0],b'\n'+m[2]))
   elif i==31:
    m=re.search(rb'(\n  t[0-9]+(?::=|=)child\([^\n]+\)\n)(  s\.poll\(sp\([^\n]+\)\)\n)(  v[0-9]+(?::=|=)t[0-9]+)',raw)
    require(m is not None,'post-call anchor');mutants.append(('omit-post-call-checkpoint',m[0],m[1]+m[3]))
   for name,old,new in mutants:
    modified=raw.replace(old,new,1)
    require(modified!=raw and not check(cases[i],modified,lang),(i,lang,name,'static check'))
    mf=out/('mutant.'+lang);mf.write_bytes(modified)
    if py:cmd=[sys.executable,str(mf)]
    else:bin=out/'mutant';go_build(mf,bin);cmd=[str(bin.resolve())]
    p=process(cmd,wire)
    require(p.returncode==0 and not p.stderr,(i,lang,name,'invalid mutant',p.stderr[:200]))
    ar=list(map(parse,p.stdout.splitlines()));require(len(ar)==len(expected),'mutant census')
    count=sum(not equal(a,b) for a,b in zip(ar,expected));require(count>0,(name,'survived'))
    print('INTEROP2_EXECUTED_SUPPLEMENTAL',lang,name,count)
 print('INTEROP2_SUPPLEMENTAL_PASS')
if __name__=='__main__':main()
