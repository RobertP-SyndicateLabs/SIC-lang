# R.3b.2b exact-size private compact preparation

Research overlay on R.3b.2a 78d67af7e44bffa5cf9d518e7298551b1d061647,
tree f4e0179f6b876b2b27dc63c8aa8ffd17a41961b4; the predecessor setup
authenticates the preferred R.3b.1a and earlier sources. Parent:
1235bb39ea0a4064368c6a8fcba83305e3d32147, tree
c14fed3b1cf7b5e1af1b21ffeb5c06d3b83539cd. No lazy provenance.

The existing canonical semantic pass does not produce a Runic record count.
Adding code there would alter the checked-source pipeline and confound the
comparison. This experiment independently counts supported checked syntax,
including preflight guard polls, nested scope exits and branch destinations,
bounded by existing PC/slot widths. It neither evaluates literals nor
resolves names. Allocate the three arrays with exact equal lengths and
capacities; the original emission rules use indexed fill with bounded PC
and independent count/fill agreement. Branches patch only an already
written record. A rejected count shape consults the original producer
for its refusal only, never for execution or admission.

The source-only constructor transfers fresh private arrays. The original
decoder, exact generic regeneration from independently rechecked source,
source correspondence and CFG/cycle verification remain unchanged. No
pooling, specialization, altered format, evaluator, or public runtime files.

Reproduce using Linux AMD64 Go 1.26.4, Bash, Git and Python:
`bash tools/benchmarks/runic/r3b2b/reproduce.sh /tmp/new-empty-run /tmp/new-results CPU1 CPU2`
Use isolated CPU capacity, don't overlap other experiments. Qualification
uses trace instrumented checks, race and clean committed base tests/vet,
plus timing binary candidate smoke. The experiment uses the actual checked
Runic invocation adapter; no public CLI entry for Runic is available.

Timing:
- Lane 0: optimized canonical fresh/prepared, count-only in producer
  diagnostic, exact regeneration alone in verifier diagnostic.
- Lane 1: preferred R.3b.1a, original encode and submitted snapshot.
- Lane 2: growing direct R.3b.2a.
- Lane 3: exact count plus fill R.3b.2b.
- Noise: four identical lane-1 fresh execution arms.
- Memory: lane 0 repeats lane 1, 128 distinct retained plans per sample;
  allocation traffic and GC-live heap are separate estimates.
- Capacity: exact array length and capacities on each retained plan.
- Component diagnostics are not summed to stand in for complete fresh
  admission. Fresh includes the candidate count and all verifier checks,
  not operating system process creation.

Two randomized workload sessions with eight forward/reverse cyclic orders,
twice balancing each lane at each position, plus discarded warmup block.
One host, two CPUs; not independent host or Fold qualification.
Raw split output concatenates in lexical order for each session; summarize.py
supports both split and original session logs.
