# Cover an ordinary compound guard with one prefix scan

Benchmark-only experiment attached to `dot/optimizations`. The maintained
compiler, language behavior, and default execution path are not modified.
This overlay is independent of the earlier flat extraction experiment.

## What was repeated?

The unsupported-protected-logical check tests the left operand of every
short-circuit node for protected dependencies. With a left-associated chain,
this can look up the same prefix once for every enclosing operation.

| Workload | Reference lookups in logical check, clean | Overlay | Repeated names, clean | Overlay |
|---|---:|---:|---:|---:|
| Policy, 0 rows | 1 | 1 | 0 | 0 |
| Policy, 512 rows | 7,681 | 2,561 | 6,144 | 1,024 |
| Checksum, 25,000 iterations | 0 | 0 | 0 | 0 |

The 5,120 fewer lookups are 66.7% of this check's lookups, or 21.6% of
all preflight name lookups in the measured policy. They are not a measure
of runtime saved. Counts and timings come from separate binaries.

## What the prototype does

Only at the existing, final logical-consequence check, recognize a bounded
left-associated cascade of at least three and at most sixteen identical
AND or OR nodes with atomic comparisons. The original outer check examines
the logical root's left prefix. The overlay scans that prefix in reference
order using the original live protected-dependency lookup. An ordinary
prefix is enough to cover the nested logical checks inside it. The final
right subtree is checked only for shape: it is a comparison between atoms
and has no logical node that would need its own dependency check.
Any protected binding, mixed operator, or unrecognized shape falls back
to the original checker. This does not cache values or protection between
expressions. Earlier consequence checks, lifetime polls, resource charges,
expression execution, and output publication are unchanged.

The direct preflight matrix compared 8,640 diagnostic/cancellation-poll
outcomes per layout, varying AND/OR, lengths, missing and shadowed names,
protected bindings, fractional inputs, and unsupported subtree shapes.
The policy fixtures also check actual execution against the separate
rational oracle. This is bounded parity evidence, not exhaustiveness.

## Result and decision

| 512-row policy | Paired time vs clean | 95% interval | Paired time vs overlay off |
|---|---:|---:|---:|
| Default linker layout | -1.22% | [-3.36%, +0.75%] | +0.08% |
| Seed 7 | +1.28% | [-3.09%, +2.21%] | -0.55% |

Neither comparison against either control established a timing gain.
Checksum and governed sentinels also had inconclusive intervals in both
layouts. Keep this as evidence of removable work, not a production change.
The extra shape checks and remaining whole-tree walks are plausible
explanations, not measured cost attribution. The next distinct experiment
should measure pre-resolving eligible guard shape during validation, and
report preparation cost separately for fresh and reused execution.

## Reproduction

Run `bash tools/benchmarks/dot/evidence/2026-12-19-compound-guard/reproduce.sh`
with Go 1.26.4, Git and Python 3 from a checkout containing the pinned parent.
It builds in disposable clones. The two Linux linker layouts are the same
host and architecture, not independent platform runs. Timings use shuffled
paired blocks, clean and same-binary disabled controls, and percentile
bootstrap intervals of paired medians. A negative delta means less time.
No Fold or cross-language performance claim is made.
