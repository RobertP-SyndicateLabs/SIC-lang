# R.2d.2 — compact structural verification experiment

Baseline profiling: 021edac22006a2a62bac2354ad6a9a1bc7360e9e.
Runic R.2b: 1a4ed00170bd39e31318bbae315ce1b9cc082498.
R.2c matrix/oracles: ee68a41bb007e922f5c8f948d5e27cdf640271e4.
Canonical: ef70e8da56827e913befd8228362f090f64dc88d.

The only candidate change is structural data-flow state storage. The original
static source/operation/span/obligation inventory and each flow rejection
condition and message are preserved. The candidate uses one contiguous
state slice, each state holding a presence bit, stack depth, pending mutation,
condition/history flags, and 512 initialization bits (eight uint64 words).
Presence distinguishes an unreachable PC from a reachable zero state.
All state assignments copy values, eliminating shared mutable state and
branch-specific initialization slice copies. Slot and range bounds checks
are unchanged; unused bitmap bits remain zero. Forward merges compare
exact same live inventory and other state; backward edges require identical
guard-entry state. No cached verification or weakened equivalence.
The candidate remains a research-only structural audit, not sufficient alone
to establish source fidelity. Fresh exact regeneration and independent
fidelity remain compulsory; fixed-source shadow is separate.

## Qualification

Same private, checked manuscript and supplied plan sent to original and
candidate structural verifiers. Compare exact first diagnostic (or success),
including adversarial field changes, op replacement, removed/reordered
instructions, stale digest and provenance, slot/parameter/control-flow/range
bounds, and checked source with slots across 64-bit word boundaries up through
the 512-slot limit and 513 refusal. A structurally legal but semantically
wrong literal must still be rejected by exact regeneration. A corruption
accepted by both structural audits is not necessarily safe; this is outcome
equivalence, not a claim of exhaustive verification.

## Reproduction

Linux AMD64 Go 1.26.4, PGO disabled:

```sh
bash tools/benchmarks/runic/r2d2/reproduce.sh /tmp/r2d2-results auto
```

Scratch copies exact pinned R.2b evaluator/lowerer and original verifiers.
Only the test-only invocation dispatch hook and dormant trace fields are
added to canonical. Tracing off during benchmarks. No canonical runtime,
maintained evaluator, production dispatch or previous research changes.
The candidate is independently called, not installed as a default verifier.

The matrix preserves all five original R.2c lanes, adding candidate fresh
and candidate shadow lanes (only replace structural audit after exact
regeneration/fidelity). Prepared lanes are genuinely unchanged and shared.
Every timed invocation checks exact arithmetic oracle, logical charge,
refusal identity/span and invocation depth. Targeted crossover counts for
counter and nested: 0/10/25/50/75/100/200/300/512/10000. Other five workloads:
0/512/10000. Two sequential CPU-pinned sessions, GOMAXPROCS=1, 50ms target
matrix duration and 80ms target isolated audit. Rotated and reversed lane
order; first block discarded; 3 retained blocks per session matrix and 5
retained per session isolated audit. All raw data include warmups and report
allocation traffic, not peak memory. Fresh means in-process, not OS launch.
Medians of paired ratios, ranges, win counts and session medians are
descriptive, not evidence of universal or exact crossover thresholds.

The preceding R.2d.1 864-row dataset remains immutable. No operation-storage,
arithmetic, PGO, RuneCode, or production integration modifications.

### Representation argument

For each stored legacy state, map index i in the bool slice to bit i in the
candidate array. The initial state sets exactly the parameter prefix.
Bind sets one bit, scope exit clears precisely [start,end), and other
transfers preserve it. Value-copy assignment is equivalent to the legacy
independent bool-slice clone; bits outside declared slots are never set.
Presence is true exactly when the old pointer is non-nil. Therefore the
old and candidate agree at every reached forward PC by induction;
both compare all state fields at backward edges, and neither follows an
unverified back edge or assumes termination. All bounds and diagnostic
branches before data-flow analysis are verbatim. This is a representation
argument for the existing restricted algorithm, not a new general proof of
source equivalence or resource-governance sufficiency.

### Targeted confirmation (post-primary, explicitly selected)

confirm.py repeats apparent primary matrix regressions (wide 0/512,
accum/local 512, nested 75/512, empty refusal 10000), positive nested 0/10,
and counter 0/100 as near-neutral controls. This is a selected confirmation,
not a replacement or pooled extension of the full matrix. Two CPU-pinned
sessions, 100ms, six blocks each, first discarded (10 retained pairs).
Only original/compact full-fresh lanes are measured, preserving all checks.
The concurrent shared-input qualification performs 4,096 calls; optional
R2D2_RACE=1 enables Linux-only race qualification. Primary matrix was
measured before the confirmation and concurrency test functions were added;
candidate, evaluator and primary matrix lane bodies were identical.
