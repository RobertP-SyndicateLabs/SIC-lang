# R.1b: private preparation reuse, structural audit, and measured amortization

R.1a accepted as an experimental milestone after independent GPT source and
raw-data review. Creator forwarded GO for R.1b in the existing authorized
scope. No production dispatch, main integration or public performance
claims. R.1a remains unchanged at 90384e07efbfd661f1096bb504e8e73336c6f079;
R.0 and ef70e8da56827e913befd8228362f090f64dc88d remain pinned. PGO off,
packed storage deferred.

## Changes

- Verification still regenerates a fresh plan from fully checked source,
  compares every field, span and digest against the submitted plan, and
  rejects mismatch. Preparation now retains this freshly regenerated plan
  and its matching private manuscript rather than regenerating again.
  Executable storage does not alias caller-owned code, spans or AST.
- The legacy control reconstructs the previous triple-check full path
  inside the same test binary. The optimized full path still performs
  CHECK/lower, then independent exact regeneration; it is not single-pass.
- Supplemental structural verifier checks bounded plan shape, source digest,
  span membership, ordered AST-derived charge/lifetime/historical-publication
  and BESTOW inventory, immutable slots, integer operand depth and BOOLEAN
  branch use, forward destinations, definitely initialized slots at joins,
  and reachable return coverage. It is independently implemented from the
  lowering function but has deliberately bounded research limits. It is
  exercised separately, not a new execution admission criterion and not
  charged to the conservative regeneration lane.
- The structural audit does not prove full source equivalence. A same-domain
  ADD-to-SUBTRACT corruption passes the structural audit but is rejected by
  exact regeneration; this negative-control demonstration is intentional.
  Never replace exact regeneration with this partial audit.
- Differential failures compare structured diagnostic code, source, full
  span, cause type/text, cancellation/integer-limit cause identity,
  observation origins/freshness/invalidity, and the ordered checkpoint
  trace (successful charges, lifetime checks, both historical and value
  publication checks, capture publication). Canonical control retains
  protected/observation-bearing inputs; they remain ineligible before
  candidate effects. This does not qualify broad observation/effect support.
- R.1a scopes and limitations remain unchanged. The scratch overlay has no
  public entry or production dispatch. Tracing is enabled only for
  differential tests; both timing lanes share the same disabled trace hook.

## Reproduction

Locally installed Go 1.26.4, Linux:

    R1_RACE=1 bash tools/benchmarks/runic/r1b/reproduce.sh
    R1B_CPUS=1,3 bash tools/benchmarks/runic/r1b/reproduce.sh

The runner archives ef70e8d and applies only anchored scratch test hooks.
Go tests are run before measurements. The research directory does not change
the maintained runtime or H.60/H.61 source inventory. The R.0 reference
qualification is separate.

## Timing method

One binary, same canonical invocation and exact integer machinery, same
variable-input sequence and independent big.Int oracle. Prepared benchmarks
include 64 deterministic specimens per lane: always true, always false,
alternating, exactly 32/32 shuffled balanced, and wide (~1,024-bit and larger)
operands, with nonzero multiplication. Setup excluded equally.

Amortization uses the balanced sequence. Each timed operation performs exactly
one fresh source setup on its respective lane followed by N invocations
(N=1,2,5,10,25,50,100,1000). Canonical pays its own CHECK within the timer.
R.1a control pays its triple check/lowering and R.1b pays double check/lowering.
No runtime fallback. Independent result checks on every invocation; each work
invocation gets fresh canonical state and budget.

Two Linux CPU-pinned sessions, GOMAXPROCS=1, six blocks per case (block 0
discarded), lane order rotated and reversed between sessions. Short benchmark
durations make this an initial replication rather than definitive uncertainty
bounds. All raw rows preserved. Results are not comparative against other
languages or the whole R.0 512-row policy. A crossover is a measured batch
size, not an exact threshold between sampled sizes.

## Linux initial results

Two pinned CPU sessions (AMD EPYC Linux AMD64, Go 1.26.4), 432 raw rows
including warmups. R.1b preparation versus the reconstructed R.1a control:
47.79% and 43.98% paired median reductions, 10/10 wins. Allocation traffic
110,624 -> 56,016 bytes and 226 -> 115 allocations. Exact savings of
54,608 bytes and 111 allocations match one eliminated CHECK/lower pass.

Prepared execution median paired time reductions, session 1 / session 2:

| Distribution | Reduction | Wins |
|---|---:|---:|
| Always true | 62.31% / 59.31% | 10/10 |
| Always false | 44.90% / 65.92% | 9/10 |
| Alternating | 63.92% / 58.70% | 10/10 |
| Balanced | 61.38% / 57.83% | 10/10 |
| Wide | 44.76% / 30.89% | 9/10 |

These show the advantage survives eliminating branch skew and wide arithmetic.
The host timing varied substantially across the two sessions; full protected
or observation-bearing Runic execution remains excluded. Do not infer
a further evaluator speedup relative to R.1a: the evaluator is unchanged.

Amortization, relative to canonical (one setup plus N calls; paired median):

| N | session 1 | session 2 | R.1b wins |
|---:|---:|---:|---:|
| 1 | 166.15% slower | 326.23% slower | 0/10 |
| 2 | 183.38% slower | 125.98% slower | 0/10 |
| 5 | 91.82% slower | 124.03% slower | 1/10 |
| 10 | 71.52% slower | 24.42% slower | 3/10 |
| 25 | 1.52% faster | 21.26% slower | 3/10 |
| 50 | 33.08% faster | 21.65% faster | 8/10 |
| 100 | 35.02% faster | 22.17% faster | 10/10 |
| 1000 | 51.75% faster | 38.94% faster | 8/10 |

50 is the first sampled size with favorable paired medians in both sessions;
100 is the first with all measured blocks favorable. At 25 the evidence is
mixed. At 1,000, the R.1a control sometimes runs faster despite identical
prepared execution and fewer R.1b allocations: host variance is material.
A separate short test build overlapped the early first-session measurements;
later measurements and session 2 did not overlap that build. This is a
bounded initial measurement, not a precise crossover guarantee.
Raw allocations show the same 54,608-byte/111-allocation savings in every
R.1b full batch versus R.1a regardless of N. Further repeat measurement
on a quieter host and native Fold remain future qualification work.

Final qualification: all previous 1,965 prefix comparisons, concurrent
invocation tests, eight structural audit corruption controls, span ownership,
observation-bearing and expired-metadata canonical boundary controls and all
320 distribution-oracle comparisons passed. Focused Linux race tests
passed on the final regression inventory. R.0 reference files and maintained
production remain unchanged; no new exhaustive canonical or Android
qualification claimed. Timing binary predates only the final additional
trace assertions and observation-boundary test; evaluator and timing code
are unchanged.
