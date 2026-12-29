#!/usr/bin/env python3
"""Verify exact repository object identities and locator content, no writes."""
import csv, hashlib, subprocess, sys
from pathlib import Path
from collections import Counter
root=Path(sys.argv[1]).resolve()
here=Path(__file__).resolve().parent
pins={
 'b7e080f0e00a842ed3f044d5045fb80a47498fb8':'bacfb164c2b359230796e18a3aff9630d65ecaa2',
 '45229b60c515140a151c5415974532921fce74a8':'bfde8d10c3a6052c155a79d9867a2d03cf9251be',
}
def git(*a):return subprocess.check_output(['git','-C',str(root),*a])
for c,t in pins.items():
 assert git('rev-parse',c+'^{tree}').decode().strip()==t
 print('PIN',c,t)
for f in ['INVENTORY.csv','PRE_RUNIC_SOURCE_CATALOG.csv']:
 with (here/f).open(newline='') as stream: rows=list(csv.DictReader(stream))
 for r in rows:
  raw=git('show',r['evidence_commit']+':'+r['path'])
  assert hashlib.sha256(raw).hexdigest()==r['sha256'],r
  reachable=any(subprocess.run(['git','-C',str(root),'merge-base','--is-ancestor',r['evidence_commit'],tip],check=False).returncode==0 for tip in pins)
  assert reachable,r
 print(f,len(rows),dict(Counter(r.get('classification','source-only') for r in rows)))
print('CONSOLIDATION_SOURCE_LOCATORS_PASS')
