import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

CASES = ("edge-15", "edge-16", "edge-17", "edge-late-refusal", "work-1", "work-128", "large", "checksum-25000", "governed-12000")
MODES = ("plain", "eager", "repeat1", "repeat16")
BLOCKS = 11
probe = str(Path(sys.argv[1]).resolve(strict=True))
root = str(Path(sys.argv[2]).resolve(strict=True))
r = random.Random(18513099)
out = []
for block in range(BLOCKS):
    jobs = [(case,mode) for case in CASES for mode in MODES]
    r.shuffle(jobs)
    for case, mode in jobs:
        env = os.environ | {"SIC_CAPACITY_PROFILE_ROOT":root,"SIC_DOT_SYNTAX_CASE":case,"SIC_DOT_SYNTAX_MODE":mode}
        p = subprocess.run([probe,"-test.run=^$","-test.bench=^BenchmarkDotDelayedSyntax$",
                            "-test.benchtime=75ms","-test.count=1"],
                            env=env, text=True,capture_output=True,check=True,timeout=30)
        line = next((s for s in p.stdout.splitlines() if s.startswith("BenchmarkDotDelayedSyntax")), "")
        m = re.fullmatch(r"BenchmarkDotDelayedSyntax(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line.strip())
        if m is None: raise RuntimeError((case,mode,p.stdout,p.stderr))
        iterations,ns,byte,alloc = m.groups()
        out.append((case,mode,block,int(iterations),float(ns),int(byte),int(alloc)))
with Path("holdout-raw.csv").open("w",newline="") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(("case","mode","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    w.writerows(out)
for case in CASES:
    def v(mode,metric,block=None):
        return median(x[metric] for x in out if x[:2]==(case,mode) and (block is None or x[2]==block))
    for lane in ("eager","repeat1","repeat16"):
        d=[100*(v(lane,4,b)/v("plain",4,b)-1) for b in range(BLOCKS)]
        print(f"{case} {lane}: {v('plain',4)/1e6:.4f} -> {v(lane,4)/1e6:.4f} ms, "
              f"{median(d):+.2f}% paired, {sum(t<0 for t in d)}/{BLOCKS} wins; "
              f"{v('plain',5):.0f} -> {v(lane,5):.0f} B/op; "
              f"{v('plain',6):.0f} -> {v(lane,6):.0f} allocs/op")
    d=[100*(v("repeat16",4,b)/v("eager",4,b)-1) for b in range(BLOCKS)]
    print(f"{case} repeat16 vs eager: {median(d):+.2f}% paired, {sum(t<0 for t in d)}/{BLOCKS} wins")
