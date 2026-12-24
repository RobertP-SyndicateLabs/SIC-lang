# R.2d.4b — narrowly gated exact INTEGER addition

Experimental, test-only research. The original R.2b/R.2c executor remains the
reference; R.2d.4 remains an independent wrapper control. No production backend
selection, verifier changes, width cutoffs, shared scratch, unsafe access,
cross-WORK caching or integration. PGO off.

The only candidate evaluator change is a width-class test in ADD: if exactly
one operand has a retained wide representation, use the execution-local
R.2d.4 scratch helper. Otherwise call the existing exact add directly. The
helper still allocates a fresh destination, retains exact ceiling checks and
never mutates a borrowed input or retained result. The scratch is local to one
invocation. No other operation is specialized.

## Reproduce

On Linux AMD64 with Go 1.26.4, Python 3 and taskset:

```sh
bash tools/benchmarks/runic/r2d4b/reproduce.sh /tmp/new-r2d4b-results auto
```

Use two distinct allowed CPU IDs in place of auto if appropriate. Source
archives and old candidates are pinned by commit/tree. The overlay is scratch
only, with the same invocation hook and dormant trace callbacks as R.2d.4.
The qualification tests enable optional slot tracing only outside measurement.
The timing build uses the same full fresh exact regeneration, source fidelity,
cycle-state verification and private preparation as R.2c. Crossover builds a
separate test executable with one additional benchmark entry point, so do not
pool its timings with the three-lane matrix. Native Fold is not evaluated.

## Measurement plan

Lane 0 = original; lane 1 = unconditionally called R.2d.4 wrapper; lane 2 =
gated. Fresh = full in-process CHECK/lower, regeneration, independent audits,
prepare and execute. Prepared = execute already verified WORK. Neither is a
fresh operating-system process. Lane 3 in crossover only = canonical CHECK +
execution. Allocation traffic is not peak memory.

Noise: all three labels execute the original; 2 workloads at 512, fresh and
prepared. Focus: counter 512/10000, wide 512/10000, negative wide 512, maximum
width 512. Kernel: exact independent big.Int oracle for 12 operand patterns;
the lane selector is outside the repeated arithmetic loop. Matrix: all seven
established workloads at 512/10000, counter and nested earlier sizes, and
additional widths/sign. Focus is separate from matrix; not pooled. Every cell
first performs an independent expected-result/step/refusal check. Each timed
invocation also checks those obligations. In each session one warmup block
followed by all six lane permutations, with position and physical CPU recorded.
Crossover uses eight retained balanced four-lane rotations. Raw timing and
allocation counts are retained, including warmups.

Interpretation: a 5% ordinary-path tolerance is a practical screening bar, not
a claim that smaller gains do not matter. Require both sessions to be within
that tolerance and examine paired uncertainty and reference-v-reference
variation before claiming absence of material penalty. For adoption require
the mixed-width benefit to hold without material common-path degradation;
do not infer a width threshold or universal gain from selected workloads.
Bootstrap summaries resample paired observations within sessions; only two
host sessions, not a population guarantee. Distinguish exact allocation
counts from variable timing.

Independent future hypotheses (not in this candidate): width-adaptive
verification states, compact numeric dispatch, a compact authoritative
representation without redundant retained projections, and efficient
independent result storage without aliasing. No combination until individual
dispositions have been reviewed.
