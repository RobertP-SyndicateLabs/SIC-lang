# Separate functional review of the research stack

Reviewed source: `865b08b08d39360c80a99bdea8baa302f7decc39`.
This is a separate read-only review of the prototype, not the user's
external GPT review or production integration approval.

## Read-only observations

- The initial lifetime poll and fraction → extraction → JSON → divisor →
  logical order are unchanged. Reference flags still require checking
  live fractional dependency. A never-marked non-nil AST node falls
  back conservatively. A previously marked node mutated after validation
  does **not** fall back safely.
- The compound guard plan has live nearest-binding checks and protected
  fallback. Its current experimental accessor returns a backing slice,
  which callers could mutate. A production design must make all planning
  metadata private to a validated immutable representation, or recompute
  it when mutable input crosses a boundary.
- Private reads mark a freshly allocated, noncompact row table from a
  bounded syntax allow-list. Shared ancestors and unrelated branch tables
  remain locked. The exception must remain tied to exclusive ownership,
  not a reusable flag for arbitrary storage. Marker-free status is
  monotonic after any marker write.
- Earlier gain ranges mix same-binary and separate-build controls on
  individual experiments, not independent hosts. The separate combined
  measurement below is the useful comparison; do not add percentages.

The AST ownership/invalidation caveat blocks adoption *as written*,
not running the disposable prototype on unmutated checked manuscripts.
Future qualification should keep a completeness test mapping newly
added expression kinds/operators to all consequence scanners.

The separate reviewer built the audit-enabled CLI at the pinned source.
The 512-row case matched the oracle exactly. The 511-row case refused with
C1-R008 `row_work_budget`, with no stdout. The canonical suite and focused
expression-route, audit, private-row and prepared-guard compiler tests
passed. The reviewer did not run Android, race or performance tests.

The combined rehearsal also found that the scratch overlay changes the
static diagnostic source inventory (including the C1-R021 mapping). The
maintained inventory remains separately tested. Restore the qualified
diagnostic source contract before proposing maintained integration; do
not treat a behavior-only PASS as a waiver of that gate.
