"""Cross-target raw JSON lexical controls independent of the larger matrix."""
from pathlib import Path
from semantics import parse,verify
import json,sys,subprocess
cert=parse(Path(sys.argv[1]).read_bytes().splitlines()[0])
r=json.dumps(cert,separators=(",",":")).encode("ascii")
bad=[b"\xef\xbb\xbf"+r,r.decode().encode("utf-16le"),
     r.replace(b'"Reserved":0',b'"Reserved":0,"\\u0052eserved":0',1),
     r.replace(b'"Reserved":0',b'"Reserved":0e0',1),r.replace(b'"Reserved":0',b'"Reserved":NaN',1),
     r.replace(b'"Reserved":0',b'"Reserved":-0',1),r.replace(b'"File":"cov2-witness.sic"',b'"File":"cov2-witness.\xffsic"',1)]
for raw in bad:
 assert raw!=r
 try:ok=verify(parse(raw))
 except ValueError:ok=False
 assert not ok
 p=subprocess.run([sys.argv[2]],input=r+b"\n"+raw+b"\n",stdout=subprocess.PIPE,stderr=subprocess.PIPE)
 assert p.returncode==0 and p.stdout==b"false\n",(p.returncode,p.stdout,p.stderr)
print("STRICT_RAW_TRANSPORT_REJECT",len(bad))
