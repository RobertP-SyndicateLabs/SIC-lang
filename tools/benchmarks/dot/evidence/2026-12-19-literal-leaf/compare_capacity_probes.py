"""Match capacity outcomes and time the same manuscript through two builds."""
import csv
import importlib.util
import json
from pathlib import Path
import random
import statistics
import sys

sys.dont_write_bytecode = True
d = Path(__file__).resolve().parent.parent / "2026-12-19-capacity-policy"
spec = importlib.util.spec_from_file_location("capacity", d / "run_capacity.py")
driver = importlib.util.module_from_spec(spec)
spec.loader.exec_module(driver)
probes = dict(zip(("baseline","candidate"),[str(Path(p).resolve(strict=True)) for p in sys.argv[1:]]))
if tuple(probes)!=("baseline","candidate"):
    raise SystemExit("usage: compare_capacity_probes.py BASELINE CANDIDATE")
raws = driver.corpus()
template = (d / "scaled.sic.in").read_text()
def case(name, cancel=False, poll=0):
    raw = raws[name]
    return {"Name":name,"Raw":raw,"Source":template.replace("@INPUT@",json.dumps(raw)),"Cancel":cancel,"Poll":poll}

checked = [case(n) for n in raws]+[case("large",cancel=True)]+[case("large",poll=x) for x in (3500,9000)]
ref, cand = (driver.go_call(p,"sic-scaled",checked) for p in probes.values())
driver.require(ref==cand,"differential: output/status/diagnostic mismatch")
for name,row in zip(raws,ref):
    driver.require((row["Status"],row["Output"])==driver.oracle(raws[name]),("oracle mismatch",name,row))
for row in ref[len(raws):]:
    driver.require(row["Status"]=="canceled" and not row["Output"],("lifetime mismatch",row))
print(f"Capacity differential: {len(raws)} policy cases and 3 cancellation cases, exact outcomes",flush=True)

cases = ("small","medium","large","late-wide-denial")
r = random.Random(204479213)
samples=[]
for block in range(15):
    jobs=[(name,lane) for name in cases for lane in probes]
    r.shuffle(jobs)
    for name,lane in jobs:
        row=driver.go_call(probes[lane],"sic-scaled",[case(name)],7)[0]
        driver.require((row["Status"],row["Output"])==driver.oracle(raws[name]),("timed outcome mismatch",name,lane,row))
        ns=row["Ns"]
        driver.require(len(ns)==7 and all(type(x) is int and x>0 for x in ns),("invalid timings",name,lane,ns))
        samples.extend((name,lane,block,x) for x in ns)
with Path("capacity-leaf-raw.csv").open("w",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(("case","lane","block","ns"))
    writer.writerows(samples)
for name in cases:
    def median(lane,block=None):
        return statistics.median(x for n,l,b,x in samples if n==name and l==lane and (block is None or b==block))
    diffs=[100*(median("candidate",b)/median("baseline",b)-1) for b in range(15)]
    print(f"{name}: {median('baseline')/1e6:.3f} -> {median('candidate')/1e6:.3f} ms; "
          f"{statistics.median(diffs):+.2f}% paired; {sum(x<0 for x in diffs)}/15 wins")
