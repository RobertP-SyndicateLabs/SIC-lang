#!/usr/bin/env python3
"""Independent evidence recount and exact reference reconciliation."""
from pathlib import Path
import gzip,hashlib,re,collections,sys
ref=Path(__file__).resolve().parent/'evidence'
e=Path(sys.argv[1]) if len(sys.argv)>1 else ref
def data(p):
 return p.read_bytes() if p.exists() else gzip.decompress(Path(str(p)+'.gz').read_bytes())
a=data(e/'lean-modeled.tsv');b=data(e/'go-observed.tsv')
assert a==b==data(ref/'lean-modeled.tsv')
rows=a.splitlines();assert len(rows)==1008
keys=set()
status=collections.Counter();events=collections.Counter()
for row in rows:
 fields=row.split(b'\t')
 assert len(fields)==8
 label,budget,poll,disposition,val,steps,polls,trace=fields
 keys.add((label,budget,poll))
 assert 0<=int(budget)<=6 and 0<=int(poll)<=11
 status[disposition.split(b'@')[0].decode()]+=1
 evs=trace.split(b';')
 events.update(x[:1].decode() for x in evs)
 assert sum(x.startswith(b'P@') for x in evs)==int(polls)
 assert sum(x.startswith(b'C@') for x in evs)==int(steps)
 assert int(steps)<=int(budget)
 assert evs[-1].startswith(b'H@') if disposition==b'ok' else evs[-1].startswith(b'F@')
 assert sum(x.startswith(b'H@') for x in evs)==(disposition==b'ok')
assert len(keys)==1008
assert status=={'C1-R001-budget':408,'host-cancel':84,'C1-R018':456,'ok':36,'C1-R001-ceiling':24}
assert events=={'P':4686,'F':972,'C':1824,'M':72,'R':54,'H':36}
axioms=[]
for file in ['lean-kernel.log','lean-prefix.log','lean-expr-proof.log']:
 text=(e/file).read_text()
 assert 'error:' not in text
 for name,deps in re.findall(r"'(SIC\.FV1a\.[^']+)' depends on axioms: \[([^\]]+)\]",text):
  assert set(deps.split(', ')) <= {'propext','Classical.choice','Quot.sound'}
  axioms.append(name)
 assert 'sorryAx' not in text and '_native' not in text
assert len(axioms)==len(set(axioms))==26
for module in ['FV1a.lean','FV1aPrefix.lean','FV1aExprProofs.lean','FV1aAudit.lean','FV1aRun.lean']:
 text=(ref.parent/module).read_text()
 assert not re.search(r'(?m)^\s*(axiom|unsafe|sorry|admit)\b|\bnative_decide\b|debug\.skipKernelTC',text)
assert 'FV1A_UNINSTRUMENTED_PASS 1008' in (e/'go-clean.log').read_text()
assert 'FV1A_ACTUAL_TRACE cases=1008' in (e/'go-trace.log').read_text()
assert 'checked 1731 declarations' in (e/'lean4lean-export.log').read_text()
print('FV1A_EVIDENCE_MATCH: rows=1008 proof_declarations=26 events=7644')
print('trace_sha256='+hashlib.sha256(a).hexdigest())
print('outcomes',dict(status))
print('events',dict(events))
