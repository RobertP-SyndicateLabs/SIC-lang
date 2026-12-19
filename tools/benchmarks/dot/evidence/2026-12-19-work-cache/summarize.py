import csv
from random import Random
from statistics import median
from collections import defaultdict
from pathlib import Path
import sys

samples = defaultdict(dict)
for row in csv.DictReader(Path(sys.argv[1]).open()):
    key = row["case"], row["mode"]
    block = int(row["block"])
    if block in samples[key]:
        raise SystemExit(f"duplicate block {key} {block}")
    samples[key][block] = float(row["ns_per_op"])
if len(samples) != 32 or any(set(v) != set(range(11)) for v in samples.values()):
    raise SystemExit("incomplete 8-case, 4-mode, 11-block dataset")
for case in sorted({name for name, _ in samples}):
    for a, b in (("work16", "repeat16"), ("work16", "plain")):
        d = [100 * (samples[case, a][i] / samples[case, b][i] - 1) for i in range(11)]
        rng = Random(201278)
        reps = sorted(median(rng.choices(d, k=len(d))) for _ in range(20000))
        print(f"{case:19} {a} vs {b:8} {median(d):+6.2f}%  ({reps[500]:+6.2f}%, {reps[19500]:+6.2f}%)  {sum(v < 0 for v in d)}/11 wins")
