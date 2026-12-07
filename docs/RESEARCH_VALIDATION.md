# SIC Research and Validation

## Scope

This record distinguishes experimental findings, adopted
architecture and contextual executable qualification.

The completed milestone is Phase 7D / R4 developer preview.

## Phase 7D engineering

The development campaign established:

- Explicit-flow expression output confidentiality.
- ARCWORK confidentiality and failure containment.
- Adaptive exact INTEGER arithmetic.
- Canonical value representation.
- SIGIL storage encapsulation.
- Representation-aware assignment, invocation and return paths.
- Contextual representation preservation.
- R4 visibility and snapshot construction.

## Expression confidentiality

The initial expression-output repair reproduced a baseline
of 24 passing and 24 failing cases.

After repair:

- 48 of 48 permanent regression cases passed.
- 48 of 48 independent native CLI cases passed.
- All 16 public output cases were preserved.
- All 32 protected output cases were redacted.
- No synthetic protected marker disclosure was observed.
- 4,800 repeated confidentiality leaf executions passed.

This is bounded explicit-flow evidence, not comprehensive
information-flow verification.

## Representation research

The research campaign examined unified and separated
representation domains, snapshot allocation strategies,
visibility lookup, maintenance overhead and retained heap.

Experimental configurations are not automatically
production architectures.

## D5R allocation qualification

The combined research evidence includes:

- 1,200 pilot timed lifetimes.
- 72,000 comparative timed lifetimes.
- 60 comparative profiles.

Independent review reproduced the grouped metrics and
comparative allocation findings.

Allocation agreement was exact across all 60 profiles.
Byte agreement was exact across 57 of 60 profiles.

The remaining three profiles were evaluated under a
secondary byte tolerance selected after measurement.

The original strict comparative acceptance was not achieved.
Bounded allocation support was established by the review.

The findings concern the measured research configurations,
not total allocation behavior of every SIC program.

## Retained heap qualification

The retention campaign recorded:

| Measure | Result |
|---|---:|
| Replicated cases | 2,880 |
| Heap observations | 20,160 |
| Explicit observation GC calls | 40,320 |
| Matched comparisons | 480 |
| Bounded equivalent comparisons | 480 |
| Retention exceptions | 0 |
| Zero-clone controls | 1,440 |
| Zero-clone exceptions | 0 |

The preselected comparison tolerances were 2,048 bytes
and eight objects.

These observations do not prove absence of every possible
memory leak or establish secure memory erasure.

## Production adoption

R4 adopts unified representation storage, direct visibility
lookup and on-demand visible snapshot capacity discovery.

The production candidate passed targeted regression,
full regression, static analysis and executable construction.

## Contextual acceptance

| Measure | Result |
|---|---:|
| Authenticated regression tests | 250 |
| Concurrency-related tests | 9 |
| Finite program comparisons | 51 |
| HTTP response comparisons | 33 |
| Negative execution case | PASS |
| Additional measured workloads | 12 |
| Additional paired executions | 600 |
| Individual measured executions | 1,200 |
| Untimed warmup executions | 24 |
| Additional correctness exceptions | 0 |

The HTTP review resolved 27 initial expected-body
discrepancies caused by omission of the established
trailing newline from the test oracle.

The correction was supported by the existing response
writer implementation. No runtime repair was required
for that exception resolution.

Seventeen authentic programs were outside the contextual
execution coverage.

Concurrency-related regression tests do not establish
comprehensive race freedom.

## Contextual performance

The final campaign measured paired process-level execution
latency on Android ARM64.

| Classification | Profiles |
|---|---:|
| Timing unstable | 10 |
| No consistent material difference | 2 |
| Qualified consistent improvement | 0 |
| Qualified consistent regression | 0 |

Performance acceptance remains false.

The campaign establishes contextual correctness within
the executed scope, not universal performance superiority.

## Developer preview construction

The final release build was byte-identical to the
authenticated production executable.

Full regression and Go static analysis passed.

Nine CLI smoke checks passed before installation and
nine passed after installation.

The developer preview archive contained 43 manifest-verified
files.

The original executable was preserved for rollback.

## Evidence integrity

The combined research checkpoint was preserved with
SHA-256:

    82bc4a059ebfaa68f58ff9e3e6a1a63afa442f33ca3aa15915023865f8150180

The final contextual qualification summary SHA-256:

    34502da280945ecb1c85ea0eb7731bb3292eaf8b5be013cf5ed0eab82d400a

The developer preview construction summary SHA-256:

    db0d90a2b1e417d83e5c4b96b35b258ace18dc2e850ad009cf81033ed8afca0c

The development environment preserved 8,217 historical
research evidence files.

These digests identify retained local evidence. They do not
mean that the complete raw evidence corpus is included
in this repository or independently reproducible from
this document alone.

## Remaining limitations

- Universal performance superiority is unestablished.
- Complete security authorization remains unfinished.
- Comprehensive race freedom is unestablished.
- Contextual coverage is bounded.
- Cross-platform qualification remains unfinished.
- Native SIC compilation is not implemented.

Broad release remains subject to creator-defined gates.
