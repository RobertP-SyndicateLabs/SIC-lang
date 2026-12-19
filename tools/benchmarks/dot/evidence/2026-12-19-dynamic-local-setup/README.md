# Dynamic vs. asynchronous setup for indexed locals

A standalone pre-Runic model reuses the [guarded live slot
probe](../2026-12-19-indexed-local-reads/README.md). Each simulated row
creates six ordinary bindings, reads 30 references, and checks an
exact sum. The baseline uses the ordinary SIC name-based storage.
The other lanes run the same baseline for the first 16 rows, then
prepare the same immutable reference-to-slot plan either inline or
in one background worker. The worker sees only the synthetic
declarations/use sites. Delivery is nonblocking at row boundaries;
until it arrives a fresh ordinary table is used. The model includes
joining the worker at exit, including on its simulated stop path.
All timings include per-run setup and fresh per-row storage and writes.

This is **not** the 512-row capacity manuscript and does not
implement a canonical proof pass, observation handling, or
real interpreter checkpoints. The model checks exact outputs and
fixed poll counts at simulated stop points including just before
and after the threshold; it refuses invalid/ambiguous plans.
The six locals are ordinary and unmarked; each read still checks
its marker result. No maintained source is modified.

EPYC 9V74, Linux AMD64, Go 1.26.4. Thirteen shuffled paired blocks
with the same two logical CPUs available and GOMAXPROCS either one
or two. No Android timing. The switch rate measures the share of
benchmark invocations that ever used a plan. First row is averaged
within each invocation batch, then summarized by its block median.

```sh
taskset -c 4,5 bash tools/benchmarks/dot/evidence/2026-12-19-dynamic-local-setup/reproduce.sh
```

## Results and decision

| Mode | 64 rows, one thread | 512 rows, one thread | 64 rows, two threads | 512 rows, two threads |
|---|---:|---:|---:|---:|
| Normal | 58.71 us | 466.40 us | 61.38 us | 485.69 us |
| Dynamic, inline | 41.91 us | 278.55 us | 42.01 us | 285.18 us |
| Dynamic, background | 58.12 us | 474.83 us | 86.51 us | 398.93 us |

Inline used the indexed path from row 17 and beat normal in all
13 paired blocks for medium and large batches on both settings.
For 512 rows, paired time fell about 38% on both thread counts;
modeled allocation count fell from 4,609 to 3,618. These gains
include differences in the scratch storage/writes, not just the
cost of generating the plan.

The single-thread background lane typically failed to start
using its plan while the model was running (median switch fraction
rounded to 0%); two threads improved delivery but activated around
row 96 on the 512-row test and still took 31.53% longer than inline
in paired blocks. No 8-row run built a plan; its comparisons to
normal were inconclusive. Boundary and focused race tests passed.

**Pick dynamic inline for the first actual policy prototype.**
Then investigate a reusable or earlier background plan only if a
measured setup cost or reusable opportunity is large enough.
Use the same clean-runtime, WORK and checksum controls rather than
promoting this model as a SIC-Lang speedup. Runtime and main are
unchanged.
