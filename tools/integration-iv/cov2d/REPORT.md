# COV.2d — separately opt-in nested WORK integration candidate

**Linux correctness qualification; no merge or maintained activation.** Candidate
against exact Integration III 5799f03faa4d7e4491b0a76b1af3b824d3070f25
tree a8d0c3141fdcef23e1568e30e0c44c27472c588a. Candidate tree
f1b8248b6a0563f8fe451cc0d293aab959cedfee; 14 paths; patch is isolated.
The deliberate choice is a separate explicit `sic runic-nested` and
`PrepareRunicNested` API, not implicit engine selection or changes to the
existing `sic runic` gate. Canonical remains default. Actual canonical
invokeWithContext is shared, including depth, lifetime, checked return type,
parameter binding, and cleanup; only an explicitly admitted private plan
dispatches nested numeric records. No copied wrapper remains.

COV.2b admission and stream source verifier promoted into candidate files,
with fixed bounds and unchanged arithmetic subset. COV.2c evaluator uses
the original canonical invocation wrapper; actual sealed/context/effectful,
recursive and protected capabilities remain excluded. Division and remainder
are independently checked as deliberate nested refusals; maintained single
WORK preview computes -7/3=-2 and -7%3=-1. A composition extension needs a
separate gate; it is not combined here. Diagnostic source registry was
regenerated because source locations shifted and a new C1-R018 mutation
poll reference exists; all 53 identities and existing meanings retained.
No semantic authorization expansion.

## Linux AMD64 Go 1.26.4
* Historical 512 generated graphs, 15,947 cutoff observations, concurrency
  and live synchronized cancellation, depth/shape/admission controls pass.
  Eight previous deterministic streams are byte-identical. Old ordered trace
  stream has new capture payloads, not byte-identical; its counts match.
* New 42 heterogeneous graphs (3 loop counts × 7 multipliers, duplicated
  seed patterns), three input values each and independent big.Int output
  oracle; 6,174 balanced budget/cancellation frontier comparisons passed.
* Separately instrumented actual canonical/shared numeric evaluator:
  13,944 historical comparisons / 1,156,198 events, now with capture values.
  New 3,136 ordered comparisons / 341,778 events including 6,784 committed
  capture events with exact values read after actual slot binding. Trace
  includes spans, charge and lifetime, call enter/leave, restore, owned
  return, capture/discard and refusal. Capture values canonical read from
  returned value after publication; no proof of physical memory erasure or
  complete local mutation tracing.
* Deliberate omitted checkpoint, premature capture, swapped argument tokens,
  changed captured value adversarial controls caught; restored traces pass.
* Full ordinary regression, vet, focused Linux race and real CLI build pass.
  Canonical and candidate nested CLI both print 11 for nested.sic;
  old Runic still refuses nested invocation with empty stdout as expected.
  No Android result or general performance superiority established.

## Reproduction
From repository containing pinned Integration III, run
`bash fold.sh REPO NEW_OUTPUT qualify` with exact Go 1.26.4.
The isolated candidate reconstructs in NEW_OUTPUT, checks exact Git tree,
tests historical and heterogeneous gates, regression/vet and Linux-focused
race only, CLI checks, ordered value traces, evidence hashes and actual fault
controls. Android race explicitly omitted. No checkout changes. After
successful qualify, separately run `bash fold.sh REPO NEW_OUTPUT measure`
when the device is cool and otherwise idle. Preserve raw output; no claimed
physical result until owner runs it. Hardware/OS benchmark differences are
expected. Linux scheduler noise and same host competing load are limitations.

Performance harness includes canonical preparation (CHECK plus map),
nested full admission preparation, prepared invocation using same fingerprint
test helper, fresh preparation+invocation, actual batches of 16/64 repeated
invocations with a single preparation, and identical canonical-prepared
noise route. It is not a proof of throughput superiority; benchmark harness
includes test helper fingerprint overhead and alloc traffic. No timing
instrumentation in correctness candidate. A preliminary repeated run and
a separate small randomized trial are exploratory. Frozen expanded matrix
uses 4 shapes (1,2,3,128 loop iterations), 11 lanes, 4 paired repetitions
randomized within each of 3 independent process sessions (seeds 527–529).

## Expanded measured performance
528 actual observations, 12 paired observations for each shape/route.
Ratios canonical/candidate >1 favor candidate; allocation bytes per operation shown as first observation.
| Loops | Phase | median paired ratio | wins/12 | session medians | bytes canonical / nested |
|---:|---|---:|---:|---|---:|
| 1 | prepare | 0.233 | 0 | 0.239, 0.221, 0.209 | 86520 / 368916 |
| 1 | prepared | 1.745 | 12 | 1.747, 1.707, 1.983 | 4976 / 3808 |
| 1 | fresh | 0.278 | 1 | 0.265, 0.295, 0.266 | 91496 / 372726 |
| 1 | batch16 | 0.587 | 1 | 0.498, 0.766, 0.560 | 166137 / 429847 |
| 1 | batch64 | 1.155 | 8 | 0.989, 1.317, 1.070 | 404985 / 612652 |
| 1 | identical-code control / canonical prepared | 0.939 | | | |
| 2 | prepare | 0.205 | 1 | 0.187, 0.186, 0.278 | 86520 / 368918 |
| 2 | prepared | 1.702 | 11 | 1.721, 1.690, 2.007 | 7232 / 5296 |
| 2 | fresh | 0.270 | 0 | 0.333, 0.289, 0.251 | 93752 / 374212 |
| 2 | batch16 | 0.703 | 3 | 0.757, 0.703, 1.116 | 202232 / 453659 |
| 2 | batch64 | 1.173 | 10 | 1.093, 1.320, 1.141 | 549368 / 707891 |
| 2 | identical-code control / canonical prepared | 1.000 | | | |
| 3 | prepare | 0.191 | 1 | 0.152, 0.228, 0.191 | 86520 / 368915 |
| 3 | prepared | 1.657 | 9 | 1.460, 1.827, 1.749 | 9488 / 6784 |
| 3 | fresh | 0.235 | 0 | 0.227, 0.263, 0.230 | 96008 / 375702 |
| 3 | batch16 | 0.752 | 2 | 0.995, 0.389, 0.734 | 238330 / 477471 |
| 3 | batch64 | 1.215 | 9 | 1.280, 0.886, 1.436 | 693752 / 803131 |
| 3 | identical-code control / canonical prepared | 1.041 | | | |
| 128 | prepare | 0.220 | 0 | 0.281, 0.196, 0.220 | 86520 / 368926 |
| 128 | prepared | 1.785 | 11 | 1.649, 1.606, 2.119 | 291494 / 192789 |
| 128 | fresh | 1.245 | 8 | 1.669, 0.980, 2.004 | 378018 / 561730 |
| 128 | batch16 | 1.966 | 12 | 2.677, 1.844, 1.805 | 4750429 / 3453813 |
| 128 | batch64 | 1.684 | 10 | 1.955, 1.684, 1.130 | 18742456 / 12707720 |
| 128 | identical-code control / canonical prepared | 1.088 | | | |

Prepared results favorable in these workloads; preparation and short fresh cost unfavorable, 16-invocation short batches still lose, 64-invocation short batches modest/mixed. Sustained fresh session two is unfavorable, but actual sustained batches favorable in the observed sessions. Noise and shared host limit general timing claims. No automatic dispatch, no speed-based adoption, no peak-memory measurements. Batch allocation traffic is cumulative, not retained memory.

Fresh exact tree reconstruction via the staged Fold runner on Linux passed the full test/vet/focused-race gates, all ten decoded evidence hashes, value trace and all four evaluator negative controls. Sustained witness independently computes 32642 through both actual CLI routes (sustained.sic); no physical Fold result yet.
