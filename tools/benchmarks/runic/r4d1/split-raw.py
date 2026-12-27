from pathlib import Path
import sys
root=Path(sys.argv[1])
for p in sorted(root.glob('*-session-*.txt')):
 data=p.read_bytes()
 if len(data)<=95000:continue
 chunks=[];part=bytearray()
 for line in data.splitlines(keepends=True):
  if len(part)+len(line)>95000:chunks.append(bytes(part));part.clear()
  part.extend(line)
 if part:chunks.append(bytes(part))
 assert data==b''.join(chunks)
 for i,b in enumerate(chunks):(root/(p.name+f'.part-{i:02d}')).write_bytes(b)
 p.unlink()
