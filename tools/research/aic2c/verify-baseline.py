import hashlib,pathlib,subprocess,sys,stat
repo,copy=map(pathlib.Path,sys.argv[1:3])
rows=subprocess.check_output(['git','-C',str(repo),'ls-tree','-rz','5799f03faa4d7e4491b0a76b1af3b824d3070f25']).split(b'\0')
n=0
for row in rows:
 if not row:continue
 meta,path=row.split(b'\t',1);mode,kind,h=meta.split();p=copy/path.decode()
 assert kind==b'blob' and p.is_file() and not p.is_symlink()
 b=p.read_bytes(); assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==h.decode(),p
 assert bool(p.stat().st_mode&stat.S_IXUSR)==(mode==b'100755'),p
 n+=1
assert n==550
print('ALL_BASELINE_BLOBS_AND_MODES_PASS',n)
