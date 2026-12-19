import os
from pathlib import Path
import re
import subprocess
import sys

d=Path(__file__).resolve().parent
source=Path(sys.argv[1]).resolve(strict=True)
work=Path(sys.argv[2]).resolve(strict=True)
original=(d.parent/"2026-12-18-cumulative"/"policy.go").read_text().split("\nfunc main() {",1)[0]
original=re.sub(r'(?m)^\s*"(bytes|fmt|io|os)"\n','\n',original)
start=original.index("\tdecoder := json.NewDecoder")
end=original.index("\tbatch, ok :=",start)
original=original[:start]+'''	parsed, valid := parseCapacity(raw)
	if !valid { return nil, "invalid_json" }
'''+original[end:]
main=work/"capacity-main.go"
ref=work/"capacity-reference.go"
main.write_text((d/"capacity.go.in").read_text())
ref.write_text(original)
env=os.environ.copy()
subprocess.run(["go","build","-buildvcs=false","-o",str(work/"probe"),str(main),str(ref)],cwd=source,env=env,check=True)
