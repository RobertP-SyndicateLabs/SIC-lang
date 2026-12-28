"""Deliberate proof/model faults and wire alterations; all disposable."""
import os,pathlib,shutil,subprocess,sys
work=pathlib.Path(sys.argv[1]).resolve()
evidence=pathlib.Path(sys.argv[2]).resolve()
here=pathlib.Path.cwd()
work.mkdir()
orig=(here/'FV1bSource.lean').read_text()
faults={
 'omit-source-identity':('if src = render s then some s else none','if True then some s else none'),
 'omit-ast-identity':('some s => decide (w = model s)','some _ => true'),
 'wrong-subtraction':('| .minus => .sub','| .minus => .add'),
 'wrong-coordinate':('span (206+start) 12 (12+start)','span (207+start) 12 (12+start)'),
}
for name,(old,new) in faults.items():
    assert orig.count(old)==1
    lane=work/name;lane.mkdir()
    shutil.copy(here/'FV1a.olean',lane/'FV1a.olean')
    (lane/'FV1bSource.lean').write_text(orig.replace(old,new))
    r=subprocess.run(['lean','-j1','-M1400','-o','Fault.olean','FV1bSource.lean'],cwd=lane,env={**os.environ,'LEAN_PATH':'.'},capture_output=True,text=True)
    log=r.stdout+r.stderr
    (evidence/f'negative-proof-{name}.log').write_text(log)
    assert r.returncode!=0 and 'error:' in log,name
    assert not (lane/'Fault.olean').exists(),name
    print('FV1B_PROOF_MUTATION_REJECTED',name)
# first row positive, second row positive with distinct AST.
rows=(evidence/'go-admission.tsv').read_text().splitlines()
original=rows[0].split('\t'); other=rows[1].split('\t')
assert original[4]=='true' and other[4]=='true'
wire=original[3]
parts=wire.split('|')
controls={
 'stale-source':(1,other[1]), # different valid source, unchanged actual AST
 'stale-work':(3,other[3]),
 'wrong-span':(3,'999,'+wire.split(',',1)[1]),
 'wrong-ref':(3,wire.replace('capacity','demand')),
 'missing-node':(3,'|'.join(parts[:-1])),
 'trailing-node':(3,wire+'|'+parts[-1]),
 'wrong-hex':(1,'zz'+original[1][2:]),
 'empty-wire':(3,'_'),
}
for name,(field,value) in controls.items():
    assert value!=original[field],name
    altered=original.copy();altered[field]=value
    lane=work/name;lane.mkdir()
    (lane/'input.tsv').write_text('\t'.join(altered)+'\n')
    (lane/'run.tsv').write_text('')
    r=subprocess.run(['lean','-j1','-M1800','--run','FV1bBridge.lean',str(lane/'input.tsv'),str(lane/'run.tsv'),str(lane/'a.tsv'),str(lane/'r.tsv')],cwd=here,env={**os.environ,'LEAN_PATH':'.'},capture_output=True,text=True)
    log=r.stdout+r.stderr
    # remove incidental path, if included; diagnostics otherwise exact
    log=log.replace(str(lane),'<disposable>')
    (evidence/f'negative-wire-{name}.log').write_text(log)
    assert r.returncode!=0 and ('structured certificate mismatch' in log or 'bad hex' in log), (name,log)
    print('FV1B_WIRE_MUTATION_REJECTED',name)
print('FV1B_NEGATIVES_PASS',len(faults),len(controls))
