# CLQ.2a — resource charging and cancellation boundary pilot

Status: **bounded experimental correctness qualification**, not whole-language
performance equivalence. This advances the staged CLQ.2 contract; no production
modification, integration, public performance claim, or replacement of the
canonical reference is authorized.

## Pinned references and method

- Canonical runtime: `ef70e8da56827e913befd8228362f090f64dc88d`, tree
  `b212c327553c8b877734de411fd02b5c46175e29`.
- Original Runic R.2b and preferred numeric direct-PC R.3b.1a via its pinned
  setup, latter `3fab5584f4cf554949fe0a6bb6cc66700261d123`, tree
  `74dca5e14a51df328dcc18d534c30e4faefe0c29`. No lazy provenance candidate.
- Previous comparison: CLQ.1b numerical qualification at
  `66189d349315afc57c82dc1f3e10a9d15a700790`.
- Go 1.26.4, PGO off. Python 3 standard-library arbitrary-precision integer.
- Source-only scratch overlay; canonical execution remains the differential
  authority. Trace-only hook observes actual persisted local x after canonical
  establishment; no hook exists in the separate timing overlay.

Five concrete witnesses: ordinary two sequential mutations; first mutation
committed followed by the second mutation's exact 65,536-bit ceiling refusal;
zero and one ordinary loop iterations (including terminal false attempt);
and interrupted/successful local initialization. The two-mutation input
`2^65535 - 1` first increments to `2^65535`; multiplication by two must refuse
without publishing the second result.

Canonical, original Runic and compact PC Runic compare full fingerprints
(including structured code/cause/source span, logical steps, numbered
cancellation observations, invocation call restoration and ordered internal
trace) and separately check initializer slot establishment and immutable
inputs. The source-role map given to external implementations contains only
source AST offsets and sweep dimensions, not a checkpoint trace or expected
outcomes. Python and Go directly implement the witness, using status returns
rather than requiring exception overhead, and independently calculate exact
arithmetic and checkpoint outcomes. Both operate on their own values; last
committed value, return and published initializer are compared by SHA-256 of
the canonical decimal representation. This avoids retaining unnecessary
19,729-digit strings in every row. Refusal spans are exact start/end offsets
within the same specified source manuscript; SIC-internal comparison also
checks the full canonical span struct. No external frontend/admission or
general SIC semantic verifier is claimed.

Sweep from budget 0 through complete uncancelled charge count +1; from no
injected cancellation through complete uncancelled numbered poll count +1.
For the numerical refusal witness the reference terminates at that refusal,
not a nonexistent success path. The test distinguishes resource-only cutoff
cases (no injected cancellation), cancellation sweeps at full budget, and
competing resource/cancellation cutoff cases. The cancellation oracle is
deterministic injection at numbered observations, not proof about asynchronous
scheduler behavior across systems.

## Exact outcome qualification

| Case set | Rows |
|---|---:|
| Resource/no injected cancellation | 61 |
| Cancellation/full terminating budget | 84 |
| Other combined cutoffs | 1,022 |
| Total unique witness/cutoff combinations | 1,167 |

All 1,167 rows matched across each of the five implementations (5,835
qualification invocations, not independent statistical trials). The three
SIC paths returned identical full internal fingerprints. Two external direct
implementations matched all 1,167 projected observable rows independently.

| Outcome | Count |
|---|---:|
| Exact success | 16 |
| Logical step limit refusal | 568 |
| INTEGER numerical ceiling refusal | 4 |
| Cancellation refusal | 579 |

Both external implementations' negative controls independently detected
250 changed outcomes when the uncharged pre-mutation lifetime checkpoint
was skipped, and 184 when the terminating false-guard charge was skipped.
These are 434 distinct witness/cutoff discrepancies per negative-control
set, not additional independent random observations.

The complete normalized canonical rows, exact span-role specifications,
raw-output hashes for each lane, discrepancy deltas for each negative control,
and outcome counts are under `results/`. Identical external normalized rows
are coalesced only after exact equality; the reproduction script regenerates
all original JSONL streams. Resource exhaustion and numerical ceiling share
C1-R001 but are distinguished by exact causes. C1-R018 retains cancellation
precedence, including coincident cutoffs.

## Scope and next gate

This is a narrow matched governed contract for the five concrete witnesses.
External implementations do not perform SIC source-plan admission, general
lexical resolution, protected observation governance, caller capture across
nested WORKs or external effects. No language-wide comparison or production
claim follows. Logical charge and cancellation numbers are not CPU instructions.
Next expand to larger loops, independent ownership/lifetime witnesses and more
external languages, then separately qualify full fresh admission and process
boundaries. Preserve CLQ.1a and CLQ.1b independently.

## Prepared execution timing pilot

The primary timing compares identical concrete witness/cutoff combinations in
six lanes: canonical, original Runic, direct-PC Runic, identical-code PC
placebo, Python status implementation and Go status implementation. Timing is
separated from trace qualification: no trace construction, decimal conversion,
hashing or source-plan preparation occurs in the interval. Inputs and
independent expected outcomes are prepared first. Timed calls check return or
refusal, code/cause/offset, exact logical steps, numbered cancellation
observations and restoration. Last committed private local and initialization
state are checked during the untimed qualification (and external preflight);
a timing hook exposing private local values would perturb the SIC path.
External status comparators do not construct executable plans or perform
source admission. They are purpose-built witness algorithms, not arbitrary
SIC interpreters or claimed fastest possible implementations.

Two sessions on separate pinned CPUs of the same Linux AMD64 EPYC 9V74 host;
Go 1.26.4, PGO disabled, GOMAXPROCS=1; Python 3.12.16. Rotated ordering, reversed
second session, one warmup block followed by six retained paired blocks per
case; 25 ms calibration followed by equal-call timed measurement. All 588
primary rows retained in the raw CSVs (504 after warmup). Timing excludes
process launch. All lanes perform their own run and use their own storage;
fixed input and bounded witness comparisons are not claims about full
arithmetic, application workloads, asynchronous cancellation or language
throughput.

Primary run PC faster than the Python closure-based status comparator in 80/84
pairs across seven cutoff cases (median Python/PC ratio 1.132–3.358 by case).
Go status comparator led PC on small witnesses by roughly 3.6–12.3x;
near-ceiling numeric refusal was mixed (Go/PC latency ratio 0.836,
sessions 0.743/1.012), and cancellation before commitment favored Go.
Identical-code PC-placebo produced material apparent differences, including
1.103x paired median in the wide-refusal case. These observations warrant
replication and comparator challenge, not a general claim of superiority.

The Python comparator allocates nested functions per invocation, so a second
independently qualified class-based status implementation removes that cost
and pre-resolves expression-role labels. It preserves all 1,167 oracle
outcomes and both negative-control sets. This challenge is mandatory before
interpreting the primary Python timing; it adds an alternate implementation
not a third external language.

### Challenge outcomes

Two additional sessions, four rotating retained comparisons per case after one
warmup, 280 raw rows / 224 retained, compared PC, identical PC placebo,
original Python and class-based Python. Across all seven cases, PC won
52/56 comparisons against the improved Python comparator; the identical
PC-placebo won 53/56. Both sessions were favorable in median per case.

| Prepared witness | Improved Python/PC latency ratio | Improved Python/PC-placebo |
|---|---:|---:|
| Near-ceiling second-mutation refusal | 2.027x | 1.800x |
| Wide cancellation before first commit | 1.273x | 1.106x |
| Two successful mutations | 2.011x | 2.166x |
| One iteration, successful return | 2.699x | 2.590x |
| One iteration, logical budget refusal | 1.913x | 1.817x |
| One iteration, coincident cancellation/budget | 2.096x | 1.986x |
| Interrupted initializer | 1.294x | 1.070x |

Ratios above 1 favor Runic. The smallest cancellation/initializer differences
are comparable to the observed reference noise; the larger gaps look promising
for the particular prepared direct witness implementations. This strengthens
the evidence that comparing the cost of matched obligations matters. It does
not establish language-wide superiority or the fastest possible Python
implementation. A direct generated Python function, reduced checkpoint
representation, or extension/native comparator could change the result;
compare only the stated Python code and the stated Go math/big/status code.
Do not treat arbitrary manual per-language modeling as source-fidelity
verification. Additional realistic large workloads and faster legitimate
external implementations must be evaluated before drawing adoption conclusions.

Disposition: accept the bounded correctness pilot; preserve the exploratory
timing and Python challenge, including the mixed Go near-ceiling comparison
and the substantial Go advantages on short witnesses. No integration or
external performance claims. Next qualify richer combined governance cases,
then optimized independent comparators at larger scale (CLQ.2 continuation).

An independent scratch replay of the final reproduction script reproduced all archived correctness output hashes and evidence files byte-for-byte (CLQ2A_REPRODUCTION_PASS). Timing is intentionally not byte deterministic.
