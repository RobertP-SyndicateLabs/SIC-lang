"""Bind source, admitted numeric records, helper templates and exact source artifacts.
Certificate digest identities do not prove an external executable or its environment."""
import sys, hashlib, json
from pathlib import Path
from semantics import parse,verify
from artifact_check import check
HERE=Path(__file__).resolve().parent
h=lambda b:hashlib.sha256(b).hexdigest()
def main():
 bundles,artifacts=map(Path,sys.argv[1:])
 for raw in bundles.open("rb"):
  cert=parse(raw)
  if not verify(cert):raise ValueError("source/record admission")
  base=artifacts/f"program{cert['id']:02}"
  for lang in ("py","go"):
   data=base.with_suffix("."+lang).read_bytes()
   if not check(cert,data,lang):raise ValueError("artifact admission")
   result={"baseline":"f9963d434850457e7fa5917676a0bee28cb27471","profile":"interop1-fixed-two-work-integer-v1",
      "id":cert["id"],"source_sha256":h(cert["source"].encode("ascii")),
      "certificate_sha256":h(raw.rstrip(b"\n")),"artifact_language":lang,"artifact_sha256":h(data),
      "runtime_template_sha256":h((HERE/("runtime.py.in" if lang=="py" else "runtime.go.in")).read_bytes())}
   print(json.dumps(result,sort_keys=True,separators=(",",":")))
if __name__=="__main__":main()
