# R.2d.3 — private hot operation projection (experimental)

R.2b evaluator/reference 1a4ed00170bd39e31318bbae315ce1b9cc082498;
R.2c matrix and oracles ee68a41bb007e922f5c8f948d5e27cdf640271e4;
R.2d.1 attribution 021edac22006a2a62bac2354ad6a9a1bc7360e9e.
R.2d.2 candidate 25f93e8ce20e2093a13655fb0e1b077ef49a17e5 remains
isolated, not included. Width-adaptive contiguous verification state
storage is deferred as a separate future hypothesis.

## Layout and hypothesis

Measured with reflect.Type.Size (no unsafe memory operations): original
operation record 48 bytes, full Span 48 bytes, proposed hot record 24
bytes (string op identity plus two int16 indices). The old evaluator
fetches a 96-byte operation/span pair; the candidate accesses the hot
24-byte record first, loading the exact cold span only when needed.
The verified plan and exact source metadata are retained, so the candidate
actually adds 24 bytes per operation plus the slice/view overhead. It
does not claim net memory reduction. Literal spelling and prepared exact
constants remain in the original private plan/constant store. The PC is
the source index: no new span indirection table or remapped jumps.
The prior line profile suggested an opportunity in fetch/copied records,
not guaranteed gains. This candidate keeps string dispatch; numeric
dispatch, fusion and native execution remain separate future hypotheses.

## Trust and fidelity

Derivation is only reached after existing private CHECK, exact regeneration
or separately prequalified shadow exact comparison, fidelity and structural
audit. It checks signed narrowing bounds before converting any index, then
an independent validation widens both operands to compare exact values,
checks op identity/domain, plan digest, lengths, slot/branch/clear ranges
and exact source spans. No new source trust, no fallback or bypass.
The cold spans alias the private regenerated plan's immutable slice; the
hot projection is newly allocated per preparation and never shared across
WORKs. Prepared invocation reuses only this private immutable view.
External submitted plan mutation cannot change the privately regenerated
plan. Qualification copies and corrupts proposed view records to check
rejection; it does not execute unvalidated views.

The candidate evaluator is the original evaluator body with hot fetch,
index widening where necessary, and deferred span loads. All charging,
polling, exact arithmetic, binding mutations, slot invalidation, diagnostic
and caller capture paths remain identical. No verifier/arithmetic changes.
The original evaluator is compiled alongside the candidate and remains
the differential reference. Exact old/new fingerprints include return,
diagnostic/cause/span, polls, charge, call depth, trace and slot state.
The trace-free scratch overlay retains no canonical tracing code, as in
R.2c; candidate/old Runic trace comparison and cancellation counters are
active only during qualification. Earlier canonical differential evidence
is preserved separately; no new whole-language correctness claim.

## Reproduction

Linux AMD64 Go 1.26.4, PGO disabled:

```sh
bash tools/benchmarks/runic/r2d3/reproduce.sh /tmp/r2d3-results auto
```

The runner archives exact canonical ef70e8d and copies pinned R.2b
research portions with minimal scratch invocation dispatch as in R.2c.
Only extra research files are added to this branch. No main changes.

Layout and qualification run first. The separate scan microbenchmark loads
operation fields and conditionally checks spans, with identical checksum;
compiler optimization may eliminate some source-level copies. It is a
limited access proxy, not an execution benchmark. Measure separate
projection construction/validation and full preparation costs on all
seven workloads. Preserve all five original lanes plus hot prepared,
hot full fresh and hot fixed-source shadow. Every measured invocation
checks the independent mathematical result, exact logical charges, refusal
identity/span and restored invocation depth. Counter/nested counts
0/10/25/50/75/100/200/300/512/10000; other workloads 0/512/10000.
Two sequential pinned CPU sessions, GOMAXPROCS=1, 60ms phase and 40ms
matrix targets, four blocks/session (first discarded), rotated and reversed
lane order. No timing comparisons across historical campaigns.
Separate two-second CPU samples for both old and hot prepared executions
across all seven 10,000-iteration workloads. Profile time not used as
benchmark time. Allocated bytes/count from Go benchmarks, not peak or
retained heap. No Android or production qualification. Existing
R.2d.1/.2 evidence untouched.

### Selected follow-up

After inspecting the primary matrix, repeat counter 512/10000, accum 512,
local 512/10000, nested 10000 and wide 512/10000, original/hot prepared and
full-fresh lanes only. This tests apparent regressions and larger prepared
wins, rather than replacing the primary matrix. Two CPU-pinned sessions,
80ms target, six blocks/session, first discarded (10 retained pairs). The
additional all-opcode/512-slot test and confirmation function were added
after primary measurement, without editing candidate or primary lane bodies.
The final reproducer runs all tests before measurements. Profile reports
include sampled flat/cumulative function times, with raw binary profiles
generated locally by the script.
