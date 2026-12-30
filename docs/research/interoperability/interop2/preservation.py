"""Verify every tracked baseline file and sole test-overlay addition."""
import pathlib,tarfile,subprocess,sys
repo,src=sys.argv[1:]
root=pathlib.Path(src);base='540cd017fc7090c27f6e1944537b5027230982f7'
p=subprocess.Popen(['git','-C',repo,'archive',base],stdout=subprocess.PIPE)
count=0;paths=set()
with tarfile.open(fileobj=p.stdout,mode='r|') as t:
 for m in t:
  if m.isfile():
   f=root/m.name;assert f.is_file() and f.read_bytes()==t.extractfile(m).read(),m.name;paths.add(m.name);count+=1
assert p.wait()==0
extra={str(f.relative_to(root)) for f in root.rglob('*') if f.is_file()}-paths
assert extra=={'compiler/interop2_witness_test.go'},extra
print('INTEROP2_SOURCE_PRESERVATION_PASS tracked_files',count,'only_overlay',','.join(sorted(extra)))
