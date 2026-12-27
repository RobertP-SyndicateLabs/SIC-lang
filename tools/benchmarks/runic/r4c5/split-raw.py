#!/usr/bin/env python3
"""Split oversized exact raw text files on line boundaries for archival."""
from pathlib import Path
import sys
root=Path(sys.argv[1])
for p in sorted(root.glob('*-session-*.txt')):
 b=p.read_bytes()
 if len(b)<=95000:continue
 chunks=[];part=bytearray()
 for line in b.splitlines(keepends=True):
  if len(part)+len(line)>95000:
   chunks.append(bytes(part));part.clear()
  part.extend(line)
 if part:chunks.append(bytes(part))
 assert b==b''.join(chunks)
 for i,part in enumerate(chunks): (root/(p.name+f'.part-{i:02d}')).write_bytes(part)
 p.unlink()
