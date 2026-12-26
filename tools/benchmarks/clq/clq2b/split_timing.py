import pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1])
manifest=[]
for f in sorted(list(p.glob('timing-[12].csv'))+list(p.glob('fresh-[12].csv'))):
 raw=f.read_bytes();manifest.append(f'{hashlib.sha256(raw).hexdigest()}  {f.name}')
 header,*lines=raw.splitlines(keepends=True)
 part=[header];sz=len(header);i=0;paths=[]
 for line in lines:
  if sz+len(line)>14500:
   dst=f.with_name(f'{f.stem}.part-{i:02}.csv');dst.write_bytes(b''.join(part));paths.append(dst);i+=1;part=[header];sz=len(header)
  part.append(line);sz+=len(line)
 if len(part)>1:
  dst=f.with_name(f'{f.stem}.part-{i:02}.csv');dst.write_bytes(b''.join(part));paths.append(dst)
 reconstructed=header+b''.join(q.read_bytes().split(b'\n',1)[1] for q in paths)
 assert reconstructed==raw
 f.unlink()
(p/'TIMING_SHA256SUMS.txt').write_text('\n'.join(manifest)+'\n')
print('Raw timing chunks reassemble byte-for-byte')
