#!/usr/bin/env python3
import os,sys,pathlib,subprocess,json,re,hashlib
from translate import convert
args=sys.argv[1:]; exe=os.environ['IX_SIC']; ref=os.environ['IX_FROZEN']; log=os.environ['IX_ADAPT_LOG']
f=next((pathlib.Path(a) for a in args if a.endswith('.sic') and pathlib.Path(a).is_file()),None)
orig=f.read_bytes() if f else None
new=convert(orig.decode()).encode() if orig is not None else None
if orig==new: os.execv(exe,[exe,*args])
assert f and f.resolve().is_relative_to(pathlib.Path(os.environ['IX_TMP_PREFIX']).resolve()),f
data=sys.stdin.buffer.read() if args[0] in ('stream','stream-data-preview') else None
def run(bin):return subprocess.run([bin,*args],input=data,capture_output=True,timeout=60)
def norm(r):return (r.returncode,r.stdout,re.sub(rb'(?m)^.*?\.sic:\d+:\d+: ',b'<source>: ',r.stderr))
prior=run(ref) if args[0] in ('run','analyze','runic','runic-nested','runic-typed-research') else None
try:
 f.write_bytes(new);r=run(exe)
finally:f.write_bytes(orig)
match=norm(r)==norm(prior) if prior else None
row={'route':args[0],'old_sha256':hashlib.sha256(orig).hexdigest(),'new_sha256':hashlib.sha256(new).hexdigest(),'status':r.returncode,'stdout_sha256':hashlib.sha256(r.stdout).hexdigest(),'reference_match':match,'new_diag':norm(r)[2].decode(errors='replace') if r.returncode else '', 'prior_diag':norm(prior)[2].decode(errors='replace') if prior and prior.returncode else ''}
with open(log,'a') as out:out.write(json.dumps(row,ensure_ascii=True)+'\n')
sys.stdout.buffer.write(r.stdout);sys.stderr.buffer.write(r.stderr);sys.exit(r.returncode)
