# R.4c.7 — Unified direct shared production (isolated research)

Pinned source, immutable references and complete independent correctness
gates; no maintained compiler or strategy-selection changes.

Run Go 1.26.4, Git, Python 3, taskset with full pinned history:
```sh
bash tools/benchmarks/runic/r4c7/reproduce.sh "$PWD" "$HOME/sic-r4c7-new" qualify
bash tools/benchmarks/runic/r4c7/reproduce.sh "$PWD" "$HOME/sic-r4c7-new" measure
```

Qualification is resumable at completed atomic gates. SIC_R4C7_STOP_AFTER
may be qualification, suite, race, negative or trace. For interrupted
measurement before final summarization use SIC_R4C7_RESUME=1; complete
sessions stay intact, incomplete logs archived. SIC_R4C7_STOP_AFTER_SESSION
allows checkpoints (direct-1/2, timing-1/2, focus-1/2, batch-1/2).
Preserve all host stamps and confirm benchmark integrity. No Android race
claim. See REPORT.md for scope, measured result and limits.
