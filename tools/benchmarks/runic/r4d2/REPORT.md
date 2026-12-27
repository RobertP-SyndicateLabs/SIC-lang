# R.4d.2 — prospective offline strategy holdout

**Disposition: correctness qualified; economic recommendation remains
inconclusive under its frozen prospective criterion. No automatic
selection, runtime change, or production adoption.**

We tested the R.4d.0 additive-cost hypothesis prospectively, with
three deliberate transfers to structurally new programs and four
uncertain/negative-control scenarios. The frozen model chose D
on 3 of 28 true preparation-plus-invocation batches. All three were
actually eligible for independently verified specialization; none
had a qualifying performance advantage under the predeclared
dual-control, both-session criterion. None established material
disadvantage under the symmetric criterion either. The correct
disposition is **inconclusive**, not arithmetic failure, not evidence
of improved general policy, and not justification for retuning to
these now-observed holdout cases.

## Authentication and order of work

- Research/evidence pin `53ad8c6da465849d6908f65bc61ec2f9c1a097a0`.
  Maintained Integration I `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`
  remains untouched.
- Routes C and D are the exact isolated original R.4c.4 explicit
  slot and conditional explicit-slot paths. C-noise and D-noise
  use the identical underlying C/D functions. No R.4c.5, R.4c.6
  combination, native lowering, or change in candidate code.
- Frozen R.4d.0 Linux training only; exact corpus, domain,
  expected mathematics, model, recommendations and qualification
  criterion authenticated before any heldout build or timing.
- `FREEZE_SHA256SUMS` SHA256
  `78bfd8004771a091e51893098fed82faa9f931700c2083aef68997e3b59e7f7a`.
  Freeze recorded 2026-12-27T04:22:02Z. Independent root confirmation
  04:22:18Z in `root-receipt.txt`. Corpus SHA256
  `fa8ba71061ccded4b872cc1f73185f726be5801d2a915fe0d2af59c036b467f4`;
  predictions
  `67a84187e062a2c19b7674065fa6bf37e7781259c7c576c7ee3e0c47552f720d`.
- Protocol scripts (actual qualifier, Go/trace harness, runner,
  offline overhead and independent score) hashed before heldout work:
  `PROTOCOL_SHA256SUMS`
  `db09900528d58316efefbb23a70f7a101b38edd7545bb38589f9334aa7262860`.
  Cloud volume replacement before build required reconstruction
  of both freeze/protocol, and every original file hash and both
  manifest hashes matched exactly. No refrozen predictions. Private
  backup and recovery logged.
- `results/order.log`: qualifier began 04:49:41Z, recovered from
  interrupted race compile with saved complete qualifier/suite/vet
  at 04:53:36Z, all gates complete 04:55:32Z. Session 1 04:56:16Z –
  04:56:50Z, saved privately before session 2 04:57:21Z –
  04:57:56Z, offline overhead complete 04:58:12Z. No performance
  inspection between sessions and no candidate rerun. Original
  protocol unchanged; session1 segmentation only to securely
  preserve complete raw data (see `results/session-segmentation.txt`).
  Frozen and benchmark hashes rechecked at each boundary.
- Linux AMD64 Go 1.26.4, AMD EPYC 9V74, verification build
  GOMAXPROCS=2/-p=1 per coordinator resource directive (the
  original qualifier requests GOMAXPROCS=4; a build-only Go
  wrapper overrode parallelism, not code). Timing on CPUs 0/1
  separately, pinned GOMAXPROCS=1, PGO off, target 30ms,
  exclusive coordinator slot. No physical Fold result or
  strategy performance claim on Android.

Full preregistration in `PREREGISTRATION.md`, frozen deterministic
generator in `freeze.py`, exact predictions in `predictions.json`,
all exact source bodies plus independently evaluated mathematical
oracles in `corpus.json`. No heldout timing enters those files.

## New qualification: semantics remain authoritative

Original R.4c.4 historical 28,945 prefix/API cases, 4,096 boundaries,
230,952 independently checked concrete positions/9,933 specialized
arithmetic visits, 152 adversarial variations rejected, 128 shared
invocations and 32 independent admissions, live cancellation inside
and outside-domain, full regression/vet and focused Linux race passed.
Deliberate omission of D's guard still fails with wrong exact INTEGER
result; guarded source restored before benchmark build. Original
28,945 ordered execution traces and 6,157 CLQ witnesses per each
of four original routes pass again.

New corpus: six body shapes, seven measurement scenarios, 54
small/boundary inputs. Canonical/A/C/D exact fingerprint/API:
14,527 bounded prefix comparisons plus ten complete timing-witness
comparisons with independent exact Python arithmetic oracle, six
unknown-premise exact slot fallbacks, 32 mixed concurrent shared
invocations and eight independent concurrent prepares; all pass.
Separate trace binary repeats 14,527 exact ordered PC/slot/last
committed state comparisons (A/C/D), including 21 actual commits
to wide 9223372036854775808 and 21 actual commits to small
9223372036854775806 in the width-cycling witness. The instrumented
binary was never measured.

| New shape | Guard domain witness | Proved/static arithmetic | Actual behavior |
|---|---|---:|---|
| branch-step | a=20,b=512 | 3/3 | Input-origin branch and step-two loop, eligible |
| split-square | a=20,b=512 | 4/6 | Branch-split nonlinear accumulation, partial specialization |
| variable-grid | a=20,b=512 | 4/5 | Branch-dependent inner extent, partial specialization |
| forced-wide | a=20,b=512 | 0/1 | Source-literal wide, independently no variant despite in-domain args; exact fallback |
| boundary-cycle | a=20,b=512 | 1/5 | Width promotions/demotions remain exact, only proved site may specialize |
| event-stop | a=3,b=512 | 2/2 | Early BESTOW, 51 logical steps despite nominal b=512 |
| split-mixed | cycle 20,10001,9223372036854775808,3; b=512 | 4/6 | first/fourth eligible, second/third outside exact fallback |

Short cases: 15 eligible, 36 outside, three in premise with no actual
variant (forced-wide). Full split-mixed exact results including
9223372036899385600 on wide input. These independently verified
guards and semantics are not provided by a cost hint. The economic
classifier abstained on early exit, mixed input, width cycling and
source-forced wide. The first two can be valid but economically
uncertain in-domain calls; guard true does not make them winners.

## Unaltered prospective performance test

All 42 cells: seven scenarios × (prepare, prepared, actual batches
N=1/4/16/64), four routes, one discarded warmup + four rotated retained
blocks per session, reverse ordering session 2. 1,680 actual timing
rows, 1,344 retained; 336 complete paired four-route blocks.
Raw text exact gzip archives and raw hashes; independent scorer
verifies balanced blocks, positive timings/counts, actual eligibility,
exact frozen files and all rows. Workload sources and eligibility
were not changed after seeing measurements.

Primary model used max historical session-median admission premium
p and min historical session-median saving s across C and C-noise:
N*s-p, >=5% historical C projected elapsed margin and positive s.
Lexical mapping by depth and loop arithmetic count only; no proof
authority. Secondary observed extrema conservative transfer required
max observed p/min observed s instead; always abstained. N counts
complete actual calls to one admitted plan, not inner b. Each measured
batch pays full original prepare then actual independent invocations,
checking exact output inside timing. Prepare and prepared diagnostics
aren't training data or used to retune the frozen model.

### The three predeclared positive recommendations

Pooled paired time ratios >1 favor D:

| Frozen D choice | C/D | C-noise/D | C/D session 1 / 2 | C-noise/D session 1 / 2 | Eligible | Result |
|---|---:|---:|---:|---:|---:|---|
| step N64 | 0.987 | 1.101 | .934 / 1.030 | 1.121 / 1.101 | 64/64 | inconclusive |
| grid N16 | 1.082 | 1.155 | 1.153 / .738 | 1.193 / 1.115 | 16/16 | inconclusive |
| grid N64 | 1.126 | 1.078 | 1.124 / 1.126 | 1.078 / 1.061 | 64/64 | inconclusive |

Even grid64, which looks encouraging against one reference, fails the
frozen dual-control/noise criterion. Its minimum of the four
candidate/control median elapsed reductions in session2 is 5.635%,
but max same-code median absolute fractional variation is 11.677%.
Grid16 session1 minimum reduction 10.501% vs 7.333% same-code
noise favorable; session2 minimum -69.547%, noise 64.694%.
Step64 session1 minimum -7.208%, noise 38.948%; session2 2.843%
minimum is below 5% threshold (7.063% noise).

No claim of a dependence-free statistical bound; the criterion is
predeclared conservative screening, based on four pairs per session.
Neither D nor its exactly identical D-noise label receives preferential
treatment. **All 28 batch cells inconclusive**, including unfavorable
small-work routes. The primary abstained 25/28; none of the abstentions
met the robust favorable criterion. The extrema rule abstained 28/28
and therefore cannot establish useful predictive coverage. All
eligible-intent predictions' sampled calls verified actual eligibility;
economic uncertainty is separate, not a failure of mathematical proof.

For context (pooled medians only, not qualification):

| Scenario | N=1 C/D | N=4 | N=16 | N=64 |
|---|---:|---:|---:|---:|
| step-homogeneous | .758 | 1.039 | 1.068 | .987 |
| split-homogeneous | .838 | 1.016 | 1.097 | 1.044 |
| grid-homogeneous | .826 | .930 | 1.082 | 1.126 |
| wide-source | .921 | .962 | 1.002 | .917 |
| width-cycle | .932 | 1.009 | 1.112 | 1.028 |
| early-exit | .705 | .712 | .799 | .799 |
| split-mixed | .853 | .910 | .869 | .971 |

Outside-domain behavior, no specialized variant, and dynamically wide
arithmetic are not error cases. Ineligible wide-source N16 even
appears marginally favorable vs C pooled (1.002), with no specialization;
again positive timing ratios alone cannot establish a semantic fact.

## Offline cost and regret

The measured Python in-memory recommendation function, inputs and
training already loaded, 1,000 matrices of 28 per repetition, five
repetitions; median **1,719.703 ns per recommendation** (1.720 us).
This excludes file parsing and process startup and is not a proposed
runtime selector cost. No calls to SIC or external systems. Charged
once per modeled scenario/N decision including abstention only as
an offline sensitivity, not inserted into user computation.

Preregistered regret = (choice time − min(C,D))/C per matched block;
equal-cell mean by session. Net saving = (C − choice)/C. Positive
net saving better. Percentages:

| Strategy | S1 regret | S2 regret | S1 net saving | S2 net saving |
|---|---:|---:|---:|---:|
| Always C | 8.401 | 5.799 | 0 | 0 |
| Always D | 14.350 | 22.977 | -5.949 | -17.178 |
| Frozen median model | 8.250 | 7.647 | +0.151 | -1.849 |
| Median model incl offline overhead | 8.743 | 8.200 | -0.341 | -2.402 |
| Extrema abstention incl overhead | 8.894 | 6.352 | -0.492 | -0.553 |
| Identical C-noise placebo | 29.125 | 19.265 | -20.724 | -13.466 |

The comparator min(C,D) is an observed paired ideal, not a production
oracle. Placebo demonstrates actual host noise/data sensitivity; do
not interpret as a code speed difference. Raw absolute saving sums
and cell distributions reported independently in
`results/derived/policy-cells.csv` and `policy-summary.csv`. Sum of
times weights longer cells much more than equal-cell relative regret
and is not a forecast production mix; consequently no aggregate
speed claim based on sums.

Prespecified success required every recommended D cell favorable, net
equal-cell mean gain after actual measured offline overhead in both
sessions, and lower regret than C in both sessions. None established.
The symmetric material-disadvantage criterion also did not qualify
any of the three predictions as definite harmful choices, so the
predeclared disposition is INCONCLUSIVE rather than rejected on a
certain material false prediction.

## Conclusions and limits

The weak lexical features used here deliberately ignore actual dynamic
counts: step's inner loop differs from counter in stride/input origin,
split's arithmetic density doesn't require same specialized fraction,
variable-grid conditional extent describes a different execution cost,
early exit's nominal b is irrelevant to actual early return. Models
must be allowed to abstain, and verified legal routes must not be
confused with economic recommendations. Prospective evidence does not
authorize using N=16/64 or any other fixed threshold in real Runic.
No tuning to these results (they are now observed and no longer
heldout). Preserve current explicit route/default and generic exact
fallback. Further research would require new separately preregistered
unseen source corpus, more independent sessions and host diversity,
real preparation reuse, robust workload/qualification features and
actual shadow-controller overhead—without changing semantics or
silently narrowing INTEGER inputs. R.4d.2 neither implements nor
authorizes such a controller.

Archive includes both successful and negative controls, exact manifest,
initial interrupted race log (empty; not a completed result), recovered
successful race, full Go suite/vet, traces, raw rows, independent
scorer and recorded overhead. No retained-memory experiment, new
physical-device run, energy measurement, or universal performance
claim. Main and all historical candidates unchanged.
