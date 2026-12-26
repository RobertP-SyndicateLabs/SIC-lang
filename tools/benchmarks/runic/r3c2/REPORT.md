# R.3c.2 - Invocation-conditional verified specialization

## Scope and architecture

This explicitly authorized research candidate starts from immutable main
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2` and the previously preserved
R.3c.1a research checkpoint
`3587268746a07ce6a481b511980490dcb7b20348`. The retained original numeric
representation remains authoritative for unrestricted exact execution.
All ordinary CHECK, independent source fidelity, regeneration, structural
verification and private admission are still performed by PrepareRunicPreview.

The experiment isolates an explicit finite optimization premise. The timing
and main qualification matrix use hypothetical intervals a in [-10,10000],
b in [0,10000], inherited from R.3c.0. These are not new language limits,
not assumed from observed inputs, and not a proposed production threshold.
Additional cases use independently checked point domains at signed int64
endpoints and overflow-implying endpoints. No special route is authorized
for any unknown premise.

The existing optimized fact supplier constructs a certificate under the
proposed finite intervals. An independent projection checker verifies
all control-flow obligations via fcVerify, including every entry premise,
reachable predecessor and loop back edge, and compares every actual record
against the verified original stream. It independently checks exact
mathematical operand and result bounds for the only allowed private
substitutions (14-17 to 24-27). All non-opcode fields and unmodified
records must match. Both actual projected code and domain are copied into
private storage prior to admission. The proof graph is not retained. A
certificate that cannot authorize any substitution yields no conditional
variant. Evidence of a malformed claim rejects the candidate projection,
not the original language invocation. Private variant construction has
no public CLI/API exposure.

The ordinary public-style invocation parses decimal INTEGERs into private,
immutable canonicalArgument values. The original invocation checks,
resource tick, authority, arity, contextual validation and typed binding are
unchanged. At the existing body-dispatch point, one eligibility call checks
exact normalized INTEGER values (rejecting observation, taint, wrong type,
wrong arity, any wide value outside finite int64 intervals, and all out-of-domain
values). The original invocation frame contains exactly these immutable
values. Eligible invocations execute the independently checked private
projection, using the unchanged R.3c.1a evaluator. Ineligible invocations
execute the original generic plan exactly once. No new logical resource
charge or cancellation poll occurs; no post-effect fallback is possible.
All mutation publication, cancellation and diagnostic behavior remains in
the original dispatch machinery and evaluator.

Unlike R.3c.1a, both operation arrays are retained when a variant exists.
Only the streams' code arrays differ; independently admitted source,
constants, provenance and checked WORK remain shared immutably. This is
an explicit retention cost of supporting both paths, not a claim of a
compact single-stream representation. No selective supplier, lazy spans,
direct lowering, alternate verifier, blocks, native backend, public syntax
change, or production source integration is included.

## Qualification records

- 60 historical fixtures: 28,945 full fingerprint/API prefix comparisons.
  394 of 419 static arithmetic sites proved across 57 conditional variants.
  Every fixture exercised two eligible input vectors and an outside-domain
  vector (possible absence of a proved site still uses the generic plan).
- Boundary and mutation/invalidation cases: 4,096 prefix comparisons;
  12 invocation inputs selected a variant, 25 used generic. Exact signed
  endpoints, finite operands with nonfinite result, promotion/demotion,
  65,536-bit ceiling, early/mid/late numbered cancellation and budget
  refusal including coincident cutoff, all four private arithmetic kinds.
- 171 rejected independent adversarial projection/authority controls:
  altered opcode/operand/reserved/span, source/WORK, missing reachable
  states and back edges, stale origins, unsupported or expanded premise,
  incorrect result range, wrong arity and specialized external records.
  A conditional certificate cannot authorize the unrestricted checker.
  Post-admission mutation of submitted operation array, domain and certificate
  cannot change the installed guarded variant. Five typed eligibility
  controls reject arity, protected value, observation and incorrect type.
  18 invalid input/cancellation API outcome comparisons.
- Independent big.Int replay: 24 finite-domain samples, 230,952 PC visits,
  14,631 arithmetic visits, 9,933 of which are specialized. This independently
  checks bound membership, binding liveness and exact mathematical outcomes
  across concrete reachable paths. It is not a governor or proof of
  exhaustive language correctness. For example, the wide-shaped witness here
  uses finite a=20 to reach the conditional path; the timed wide-out shape
  instead uses the actual 1024-bit input and necessarily falls back.
- 128 concurrent mixed inside/outside invocations using the same private
  variant, plus 32 independently admitted variants.
- See archived full test, diagnostics reconciliation, vet and race logs.
  Android race, physical Fold performance, external deep implementation
  audit and actual OS cancellation of a public conditional route are not
  established. Numbered cancellation is qualified through actual invocation
  boundary. This experimental constructor is private and test-only.

## Measurement protocol

Generic and identical-code noise use the same original exact private
operation stream; unconditional uses the independently qualified R.3c.1a
candidate, conditional uses only the present variant. Every lane runs in the
same research binary (generic dispatch includes the shared nil-variant check).
Generic/noise are not the unmodified main binary, so these comparisons
isolate candidate cost rather than measure an absolute main speedup.
Prepared excludes admission; fresh includes complete original admission,
proof supply/check/projection and actual invocation; prepare excludes body
execution but includes independent original and projection admission.
No diagnostic tracing in timed execution. Every timed invocation checks
its result or refusal, independently checked against canonical and closed
form mathematical oracles where applicable. Invocations have the exact same
budget and cancellation setup. Outside-domain counter and wide witnesses
exercise the actual fallback. Guard-only microbenchmarks use the precise
eligibility method with input construction excluded. Batch timings include
one complete admission followed by 1/4/16/64 actual separately governed WORK
invocations, with no cross-WORK caching, to measure amortization directly.

Linux AMD64 Go1.26.4, PGO off, GOMAXPROCS=1 and two sequential pinned CPU
sessions per campaign; positions rotated and reversed, designated block
zero excluded. Long focus sessions repeat selected shapes. Reference/noise
controls share identical code. Allocated bytes/counts are cumulative
allocation traffic; separately record forced-GC retained heap estimates
for batches of 128 plans and exact operation-array/guard capacities.
No assertion of peak memory or energy consumption.

## Results

The conditional independent proof mechanism clearly improves coverage.
Across the six original arithmetic-bearing workload shapes the previous
unrestricted proof authorizes 1/19 static arithmetic sites; the finite
premise authorizes 11/19. Concrete visited sites at 512 iterations:

| Shape | Dynamic arithmetic visits | Conditional native sites visited | Coverage |
|---|---:|---:|---:|
| Counter | 512 | 512 | 100% |
| Accumulation | 1,024 | 512 | 50% |
| Conditional accumulation | 1,024 | 512 | 50% |
| Fresh local | 2,048 | 1,536 | 75% |
| Nested | 5,120 | 3,584 | 70% |
| Wide-shaped (bounded a) | 1,536 | 512 | 33.3% |
| Bounded | 5 | 5 | 100% |
| Dense | 3,072 | 2,560 | 83.3% |

The real wide-out witness exercises the generic fallback. In the standard
six-shape finite matrix at 512 iterations the conditional count is 7,168
of 11,264 arithmetic visits (63.64%). Across the complete 24-sample concrete
replay, 9,933 / 14,631 = 67.89%. The arithmetic site count is not a measured
execution-speed improvement.

The essential invocation guard costs only a few nanoseconds and no
allocations, in isolation:

| Guard | Primary ns | Focus ns | Bytes/allocs |
|---|---:|---:|---:|
| Inside | 4.986 | 4.700 | 0/0 |
| Identical inside control | 4.600 | 4.787 | 0/0 |
| Outside | 4.395 | 3.906 | 0/0 |
| Wide outside | 2.813 | 2.912 | 0/0 |

This is the already-parsed guard only, not full body invocation cost.
More importantly, the counterfactual negative control removing the guard
while retaining the projection fails the real execution comparison:
canonical and generic return -27670116110564327413 for the out-of-domain
MAX_INT64 arithmetic witness; without the guard, specialized execution
returns -9223372036854775797. The qualified evaluator has the guard
restored, so this precedent is caught, not admitted.

### Proof and admission costs

Medians of component-only observations (microseconds, no source admission):

| Shape | Unrestricted supply | Conditional supply | Conditional supply identical control | Conditional verified installation |
|---|---:|---:|---:|---:|
| Counter | 16.47 | 19.50 | 17.93 | 10.75 |
| Nested | 116.48 | 128.28 | 122.34 | 45.04 |
| Dense | 80.53 | 80.16 | 79.78 | 35.43 |

The installation lane starts with a constructed certificate and claimed
projection and independently validates and copies it. Supplier and
install measurements do not include the claim-construction or original
admission/caller API overhead. Do not add component medians to derive a
total measured fresh workload. Full preparation, longer focus samples:

| Shape | Generic us | Conditional us | Allocations generic -> conditional | Allocated bytes generic -> conditional |
|---|---:|---:|---:|---:|
| Counter | 87.72 | 132.94 | 288 -> 533 | 85,404 -> 106,301 |
| Bounded | 142.26 | 202.61 | 487 -> 987 | 170,944 -> 203,362 |
| Dense | 254.34 | 384.30 | 707 -> 1,403 | 217,699 -> 294,655 |
| Nested | 270.32 | 443.14 | 763 -> 1,586 | 241,284 -> 343,034 |

Retained heap estimates (median of three forced-GC 128-plan batches; exact
operation-array capacity separately recorded):

| Shape | Generic retained B | Unconditional B | Conditional B | Generic -> conditional operation capacity B |
|---|---:|---:|---:|---:|
| Counter | 6,374 | 6,374 | 7,190 | 544 -> 1,120 |
| Nested | 19,366 | 19,366 | 21,654 | 1,920 -> 3,968 |
| Dense | 18,694 | 18,694 | 20,982 | 1,808 -> 3,856 |

Domain array capacity is 32 bytes in each conditional case. The estimated
conditional retained-heap penalty is ~11.8-12.8%. It reflects the retained
alternate code stream and checked premise, not proof-graph retention.
Prepared execution allocation traffic is generally unchanged because the
guard adds no allocations.

### End-to-end timings

Raw datasets: 2,640 primary route observations (2,112 retained), 1,288
longer focus route observations (1,104 retained), 480 actual-batch
observations (384 retained), 96 guard-only (80 retained), 120 component-only
(96 retained): 4,624 timing observations in total (3,776 retained). Separate
27 forced-GC memory observations. Every paired cell retained an equal number
of observations across lanes and sessions. Ratios >1 favor conditional.

Median across primary cells: prepared 1.002x (122/224 paired wins), fresh
0.843x (62/224), preparation only 0.732x (7/80). Identical-code control
median generic/noise ratios 0.983, 0.999 and 0.954 respectively. Comparing
conditional against noise directly gives medians 1.034, 0.866 and 0.772.
Thus the observed modest recurring benefit does not establish broad
improvement; fresh admission cost dominates many short invocations.

| Focus shape | n | Prepared vs generic | Prepared vs identical-code noise | Fresh vs generic | Fresh vs noise |
|---|---:|---:|---:|---:|---:|
| Counter | 512 | 1.095 | 1.046 | 0.909 | 0.950 |
| Counter | 10,000 | 1.054 | 1.020 | 1.061 | 1.017 |
| Counter-out | 512 | 1.004 | 1.064 | 0.847 | 0.864 |
| Counter-out | 10,000 | 0.997 | 1.001 | 1.015 | 0.985 |
| Nested | 512 | 1.054 | 1.028 | 0.875 | 0.796 |
| Nested | 10,000 | 1.001 | 1.029 | 0.941 | 1.056 |
| Dense | 512 | 1.013 | 0.957 | 0.822 | 0.826 |
| Dense | 10,000 | 0.970 | 0.944 | 0.898 | 0.975 |
| Bounded | 0 | 0.962 | 1.047 | 0.871 | 0.818 |

The longer counter512 prepared result (10/12 wins against generic,
7/12 against noise) is encouraging, not sufficient for adoption. At
counter10k the focus fresh result 1.061x (10/12 wins) shrinks to 1.017x
(7/12) against identical-code noise; primary fresh had only 4/8 wins.
Dense 512/10k fails to show sustained reliable full-route gains despite
83.3% dynamic arithmetic specialization coverage. Direct comparison to the
unrestricted R.3c.1a lane also remains mixed: median focus prepared conditional
advantage 1.015x, full fresh 1.005x, preparation-only 0.990x.

Actual amortization batches on the same 512-iteration workloads:

| Actual calls per admission | Counter | Nested | Dense |
|---:|---:|---:|---:|
| 1 | 0.848 | 0.906 | 0.853 |
| 4 | 1.020 | 1.008 | 0.977 |
| 16 | 0.999 | 1.049 | 1.088 |
| 64 | 1.049 | 1.005 | 1.118 |

Ratios are paired medians conditional vs generic, including admission.
Against identical-code noise, dense64 yields 1.060x (6/8 wins, conditional
vs generic 6/8 with both session medians favorable); counter64 0.999x;
nested64 1.034x. The dense16 result disagrees by session (0.917/1.246),
so a stable amortization crossover cannot be inferred from a simple
preparation-minus-execution estimate. Dense64 warrants targeted independent
replication if it becomes a realistic reuse profile. It is not a general
adoption threshold.

## Disposition

**Correctness-qualified conditional execution research; broad performance
adoption deferred.** The one-time guard is inexpensive and independent
checker/ownership/fallback evidence is substantive. It authorizes far
more native-width arithmetic visits than unrestricted proof alone. Nevertheless
proof/admission costs persist and the dual representation adds retained
memory. Not all dynamic arithmetic is equally expensive, and the current
interpreter's dispatch and other obligations persist per operation.
Observed performance improvement is mixed and frequently within the
identical-code noise bands. Preserve the candidate without combining it
with selective proof generation or other unadopted research. The generic
Integration I default and opt-in production preview remain untouched.

No general performance superiority, Android result, production safety
guarantee or permanent instruction encoding is established. Any narrower
production domain-policy mechanism, automatic dispatch, selective proof
combination, broader language support or retained-code optimization needs
separate design and qualification.
