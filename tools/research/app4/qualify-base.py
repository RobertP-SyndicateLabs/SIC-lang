#!/usr/bin/env python3
import json,subprocess,sys,time
from pathlib import Path
sic=Path(sys.argv[1]).resolve()
src=Path(sys.argv[2]).resolve()
out=Path(sys.argv[3]).resolve()
def run(cmd):
    t=time.monotonic()
    p=subprocess.run([str(sic),*cmd],cwd=src,text=True,capture_output=True,timeout=15)
    return {"args":cmd,"status":p.returncode,"stdout":p.stdout,"stderr":p.stderr,"elapsed_seconds":round(time.monotonic()-t,3)}
rows=[run(["analyze","--canonical","monitor.sic"]),run(["analyze","--canonical","ordinary.sic"]),run(["run","--observe","ordinary.sic"])]
out.write_text(json.dumps(rows,indent=2)+"\n")
assert rows[0]["status"]==1 and "C1-P001" in rows[0]["stderr"]
assert rows[1]["status"]==0
assert rows[2]["status"]==1 and "C1-R020" in rows[2]["stderr"] and "MONITOR COMPLETE" not in rows[2]["stdout"] and "RECOMMEND" not in rows[2]["stdout"]
print("APP4_MAINTAINED_BASE_REFUSAL_PASS")
