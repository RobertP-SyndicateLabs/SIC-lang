# R.3b.1a — direct PC provenance

One isolated research change: R.3b.1's admitted Span ID must already equal
PC; candidate accesses the same unpooled exact span array with PC directly.
Record layout/field and validation remain unchanged. No lazy access, span
pooling, constant pooling, direct compact lowering, specialization, modified
arithmetic, verifier changes, fusion or production integration.

Reproduce on Linux AMD64 with Go 1.26.4, Python 3 and taskset:

```sh
bash tools/benchmarks/runic/r3b1a/reproduce.sh /tmp/new-r3b1a-evidence auto
```

The original R.3b.1 setup is verified against the pinned checkpoint, and
reused unchanged. Trace-only overlay runs the full historical replay and
additional direct three-lane fixtures, intercepts each numeric invocation
and compares PC candidate fingerprints and slot traces. Also counts actual
executed numeric kind IDs, verifies every altered span index or exact span
of the nested fixture rejects, reruns R.3b.0 admission tests, and races
concurrent calls. Trace-only masks and comparison wrapper are absent from
timed binary. Fresh lanes retain all admission costs. Clean canonical
regressions use exact original archive. The candidate executor receives
only the same compact private stream, including unchanged span ID field.
No decoded generic execution stream.

Three execution lanes: 0 original R.2b/R.2c, 1 R.3b.1 numeric with
dependent span ID, 2 R.3b.1a numeric direct PC. Same R.3b.0 preparation
for lanes 1 and 2; no different candidate selection after effects. Fresh
means full in-process admission + execution, not OS process. In noise
stage all labels execute lane 1. All six lane orders per retained session/
cell; one warmup. Matrix 29 cells; separate longer preselected 10 focus
cells include prior local regression and empty-refusal. Cross stage adds
lane 3 canonical fresh for 14 counter/nested sampled sizes, 8 retained
balanced positions per session. Independent result, exact logical steps,
refusal and restored depth asserted for every timed call. Memory batch
probe likewise uses identical compact admission under labels 1 and 2;
post-forced-GC retained delta and no-auto-GC pre-collection high-water
proxy, not true peak live memory/RSS. 21 descriptive CPU profiles with
completed verified invocations, actual timing binary assembly excerpts;
do not infer causal timing from source-line attribution or theoretical
cache model. No validated hardware cache-counter measurement.

The CLQ campaign is a separate project directory and commit; it must not
change this candidate or be used to select undocumented benchmark inputs.
