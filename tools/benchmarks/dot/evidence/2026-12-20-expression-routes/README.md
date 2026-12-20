# Route each expression to the consequence checks it can need

Benchmark-only experiment on the prior prepared guard and private read
prototypes. It does **not** enable the rejected write changes or touch
the maintained compiler.

Semantic validation marks a checked expression with the consequence
families present in its syntax: fractional constructs or any retained
reference, structured extraction, JSON operations, division/remainder,
and logical short circuit. It combines child flags conservatively.
A child that was not marked contributes all five flags, so an
unrecognized or unprepared expression keeps the original path.
A marked expression can avoid calling a checker only when its syntax
proves the family absent. No conclusion about a live binding's value,
type, ownership, authority or protection is cached. Eligible checkers
run in the original order after the existing lifetime poll, with the
existing prepared compound-guard logic intact. No stage moves or
removes budget charges or publication boundaries.

A successful 512-row run executed 6,015 preflights. The counter build
observed 20,991 avoided calls to top-level recursive scanners, out of
30,075 potential calls across five families: 6 fractional, 3,966
extraction, 6,014 JSON, 5,503 divisor, and 5,502 logical. This is not
a count of semantic checks removed or a prediction of time saved.

A separate audit build executes every skipped predicate and fails if
any finds a live dependency the prepared route omitted. The timed
binaries do **not** run the audit. Direct negative controls retain
protected refusal for all five families. Reused manuscripts match
exact output, diagnostics, and cancellation polls with planning on
or off at six budgets and six cancellation cutoffs. As in the earlier
compound-guard prototype, this trusts only validated trees that have
not been mutated afterward. It is not a production API for mutable ASTs.

Reproduce with `taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-20-expression-routes/reproduce.sh`
on Linux using Git, Bash, Python 3 and Go 1.26.4. Use any allowed single
CPU in place of CPU 4 if needed. Tests use an independent policy oracle.
Two linker layouts still mean one machine. There is no Fold result.
The baseline lacks the new route metadata but runs the prior guard and
private reads. Off uses the same new binary, with validation leaving
routes unmarked; it is not a differently compiled binary.

## Timing

The initial 13 paired blocks showed consistent improvement versus the
previous prototype for the reused 512-row policy (9.12% and 14.15%),
checksum (11.42% and 18.65%), and governed execution (8.81% and 15.39%)
across the two layouts. Parse-and-validation alone was inconclusive.
No changes to median allocation counts were established. Complete raw
data and paired bootstrap intervals, including the same-binary control,
are in the results.

The 17-block follow-up used new randomized ordering and longer
observations. Paired timing changes on the 512-row policy:

| Phase / layout | vs previous prototype (95% interval) | vs same binary off (95% interval) |
|---|---:|---:|
| Validate + execute / default | -10.30% [-16.68%, -6.79%] | -10.14% [-16.73%, -4.51%] |
| Validate + execute / seed 7 | -10.46% [-15.50%, +0.33%] | -12.33% [-18.27%, -10.42%] |
| Reused manuscript / default | -17.28% [-22.53%, -9.35%] | -8.79% [-16.71%, -6.23%] |
| Reused manuscript / seed 7 | -7.93% [-15.82%, -3.73%] | -14.28% [-20.53%, -7.82%] |

Reused manuscript wall medians were 5.413 and 5.554 ms. The
validation-plus-execution test is not a fresh operating-system launch.
Validation-only time was inconclusive relative to the prior prototype,
so do not claim better parse performance.

The full canonical/compiler suites, focused race suite, and full
compiler suite with the audit enabled passed. The separate audit
negative controls deliberately omit each live family in turn, and
the checker catches all five. This is worth independent review and
a second host or Fold rerun, not broad parity or production adoption.
