import json,os,random,statistics as s,subprocess
from pathlib import Path
r=random.Random(71511)
out=[]
for block in range(13):
    for mode in r.sample(["typed-live","batched-live"],2):
        ev=os.environ|dict(SIC_TANDEM_MODE=mode,SIC_TANDEM_COUNT="1",SIC_TANDEM_WORKERS="1",SIC_TANDEM_SAMPLES="5")
        p=subprocess.run(["./probe","-test.run=^TestDotTandemTimingLane$","-test.count=1"],env=ev,capture_output=True,text=True,check=True,timeout=10)
        a=json.loads(next(x[6:] for x in p.stdout.splitlines() if x.startswith("TIMED=")))
        assert len(a)==5
        out.extend(dict(block=block,mode=mode,ns=ns) for ns in a)
def m(mode, i=None):
    return s.median(x["ns"]/1e6 for x in out if x["mode"]==mode and (i is None or x["block"]==i))
d=[100*(m("batched-live",i)/m("typed-live",i)-1) for i in range(13)]
print(f"Live only (1 ledger): typed {m('typed-live'):.3f} ms, batched variant fallback {m('batched-live'):.3f} ms; paired {s.median(d):+.2f}%, {sum(z<0 for z in d)}/13 wins")
Path("live-rerun-raw.json").write_text(json.dumps(out,indent=1))
