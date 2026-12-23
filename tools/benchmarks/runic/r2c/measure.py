"""Paired, CPU-pinned Linux research matrix; no parallel test or build."""
import csv
import os
import statistics as st
import subprocess
import sys
from pathlib import Path

if len(sys.argv) != 6:
    raise SystemExit("usage: measure.py binary output cpu,cpu|auto blocks benchtime")
binary, output, cpu_arg, blocks_arg, benchtime = sys.argv[1:]
blocks = int(blocks_arg)
if blocks < 2:
    raise SystemExit("need a discarded warmup and at least one measured block")
allowed = sorted(os.sched_getaffinity(0))
cpus = [allowed[0], allowed[-1]] if cpu_arg == "auto" else [int(x) for x in cpu_arg.split(",")]
if len(cpus) != 2 or len(set(cpus)) != 2 or not set(cpus) <= set(allowed):
    raise SystemExit("need two allowed distinct CPUs")
out = Path(output)
out.mkdir(parents=True, exist_ok=False)
names = ["counter", "accum", "conditional", "local", "nested", "wide", "empty-refusal"]
counts = [0, 1, 10, 100, 512, 1000, 10000]
lanes = ["canonical-prepared", "runic-prepared", "canonical-fresh", "runic-fresh", "shadow"]
header = ["session", "cpu", "workload", "n", "outer_body", "inner_body", "budget", "steps", "block", "lane", "invocations", "ns_per_op", "bytes_per_op", "allocs_per_op"]
rows = []
with (out / "host.txt").open("w") as f:
    f.write(subprocess.check_output(["uname", "-sm"], text=True))
    f.write(next((s for s in Path("/proc/cpuinfo").read_text().splitlines() if s.startswith("model name")), "model unavailable") + "\n")
    f.write(f"Allowed CPUs {allowed}; selected {cpus}; GOMAXPROCS=1; PGO off; Go 1.26.4\n")
    f.write(f"Blocks {blocks} per cell per session (first discarded); benchtime={benchtime}\n")
for session, cpu in enumerate(cpus, 1):
    env = dict(os.environ, GOMAXPROCS="1", R2C_MATRIX="1", R2C_SESSION=str(session), R2C_BLOCKS=str(blocks))
    cmd = ["taskset", "-c", str(cpu), binary, "-test.run=^TestR2CMatrix$", "-test.v", "-test.count=1", "-test.benchtime=" + benchtime, "-test.timeout=20m"]
    with subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env=env, bufsize=1) as p, (out / f"session-{session}.log").open("w") as log:
        for line in p.stdout:
            log.write(line)
            log.flush()
            if line.startswith("R2C,"):
                parts = line.strip().split(",")[1:]
                if len(parts) != 13 or int(parts[0]) != session:
                    raise RuntimeError(line)
                raw = [int(parts[0]), cpu, parts[1], *map(int, parts[2:8]), parts[8], int(parts[9]), float(parts[10]), int(parts[11]), int(parts[12])]
                rows.append(raw)
            elif line.startswith("CELL ") or line.startswith("panic:") or line.startswith("--- FAIL"):
                print(line.rstrip(), flush=True)
        if p.wait():
            raise SystemExit(f"session {session} failed; see {out}/session-{session}.log")
index = {(r[0], r[2], r[3], r[8], r[9]): r for r in rows}
expected = {(s, w, n, b, l) for s in (1, 2) for w in names for n in counts for b in range(blocks) for l in lanes}
if len(rows) != len(expected) or set(index) != expected:
    raise SystemExit(f"missing/duplicate cells, got {len(rows)} expected {len(expected)}")
for name in names:
    with (out / f"raw-{name}.csv").open("w", newline="") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(header)
        w.writerows(r for r in rows if r[2] == name)
# No inferential independence claim: descriptive paired block ratios, range
# and MAD across pooled pairs, with per-session medians.
with (out / "summary.csv").open("w", newline="") as f:
    w = csv.writer(f, lineterminator="\n")
    w.writerow(["workload", "n", "outer_body", "inner_body", "steps", "base", "candidate", "base_ms", "candidate_ms", "median_paired_speedup", "min_speedup", "max_speedup", "median_abs_deviation", "wins", "pairs", "session1_speedup", "session2_speedup", "base_B_op", "candidate_B_op", "base_allocs_op", "candidate_allocs_op"])
    for name in names:
        for n in counts:
            for base, alt in [("canonical-prepared","runic-prepared"),("canonical-fresh","runic-fresh"),("canonical-fresh","shadow")]:
                pairs = [(index[s,name,n,b,base], index[s,name,n,b,alt]) for s in (1,2) for b in range(1,blocks)]
                x,y=zip(*pairs); ratio=[a[11]/b[11] for a,b in pairs]; med=st.median(ratio)
                row=[name,n,x[0][4],x[0][5],x[0][7],base,alt,round(st.median(a[11] for a in x)/1e6,6),round(st.median(b[11] for b in y)/1e6,6),round(med,4),round(min(ratio),4),round(max(ratio),4),round(st.median(abs(r-med) for r in ratio),4),sum(r>1 for r in ratio),len(ratio),round(st.median(ratio[:blocks-1]),4),round(st.median(ratio[blocks-1:]),4),st.median(a[12] for a in x),st.median(b[12] for b in y),st.median(a[13] for a in x),st.median(b[13] for b in y)]
                w.writerow(row)
print(f"Validated {len(rows)} rows across {len(names)*len(counts)} workloads/counts, two sessions.",flush=True)
