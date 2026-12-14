# H.5-Q2.1 expression-local dependency correction

Baseline 653ca297ee4342bfa0ad4f73d4ffae9370b847f6.
Independent review reports F1 (unrelated protected computations
rejected) and F2 (static inherited ALTAR routes expire). F3 is a
pre-existing finite acquisition scope limitation.

This increment separates recursive expression dependency accumulation
from execution-wide publication history. Evaluated child dependencies
combine conservatively; skipped children are not evaluated.
Restore the local accumulator on failure and at expression boundaries.
The execution-wide summary remains intact.

This is an intermediate correction, not F1/F2 closure. Existing ALTAR
registration stamping remains until scoped control dependencies and
untaken mutation destinations are covered. In particular, results
selected by a condition require explicit control dependency propagation
before indiscriminate stamping can be removed.

Native and independent qualification pending. No grammar changes.
