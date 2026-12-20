# Isolated, checked-integer arithmetic chunk

Follow-up to [the split-handler trial](../2026-12-20-arithmetic-chunk).
The same `((atom * atom) - atom) >= atom` is grouped, but only when
canonical validation has established that its operands are INTEGER
and the runtime owns the checked tree. The three timed builds are:
(a) maintained `ef70e8d`, (b) validation annotation only, and (c) the
same annotation consumed by a branch in the top-level evaluator.
The existing recursive `expressionValue`, its core switch, and generic
`binary` implementation stay unchanged. No developer or runtime
switch is needed for the trial. This adds no plans for fractional
comparisons or unsupported shapes.

The existing validated binding domains, live operand evaluation,
admission, exact arithmetic, source-mapped errors, individual charges,
lifetime checks, and observation and protection accumulation are
not replaced. The root still goes through `evaluateOutcome` for
admission and control-observation merging. Integer shape and domain
are static facts, not cached bindings, values, or authorization.
Production adoption would still require independent review of the
typed-binding invariant at every executor-owned entry point; this
scratch measurement is not a whole-language equivalence proof.

## Reproduce

Use Go 1.26.4, Python 3, Linux AMD64 and three permitted logical CPUs:

```sh
bash reproduce.sh 2 4 6
```

The pinned source and tree are checked by the build. Scratch diagnostic
files are reconciled only for fixed expected source paths and only
when all 53 identities, families and per-file/per-constant reference
counts match. Default runner measures 21 interleaved blocks of the
prepared 512-row policy per CPU session, and 9 each of full policy,
validation, checksum, and governed execution; timings use one
logical CPU and `GOMAXPROCS=1`. The 95% paired bootstrap is descriptive
and resamples sessions and blocks. No Android or cross-language
measurements are taken by this trial.

## Result: no demonstrated runtime gain

One AMD EPYC 9V74 host, 513 raw rows over three CPU sessions. Paired
time change vs maintained (negative is faster):

| Workload | Isolated chunk | Plan-only control |
|---|---:|---:|
| Prepared 512-row policy | +1.14% [-2.99, +6.16] | +1.92% [+0.44, +5.73] |
| Validate and execute | +1.98% [-1.39, +10.11] | +4.30% [-0.05, +15.40] |
| Validate only | +3.19% [-1.15, +10.35] | +5.84% [-3.14, +12.60] |
| Checksum | -0.07% [-5.05, +3.21] | +5.40% [-1.14, +16.93] |
| Governed execution | +0.40% [-5.34, +5.25] | +1.86% [-6.01, +5.62] |

The old split-handler design's double-digit checksum regression did
not reproduce with the isolated chunk. The chunk did not reliably
improve the prepared target, even against plan-only (+1.44% paired,
95% interval -4.67% to +5.58%). The plan-only warm slowdown cannot
be attributed directly to plan construction, which is outside the
prepared timing window. Build layout and ordinary timing variance
remain possible contributors. The checksum does not contain the
matching multiply/subtract comparison; do not credit a narrower
plan-only comparison to grouped arithmetic.

All three builds retained identical shared evaluator source and the
same compiled symbol sizes for those functions (not necessarily
identical addresses or linked layout). The chunk activated on 512 of
512 capacity-policy rows. Fraction comparison remained on the
generic path. The targeted comparisons covered 160 combinations of
ordinary, observed, protected, shadowed, wide, overflowing, missing,
and invalid-kind bindings across lifetime and step-budget boundaries.
All 36 source fingerprints agreed across all three builds. The trial
passed 56 historical CLI output/refusal cases, full Linux tests,
vet, focused race, H71 differential and H7 signal/rebind. H71's
`OUTPUT_DRIFT_DETECTED` line is its intentional negative control.

Do not adopt the runtime change or expand the set of specialized
patterns based on this data. The next experiment could instead
test profile-guided builds of unchanged SIC, with held-out workloads
and the same parity guardrails.

Evidence: [summary](results/summary.txt), [activation](results/activation.txt),
[qualification](results/qualification.txt), raw sessions
[1](results/session-1.csv), [2](results/session-2.csv), [3](results/session-3.csv).
