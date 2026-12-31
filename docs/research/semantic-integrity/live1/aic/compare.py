#!/usr/bin/env python3
import json,pathlib,sys

def read(p):
 rows=list(map(json.loads,pathlib.Path(p).read_text().splitlines()))
 assert len(rows)==175
 for row in rows:
  for k in ('baseline_commit','baseline_tree','manifest_sha256'):row['response'].pop(k,None)
 return rows
assert read(sys.argv[1])==read(sys.argv[2])
print('LIVE1_AIC_HISTORICAL_PASS 175 exact normalized rows (three rebound identity fields removed)')
