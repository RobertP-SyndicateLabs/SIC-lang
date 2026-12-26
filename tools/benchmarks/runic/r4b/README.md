# Runic R.4b — verified micro-block research

An isolated direct stack-block experiment on merged Integration I. This
directory does not add a production executor or public encoding. The original
admitted plan, structural/cycle audit, source correspondence and exact
regeneration remain mandatory. See [REPORT.md](REPORT.md).

- `blocks.go.txt`: producer, independently written map expansion checker,
  private-copy installation and research preparation.
- `evaluate.go.txt`: generated direct evaluator from unchanged reference
  plus 11 short block forms; `overlay.py` generates it from the pinned
  source. `adapter.diff` records scratch-only invocation routing.
- `qualification.go.txt`: canonical/reference/block differential and actual
  preview API checks, ownership, invalid projections, live cancellation.
- `trace.py` + `trace.go.txt`: separately built instrumentation of actual
  evaluator slot lifetime and dispatch, including exact archive replay.
  `negative.py` deliberately damages two runtime obligations in disposable
  trace code and requires actual oracle disagreement.
- `measurement.go.txt`: trace-free complete prepared/fresh/preparation
  timing, canonical and generic controls, identical generic noise lane.
- `diagnostics.py`: scratch-only metadata reconciliation of one additional
  existing diagnostic source reference and shifted line positions.
- `results/`: raw correctness, timing and allocation evidence; `summarize.py`
  verifies unique paired keys, balanced order and computes exploratory
  within-session bootstrap intervals.
- `SHA256SUMS`: exact archive inventory (excluding itself).

From a repository checkout containing both this stage and its pinned
ancestors, with Go 1.26.4 and Python 3, run:

```sh
bash tools/benchmarks/runic/r4b/reproduce.sh "$(pwd)"
# Optional trace-free timing on an isolated Linux host (CPU 0/1 available):
SIC_R4B_MEASURE=1 bash tools/benchmarks/runic/r4b/reproduce.sh "$(pwd)"
```

The script creates a disposable work directory and never mutates refs or
maintained source. Timing requires CPU pinning and no competing benchmark
campaigns. Android ARM64 has not been newly qualified for this research
candidate.

Optional static machine inspection after reproduction, not part of
timing: go tool nm -size on the disposable bench binary for evaluator
body sizes and go tool objdump -s 'r3bPrivate\).execute(PC|R4b)$' on the
same binary for dispatch lowering and duplicated static call sites.
