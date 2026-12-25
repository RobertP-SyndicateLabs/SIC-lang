# R.3b.2a result: direct compact lowering

**Decision: keep as a research candidate, retain R.3b.1a as the preferred
implementation.** Direct emission cuts transient work, notably for nested
WORKs. It does not yet deliver a reliable complete fresh speedup overall.
It retains more heap in the measured short counter.

## What was verified

The source-only route emits compact records, transfers the locally built
storage, and checks the *actual* records with the existing independent
decoder, exact generic regeneration from rechecked source, independent source
correspondence, structural validation and cycle verification. No execution,
policy, provenance or numeric obligations were removed. Test-only overlays
leave the original evaluator, submitted-stream snapshot route and public
compiler unchanged.

The full trace qualification passed. Existing PC replay accounted for 33,197
exact numeric/PC fingerprint and slot comparisons and executed 23/23 kinds;
that replay exercised the direct plan on its 22,720 fixture budget/cancellation
prefix comparisons plus 260 wide-prefix comparisons. The aggregate is not
a claim that all 33,197 calls used the new producer. The 60 fixture replay
covers cleanup, charges, cancellation and live slot effects; new workloads
also matched the old compact stream exactly and used the actual checked
invocation adapter. Corrupted kind, reserved field, span index, exact source
span, branch target, literal and slot width were refused. Exclusive production
and concurrent private prepared use passed focused race tests. Clean maintained
build tests and vet passed. The stripped benchmark binary passed dedicated
direct-admission tests; it is not suitable for the original trace and source
fingerprint suites, which ran in their appropriate workspaces. Earlier
wrong-fixture and wrong-overlay test attempts are retained under results/initial.

## Performance evidence

2,940 timings and 84 retained-memory measurements. Linux AMD64, Go 1.26.4,
one host, separate pinned CPU sessions, PGO off, 15 ms benchmark intervals,
six balanced orders/session after one warmup. Ratios below are base/candidate
paired medians (larger favors candidate); intervals are bootstrap summaries,
not multiplicity-adjusted claims across all workloads.

- **Nested producer only:** 1.43x in both sampled cells; 39,776 to 22,384 B/op.
  The counter producer did not establish a repeatable speedup.
- **Complete fresh versus preferred R.3b.1a:** median across 29 cells 1.030x.
  Four intervals favor direct, none favor reference; the identical-lane noise
  control itself produced one apparently positive 1.065x cell. This campaign
  does not establish a broad fresh speedup or a general short-WORK solution.
- **Prepared versus R.3b.1a:** median across 29 cells 0.985x, four nominally
  adverse intervals, none favorable. The evaluator is literally unchanged and
  allocs match; this is not evidence for a structural prepared improvement.
  Do not dismiss measured timing variation or assume an established regression.
- **Admission verifier portion:** no clear timing difference in four cells.
  Counter allocations ~51.3 to 48.2 KB, nested 155.0 to 144.6 KB.
- **Fresh allocation:** nested short case ~242.0 to 214.4 KB/op; counter
  ~86.1 to 81.0 KB/op. For 128 independently retained plans (bytes/plan,
  after-GC live heap estimate), counter 6,334 to 8,638 (+36.4%) and nested
  19,326 to 19,582 (+1.3%). Append backing capacity is retained by design
  and is a likely cost contributor, not a proved decomposition of heap deltas.

### Crossover versus optimized canonical SIC

| Workload | R.3b.1a | Direct numeric producer |
|---|---:|---:|
| Counter 100 | 0.837x [0.771, 0.912] | 0.933x [0.868, 0.974] |
| Counter 200 | 1.370x [1.247, 1.480] | 1.412x [1.275, 1.733] |
| Nested 25 | 1.106x [0.960, 1.261] | 1.271x [1.191, 1.303] |
| Nested 100 | 2.607x [2.545, 2.859] | 2.656x [2.434, 2.879] |

Counter crossover remains bracketed at 100–200. Nested 25 establishes a win
in this direct trial where the reference interval is inconclusive, but the
reference point median is already favorable. This is a better established
sampled boundary in one campaign, not proof of a moved exact crossover.
Both direct zero-iteration workloads remain over 4x slower than optimized
canonical SIC when fresh; no OS process launch is included.

Next: if this route is pursued, test exact-size retained allocation with
its full counting/allocation/verification overhead against R.3b.1a and
R.3b.2a, emphasize short WORKs, and validate on a different host or Fold.
No production adoption or portability claim. Split raw text files concatenate
in lexical order within each session; the SHA256s of the original streams
are in results/host.txt. summarize.py accepts either split raw files or the
original unsplit session outputs.
