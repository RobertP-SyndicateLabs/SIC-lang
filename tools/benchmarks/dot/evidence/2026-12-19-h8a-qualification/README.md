# H.8a: capacity qualification harness hardening

Review anchor: `864d3eb3d95530bdc33698c6ea82826b9ed1e82c`.
This branch only changes the capacity benchmark harnesses. It does
not change production Go, either benchmark manuscript, the original
timings, historical Fold scripts, or the reviewed optimization branch.

- Both capacity entry points now use one validator. Missing cases,
  malformed replies, incorrect totals, unexpected diagnostic presence,
  leaking output on cancellation, and invalid timing samples raise
  explicit exceptions, including under `python -O`. The runner
  requires 35 historical fixtures and all 106 corpus entries.
- The expected result is a separate rational rule model using
  Fraction and a distinct linear predicate. It does not call
  policy_units, the historical Python rational policy, or the Go/SIC
  implementations. It shares only JSON loading for this corpus, not
  arithmetic or policy control flow.
- The real Go probe passed both entry points under ordinary and
  optimized Python: 106 cases times six lanes plus six SIC lifetime
  checks per run. SIC diagnostic snapshots matched the archived ones
  byte for byte. An optimized one-block timing smoke test accepted
  168 positive samples; it is not comparative timing evidence.
- A fake zero-exit probe that publishes an incorrect value during a
  refusal fails both entry points with and without `-O`. A separate
  test confirms that corrupting the scaled Python result does not
  affect the oracle. Missing historical fixtures fail qualification.

Regression controls:
```sh
python3 tools/benchmarks/dot/evidence/2026-12-19-h8a-qualification/test_harness.py
python3 -O tools/benchmarks/dot/evidence/2026-12-19-h8a-qualification/test_harness.py
```

See [real probe results](results/real-probe.txt) and the
[ordinary](results/negative-controls.txt) and
[optimized](results/negative-controls-opt.txt) control runs.
This closes the two capacity-harness review items only. Full optimized
runtime comparison against Gate H, the requested JSON boundary
expansion, and physical Fold qualification are separate work. Nothing
is merged or approved for release.
