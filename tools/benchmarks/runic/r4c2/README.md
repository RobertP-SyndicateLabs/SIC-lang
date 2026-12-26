# R.4c.2 isolated direct-slot production

This research overlay is never installed into main. The exact R.4c.1 evaluator,
slot record and independent slot verifiers are retrieved from pinned research
commit e1a55ea3971de21eb96cf18fd06c97f2967ee2d3. The candidate direct producer
and admission implementation are in direct.go.txt. See REPORT.md.

Reproduce with Go 1.26.4, Python 3 and Linux taskset:

```sh
bash reproduce.sh /path/to/full/clone /path/to/empty/scratch
SIC_R4C2_MEASURE=1 bash reproduce.sh /path/to/full/clone /path/to/another/empty/scratch
```

The first command runs qualification only; the second repeats qualification and
runs independent, sequential timing campaigns. Never run concurrently with
another benchmark. Output includes raw observations and summaries. Existing
results are immutable archived evidence, not required to match new timings.
