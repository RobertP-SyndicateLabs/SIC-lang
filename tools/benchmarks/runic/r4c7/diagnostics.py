#!/usr/bin/env python3
# Reconcile only disposable overlay source inventory. Never change review
# meaning, recovery class, or the maintained repository metadata.
import collections, hashlib, json, pathlib, subprocess, sys
root=pathlib.Path(sys.argv[1])
r=root/'docs/language-design/H60_DIAGNOSTIC_REGISTRY.json'
s=root/'docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json'
before=json.loads(r.read_text())
contract=json.loads(s.read_text())
r.write_bytes(subprocess.check_output(['go','run','./tools/diagnostic_registry','-root','.'],cwd=root))
after=json.loads(r.read_text())
assert len(before['identities'])==len(after['identities'])==53
for prior,next in zip(before['identities'],after['identities']):
    assert (prior['code'],prior['family'])==(next['code'],next['family'])
    a=collections.Counter((x['file'],x.get('constant','')) for x in prior['source_references'])
    b=collections.Counter((x['file'],x.get('constant','')) for x in next['source_references'])
    if prior['code']=='C1-R018':
        
        for name in ('r3c1_evaluator.go','r4c_evaluator.go','r4c4_evaluator.go','r4c6_evaluator.go'):
            a[('compiler/'+name,'')]+=1
    assert a==b,prior['code']
    old=[x for x in prior['source_references'] if x['file']!='compiler/canonical_bridge.go']
    new=[x for x in next['source_references'] if x['file'] not in ('compiler/canonical_bridge.go','compiler/r3c1_evaluator.go','compiler/r4c_evaluator.go','compiler/r4c4_evaluator.go','compiler/r4c6_evaluator.go')]
    assert old==new,prior['code']
for entry,identity in zip(contract['identities'],after['identities']):
    assert entry['code']==identity['code']
    expected=entry['source_reference_count']+(4 if entry['code']=='C1-R018' else 0)
    assert expected==len(identity['source_references'])
    entry['source_reference_count']=expected
digest=lambda path:hashlib.sha256(path.read_bytes()).hexdigest()
for path,value in contract['source_sha256'].items():
    if path!='compiler/canonical_bridge.go':assert digest(root/path)==value,path
contract['source_sha256']['compiler/canonical_bridge.go']=digest(root/'compiler/canonical_bridge.go')
for name in ('r3c1_evaluator.go','r4c_evaluator.go','r4c4_evaluator.go','r4c6_evaluator.go'):
    contract['source_sha256']['compiler/'+name]=digest(root/'compiler'/name)
contract['source_sha256']=dict(sorted(contract['source_sha256'].items()))
contract['source_registry_sha256']=digest(r)
s.write_text(json.dumps(contract,indent=2)+'\n')
print('SCRATCH_DIAGNOSTIC_RECONCILIATION: 53 identical identities/families; exactly four additional C1-R018 source reference; meanings and recovery rules unchanged')
