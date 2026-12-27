# R.4c.6 — One shared immutable proof-tagged slot stream

Isolated research, not maintained runtime. Read REPORT.md for disposition.
The ordinary fallback and specialized route share a single independently
verified executable slot stream and private plan after complete R.4c.4
admission. The existing finite-domain guard alone authorizes specialization.
Outside its domain, a distinct exact evaluator interprets specialized
tags as original exact operations. No per-operation guard, tag decoding
array, pointer lookup, or new logical event is introduced.

Reproduction: Go 1.26.4, Python 3, Git, taskset on Linux. From an authorized
checkout with the pinned history and these artifacts:

    bash tools/benchmarks/runic/r4c6/reproduce.sh "$PWD" /tmp/sic-r4c6-qual qualify
    # separate balanced measurement session after qualification:
    bash tools/benchmarks/runic/r4c6/reproduce.sh "$PWD" /tmp/sic-r4c6-qual measure
    python3 tools/benchmarks/runic/r4c6/memory-model.py "$PWD" /tmp/sic-r4c6-qual/results "$(go env GOROOT)"

Use an empty output directory for qualification. No tracked source changes:
the scripts extract authenticated historical sources into disposable storage.
PGO disabled; clocks and CPU affinity recorded. The only new interpreter
is the exact fallback for the shared proof-tagged code. Existing specialized
and generic explicit-slot evaluator source bytes are checked unchanged.

The original R.4c.4 two-plan candidate is D; D-noise is the identical-code
reference. E is R.4c.6, E-noise identical. A is generic and C explicit slots.
