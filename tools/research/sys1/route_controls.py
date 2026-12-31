#!/usr/bin/env python3
import pathlib,subprocess,sys
sic,base,repo,out=map(lambda x:pathlib.Path(x).resolve(),sys.argv[1:]);out.mkdir()
def check(argv,stdin=None):
 return subprocess.run([str(x) for x in argv],input=stdin,capture_output=True,timeout=15)
stream=(repo/'examples/stream_sum.sic').read_text()
old=out/'old.sic';old.write_text(stream)
input=b'{"amount":2}\n{"amount":3}\n'
for bin in (base,sic):
 r=check([bin,'stream',old],input)
 assert r.returncode==0 and r.stdout==b'5\n',r
p=out/'unsupported.sic'
p.write_text(stream.replace('SIGIL sum BE EXTRACT','SIGIL wire BE OCTETS("00")\n    SIGIL sum BE EXTRACT',1))
r=check([sic,'analyze','--canonical',p]);assert r.returncode==0,r
r=check([sic,'stream',p],b'invalid json\n')
assert r.returncode and not r.stdout and b'stream profile excludes WORK Accumulate' in r.stderr,r
p.write_text((pathlib.Path(__file__).parent/'monitor.sic').read_text().replace('SIGIL threshold BE 300000','SIGIL wire BE OCTETS("00")\n    SIGIL threshold BE 300000'))
r=check([sic,'renewal-preview',p])
assert r.returncode and b'renewal preview' in r.stderr and b'free memory' not in r.stdout,r
print('SYS1_ROUTE_CONTROLS_PASS stream parity, unsupported byte stream pre-input refusal, renewal refusal')
