#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1])/'raw.jsonl';b=p.read_bytes();parts=[];chunk=bytearray()
for line in b.splitlines(keepends=True):
 if len(chunk)+len(line)>90000:parts.append(bytes(chunk));chunk.clear()
 chunk.extend(line)
if chunk:parts.append(bytes(chunk))
assert b==b''.join(parts)
for i,part in enumerate(parts):(p.parent/(p.name+f'.part-{i:02d}')).write_bytes(part)
p.unlink()
