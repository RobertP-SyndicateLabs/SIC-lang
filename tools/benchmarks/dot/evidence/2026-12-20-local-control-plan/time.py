import csv
import os
from pathlib import Path
import random
import re
from statistics import median
import subprocess
import sys

w = Path(sys.argv[1]).resolve(strict=True)
clean = {k: v for k, v in os.environ.items() if not k.startswith("SIC_DOT_")}
settings = {"baseline": ("base", "0"), "off": ("trial", "0"), "on": ("trial", "1")}
def run(lane, args, extra=None):
    binary, enabled = settings[lane]
    return subprocess.run([str(w / f"{binary}.test"), *args],
                          env=clean | {"SIC_DOT_ROW_CONTROL": enabled} | (extra or {}),
                          capture_output=True, check=True, text=True, timeout=30).stdout

reference = None
for lane in settings:
    s = run(lane, ["-test.run=^TestH8GSourceFingerprints$", "-test.v"])
    rows = [q for q in s.splitlines() if q.startswith("SOURCE_PARITY ")]
    if len(rows) != 36 or (reference is not None and rows != reference):
        raise RuntimeError((lane, "source execution fingerprints differ", rows))
    reference = rows
print("36 source execution fingerprints match across all three lanes", flush=True)
work = {
    "policy-full": ("BenchmarkDotRowProfile", "full"),
    "policy-prepared": ("BenchmarkDotRowProfile", "prepared"),

    "checksum-25000": ("BenchmarkDotSmallIntSentinel", "full"),
    "governed-12000": ("BenchmarkDotSmallIntSentinel", "full"),
}
pairs = {}
blocks = 23
confirm = len(sys.argv) > 2 and sys.argv[2] == "--confirm"
rng = random.Random(107238 if confirm else 167504)
with (w / ("control-confirm.csv" if confirm else "control-timing.csv")).open("w", newline="") as f:
    writer = csv.writer(f, lineterminator="\n")
    writer.writerow(("block", "workload", "lane", "iterations", "ns/op", "B/op", "allocs/op"))
    for b in range(-1, blocks):
        order = [(case, lane) for case in work for lane in settings]
        rng.shuffle(order)
        for case, lane in order:
            bench, phase = work[case]
            s = run(lane, ["-test.run=^$", f"-test.bench=^{bench}$", "-test.benchtime=65ms"],
                    dict(SIC_ROW_PROFILE_PHASE=phase, SIC_ROW_PROFILE_LIMIT="512", SIC_SMALL_SENTINEL=case))
            m = re.search(rf"^{bench}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$", s, re.M)
            if not m:
                raise RuntimeError((case, lane, s))
            n, ns, byte, alloc = m.groups()
            if b >= 0:
                writer.writerow((b, case, lane, n, ns, byte, alloc))
                pairs[b, case, lane] = float(ns)

for case in work:
    results = {lane: [pairs[b, case, lane] for b in range(blocks)] for lane in settings}
    print(case + ": " + "; ".join(f"{lane} {median(x)/1e6:.3f} ms" for lane, x in results.items()))
    for trial, reference in (("on", "off"), ("on", "baseline"), ("off", "baseline")):
        ds = [100 * (a / b - 1) for a, b in zip(results[trial], results[reference])]
        rng = random.Random(13928)
        ci = sorted(median(rng.choices(ds, k=blocks)) for _ in range(10000))
        print(f"  {trial} vs {reference}: {median(ds):+.2f}% [{ci[250]:+.2f}%, {ci[9750]:+.2f}%], {sum(d < 0 for d in ds)}/{blocks} wins")
