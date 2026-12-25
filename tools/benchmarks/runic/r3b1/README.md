# R.3b.1 — direct intrinsic numeric execution

Experimental only. Pinned R.3b.0 codec at bc077cdb, R.2b/R.2c and
optimized canonical ef70e8d. No new production runtime, arithmetic,
span/constant pooling, fact analysis, verifier storage, fusion, direct
compact lowering, external target or serialization.

Reproduce on Linux AMD64 with Go 1.26.4, Python 3, taskset:

```sh
bash tools/benchmarks/runic/r3b1/reproduce.sh /tmp/new-r3b1-evidence auto
```

Use two distinct allowed CPU IDs instead of auto if appropriate.
The reproducer creates separate scratch overlays. Trace qualification
replays the complete historical R.1/R.2 test suite, keeping the original
executor behavior and original test assertions. Scratch-only modifications
attach a fully independently admitted compact comparison object to historical
reference fixtures, and intercept their Runic test calls to compare
numeric/reference fingerprints and slot traces. Original canonical/reference
assertions still run. Test-only comparison object is not the candidate
execution backing storage. Additional direct three-lane tests use separately
prepared objects. The timing overlay contains neither this comparison
hook nor canonical trace instrumentation; optional trace callbacks are nil.
The coverage overlay adds a test-only executed-numeric-kind mask after
timing. The clean canonical suite runs from an untouched archive.

Candidate directly fetches 16-B records and their exact span ID and
per-PC typed constant, uses numeric cases for all 23 original operations,
and retains the same fresh frame, stack, slot, exact arithmetic, live
checks and return/capture boundary. No decode or generic plan in execution.
Original R.3b.0 full admission (source check/lower, encode, copy, decode,
exact regeneration and independent source/cycle audits) remains intact.
Every fresh timing includes the complete cost. Prepared lane starts with
already admitted private objects. No CLI or cross-language conclusions.

Timing matrix: 7 shapes at 0,512,10000 iterations; counter/nested at
25,100,200,300 additional points; separate preselected longer focus
counter/nested/wide at 512 and 10000; reference-v-reference noise checks
counter/wide at those sizes. At each boundary the three labels use all six
orders after one warmup, two sequential pinned sessions. In noise all
labels execute the same original Runic. Lane 0=canonical, 1=original Runic,
2=numeric (except noise). Every timed call validates independent result,
logical steps, diagnostic/refusal and restored call depth. Paired ratios
above 1 favor candidate; bootstrap resamples within session, not a general
confidence guarantee. Preparation measurements independently repeat unchanged
R.3b.0 phases, layout and memory with shorter 25 ms timing. Memory uses
separate 64-plan batches, post-GC retained HeapAlloc and a no-auto-GC
unreclaimed preparation high-water proxy, not actual live/peak RSS.
Profiles are descriptive 1.5s sampled prepared runs with source-line
attribution and verified invocation counts, not paired timing ratios.
Hardware cache counters only if actually available; no theoretical
cache-density claims presented as observations.
