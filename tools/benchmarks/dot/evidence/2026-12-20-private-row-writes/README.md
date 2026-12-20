# Two ways to shorten private row writes

Pre-Runic benchmark overlay. Every lane retains the compound-guard plan
and private row **reads** from the preceding experiments. The baseline
has no write edits; the off lane disables both new changes in the same
executable used for the experimental lanes.

- **Store:** A proven non-escaping, marker-free row table accepts an
  ordinary store without the redundant mutex. The map is allocated
  lazily, the entry is exact, and snapshot generation is still
  invalidated. A protected write or a raw marker key goes through the
  normal path, as do all shared/parent tables and any table that has
  received a marker. Mutation publication retains the existing host
  lifetime recheck before entering storage.
- **Reuse:** For establishments in a proven row-private body, retain
  whether the initial contextual-destination lookup found a prior
  binding. The accepted initializer shapes cannot mutate lexical
  bindings. Refuse a contextual binding before evaluation, still
  evaluate the initializer and check its type, and only then use the
  retained fact for duplicate refusal. Value and protection are not
  cached. The original establishment behavior is used in other frames.
- **Both** enables the two changes together.

An untimed counter build observed 2,560 qualifying stores and 2,560
reused destination checks on the 512-row input (five of each per admitted
row). Reused lookup counts represent destination resolution calls, not
individual lexical-table probes. The root's shared writes, including
the loop increment and committed total, are unchanged.

Qualification compares exact value, diagnostic text, cancellation
poll count, and publication across all six row allowances at six
poll cutoffs and all four timing modes. Direct precedence controls
exercise contextual refusal before evaluation, division refusal before
duplicate-binding refusal, initializer type mismatch, duplicate
binding, ordinary successful publication, and protected publication.
The inherited concurrent test reuses one checked manuscript across
independent executions. The Go race run checks the enabled path.
No Fold measurement or maintained-runtime change is included.

Reproduce using Git, Bash, Python 3 and Go 1.26.4 on one permitted CPU:
`taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-20-private-row-writes/reproduce.sh`.
Each comparison uses paired, shuffled blocks in two linker layouts
on the same machine. Negative paired differences mean less time.

## Result

The initial 11-block run tested four overlay modes plus a previous-build
baseline. The store-only lane's strongest signal was -3.99% vs off for
default-layout revalidation and execution, but it did not establish a
reused-manuscript win. The reuse-only lane showed a -10.65% paired median
versus baseline in one warm layout, not the other. The combination
did not establish a repeatable net benefit against both controls.
One governed sentinel comparison for reuse vs baseline was +3.99%
in layout 7; it was inconclusive vs the disabled overlay. We do not
claim that these code changes have no impact on other workloads.

The 17-block confirmation retained reuse (which requires no further
lock changes), baseline, and off, with new randomization and longer
timings. Reuse's paired changes:

| Policy phase / layout | vs baseline (95% interval) | vs same binary off (95% interval) |
|---|---:|---:|
| Revalidate + run / default | -3.76% [-8.76%, +2.37%] | -2.48% [-11.03%, +10.59%] |
| Revalidate + run / seed 7 | -1.61% [-8.00%, +11.84%] | -3.82% [-11.29%, +9.89%] |
| Reused manuscript / default | -5.11% [-16.62%, +8.01%] | -4.24% [-9.55%, +1.26%] |
| Reused manuscript / seed 7 | -2.11% [-6.37%, +0.47%] | -1.50% [-3.92%, +4.24%] |

The full canonical and compiler suites, focused race tests, and the
separate on/off write-policy race test passed. There is no confirmed
end-to-end gain from the write changes. Keep this as evidence but do
not apply it to the maintained runtime. The larger target remains
repeated expression and consequence-check work inside each row.
