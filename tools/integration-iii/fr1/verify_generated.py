"""Require all named seed subtests and exact reported counts; preserve raw logs."""
from pathlib import Path
import re
import sys

root = Path(sys.argv[1])
totals = []
for start, count, filename in [
    (0, 256, "generated-0-255.txt"),
    (256, 4096, "generated-256-4351.txt"),
]:
    text = (root / filename).read_text()
    pattern = (r"GENERATED_DIFFERENTIAL start=(\d+) seeds=(\d+) distinct_manuscripts=(\d+) "
               r"full_outcomes_ceiling_refusals=(\d+) fingerprint_and_API_comparisons=(\d+) "
               r"nested_nonempty=(\d+) comparisons=\[([\d ]+)\]")
    rows = re.findall(pattern, text)
    if len(rows) != 1:
        raise SystemExit(f"{filename}: missing/duplicate summary")
    begin, n, distinct, refusals, comparisons, nested, bins = rows[0]
    begin, n, distinct, refusals, comparisons, nested = map(
        int, (begin, n, distinct, refusals, comparisons, nested))
    coverage = [int(x) for x in bins.split()]
    seeds = [int(x) for x in re.findall(
        r"^\s*--- PASS: TestRunicGeneratedDifferential/seed-(\d+) \(", text, re.M)]
    if not (begin == start and n == distinct == count and comparisons == n * 14
            and 0 < refusals < n and 0 < nested <= n
            and len(coverage) == 6 and all(coverage) and sum(coverage) == n
            and sorted(seeds) == list(range(start, start + count))
            and re.search(r"^--- PASS: TestRunicGeneratedDifferential \(", text, re.M)):
        raise SystemExit(f"{filename}: incomplete generated replay")
    totals.append(comparisons)
    print(f"GENERATED_REPLAY_PASS start={start} seeds={n} distinct={distinct} "
          f"ceiling_refusals={refusals} comparisons={comparisons} nested={nested} "
          f"comparison_coverage={coverage}")
if sum(totals) != 60928:
    raise SystemExit("aggregate generated count mismatch")
print("GENERATED_DISJOINT_SEED_REPLAY_PASS seeds=4352 comparisons=60928")
