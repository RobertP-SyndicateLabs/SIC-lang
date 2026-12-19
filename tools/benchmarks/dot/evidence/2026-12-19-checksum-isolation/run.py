import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w = Path(sys.argv[1]).resolve(strict=True)
seeds = ("default", "7", "23")
lanes = ("clean", "slots", "split")
cases = ("checksum-25000", "row-512")
blocks = 15
rng = random.Random(913884)
rows = []
for block in range(blocks):
    order = [(c, s, m) for c in cases for s in seeds for m in lanes]
    rng.shuffle(order)
    for case, seed, lane in order:
        binary = w / (lane if seed == "default" else f"{lane}-{seed}")
        env = os.environ | {"SIC_SLOT_MODE":"fast" if case == "row-512" and lane != "clean" else "base",
                            "SIC_SMALL_SENTINEL":case, "SIC_ROW_PROFILE_PHASE":"full", "SIC_ROW_PROFILE_LIMIT":"512"}
        bench = "BenchmarkDotSmallIntSentinel" if case == "checksum-25000" else "BenchmarkDotRowProfile"
        p = subprocess.run([str(binary), "-test.run=^$", "-test.bench=^"+bench+"$", "-test.benchtime=60ms"],
                           env=env, check=True, text=True, capture_output=True, timeout=30)
        line = next((v for v in p.stdout.splitlines() if v.startswith(bench)), "")
        match = re.fullmatch(bench+r"(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", line.strip())
        if not match:
            raise RuntimeError((case, lane, seed, p.stdout, p.stderr))
        it, ns, mem, alloc = match.groups()
        rows.append((case, seed, lane, block, int(it), float(ns), int(mem), int(alloc)))
with (w/"diagnosis/layout-raw.csv").open("w", newline="") as f:
    writer = csv.writer(f, lineterminator="\n")
    writer.writerow(("case","seed","lane","block","iterations","ns_per_op","bytes_per_op","allocs_per_op"))
    writer.writerows(rows)
data = {r[:4]:r[5:] for r in rows}
for case in cases:
    for seed in seeds:
        print(case,seed, "; ".join(f"{m}: {median(data[case,seed,m,i][0] for i in range(blocks))/1e6:.3f} ms / {median(data[case,seed,m,i][2] for i in range(blocks))} allocs" for m in lanes))
        for left,right in (("slots","clean"),("split","clean"),("split","slots")):
            d=[100*(data[case,seed,left,i][0]/data[case,seed,right,i][0]-1) for i in range(blocks)]
            br=random.Random(640221)
            ci=sorted(median(br.choices(d,k=blocks)) for _ in range(20000))
            print(f"  {left} vs {right}: {median(d):+.2f}% [{ci[500]:+.2f}%, {ci[19500]:+.2f}%], {sum(v < 0 for v in d)}/{blocks} wins")
