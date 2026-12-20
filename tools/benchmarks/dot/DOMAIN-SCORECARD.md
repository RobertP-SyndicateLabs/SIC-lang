# SIC-Lang domain scorecard

This is an engineering scorecard for the pre-Runic review branch. A
measurable win on one workload does not make SIC superior over a language
as a whole. Claim leadership only for a named workload and contract:
match required behavior and output, pin toolchains and inputs, report
startup and resident timing separately, record allocation traffic and peak
memory separately, and have someone else rerun it. Runtime safeguards
cannot be traded away to win a benchmark.

| Domain | What is measured now | Standing and next useful evidence |
|---|---|---|
| Ordinary control and WORK calls | Same-session Gate H comparison: about 34% less time for both 25k checksum and branch-and-call. Compact calls lower allocation traffic on eligible scopes. | Clear improvement over Gate H. Earlier Python/Go comparisons still leave major throughput gaps. Next: repeated calls with realistic arity, locals, and native Fold parity. |
| Exact arithmetic | Bounded fraction operations, wide fraction ordering, and a three-width integer ledger with a closed-form oracle. | Wide comparison is a strong SIC-to-SIC win. The production tree-walker still trails bare Go and Python on the resident wide ledger. The typed prototype is near bare Python and beat one [matched Go control](evidence/2026-12-18-matched-go-ledger/README.md) with the same live polling and step accounting. A [compact checkpoint prototype](evidence/2026-12-18-checkpoint-layout/README.md) further reduced ledger time without dropping polls. An [exact matrix workload](evidence/2026-12-18-matrix-checkpoints/README.md) replicated a gain for the wide parallel batch but not for small operands; bare Go still leads head-to-head. A [mixed-batch test](evidence/2026-12-19-mixed-checkpoints/README.md) did not justify automatic layout selection. Next: exact workloads with realistic boundary and precision needs, not just repeated adds. |
| Structured data and short-lived programs | JSON decode alone and a matched capacity policy, both fresh and resident. A narrow integer-array path reduces allocations. | SIC beats Python in fresh launch plus one capacity workflow, not in resident work or general JSON. A [governed capacity-policy rewrite](evidence/2026-12-19-capacity-policy/README.md) improved warm 512-row SIC by 19%, while matching Go/Python business rules still did not close the speed gap. A [follow-up profile](evidence/2026-12-19-capacity-profile/README.md) found execution dominates at 512 rows; row reuse reduced allocation traffic by 31% without a conclusive time win. Next: mixed real JSON input and a separate time-to-first-result comparison. |
| Governed computation and failure behavior | Protected and quota sentinels, cancellation and boundary checks, 106 cases through independent policy-oracle qualification (44 successes and 62 refusals), plus 56 CLI parity cases on the physical Fold. | Distinctive and tested within scope. Not a claim that other implementations provide the same authority model. Next: separately match denial, quotas, visibility and provenance against explicit alternative implementations. |
| Memory footprint and portability | Allocation traffic on selected workloads; Linux ordinary/race tests and boundary checks; two distinct native Fold runs below. | Allocation traffic is not peak RSS. Native Fold qualification applies to the revisions and scopes listed below, not to every branch tip. Next: peak RSS/device thermal behavior and repeated native timing. |
| Concurrency, I/O and sustained services | Conformance checks plus a [benchmark-only 64-ledger probe](evidence/2026-12-18-tandem-ledger/README.md) with ordered results and two isolated quota refusals. | The typed batch approached Python with four workers; Go led. No production or sustained throughput claim. Next: latency and fairness, cancellation, and memory pressure. |
| Readability, tooling, and interoperability | Exact diagnostics and inspectable example manuscripts. | Grammar clarity is plausible, not measured. Next: ask independent users to modify and audit a matched task; report mistakes and time. Tooling and distillation are separate work, not established by this branch. |

The goal of this matrix is to keep differently shaped evidence separate.
Raw-language timing helps identify engineering gaps; a matched assurance
comparison is needed to show what SIC's rules buy.

## What SIC can claim now

- **Runtime progress, not language leadership:** the [final H.8 Linux
  runtime](evidence/2026-12-19-h8b-runtime/README.md) cut exact-arithmetic
  time 55.20% and wide-integer time 51.33–54.04% versus Gate H. The
  corresponding native Fold reductions were 27.08% and 29.43–35.32%.
- **One fresh-process Python win:** the [earlier 512-row capacity
  policy](evidence/2026-12-18-cumulative/README.md) took 12.065 ms in
  SIC and 22.749 ms in Python; Go took 2.549 ms. For resident execution
  on that comparison the order was Go 0.905 ms, Python 1.652 ms,
  SIC 7.603 ms. These are identified revisions, not the current branch tip.
- **One matched-governance prototype win:** the [typed ledger
  probe](evidence/2026-12-18-matched-go-ledger/README.md) beat a direct
  Go control with corresponding polling and accounting. Bare Go still
  led; the probe is not the maintained runtime or a complete independent
  implementation of SIC's authority and publication model.
- **Best next claim to test:** a named, realistic exact policy with
  limits and explicit refusals. Compare time, allocation and audit
  surface only after matching exact values, charged limits, cancellation
  and publication order on the identical cases. The [first row-budget match](evidence/2026-12-19-policy-contract/README.md)
  passed 560 input/budget combinations per lane, but Go and CPython led
  SIC on every block of all six timed cases. This matches a policy-level
  limit, not the full runtime contract. Peak memory, sustained
  concurrency, tooling and first-time reader success remain separate
  measurements, not conclusions from these timing results.

## Proving the broader claim

A production choice depends on more than the fastest benchmark. Keep
these checks separate so a win on one cannot stand in for the rest:

| What SIC must demonstrate | Evidence that would count |
|---|---|
| Runtime efficiency | Named workloads with comparable obligations; report cold start, resident throughput, tail latency, allocation traffic and peak memory separately. |
| Semantic fidelity | Same exact results, refusals, and ordered effects after lowering to each supported target. A backend that cannot implement a guarantee must reject rather than silently weaken it. |
| Portability | The same SIC source and conformance cases on a second independent target, without target-specific manuscript edits. Keep a portable capability profile explicit. |
| Compatibility and migration | A SIC manuscript calls a real existing library or service and is callable from its existing host, with error and data round-trips and no incumbent rewrite. Test separately from target portability. |
| Authoring and maintenance | Cold readers predict outputs, explain a refusal, and change a rule correctly. Measure time and errors against the existing-language baseline; do not use lines of code as a readability verdict. |
| Operations and tooling | Diagnose a refusal at its SIC source location on each target and measure failure recovery, sustained concurrency, and resource pressure independently. |

Before Runic, use the canonical interpreter as the reference and
strengthen the measurements it can support now. Later Distillation
evidence is required for the portability and compatibility claims.

## Physical Fold evidence (2026-12-19)

| Scope | Qualified source | What the run establishes |
|---|---|---|
| H.8 production optimization candidate (not merged) | [`3b9f461`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/3b9f461fb686b4bba3503cda0613a3c9285e70c9) | [Native Android ARM64 H.8d qualification](evidence/2026-12-19-h8d-fold/results/fold-native.md): 56 CLI outcomes, full Go and vet checks, boundary checks and paired SIC-to-SIC timings. GPT independently reviewed `b95b738`, whose production runtime was unchanged from this run. GPT did not independently execute the Go suites. |
| Delayed syntax cache, scratch-only overlay | [`ba99d63`](https://github.com/RobertP-SyndicateLabs/SIC-lang/commit/ba99d630ebacd4cf1457d02bc7451bf6f1d7da56) plus its pinned overlay | [Physical Fold activation and parity tests](evidence/2026-12-19-fold-syntax/results/fold-physical.md) passed. At threshold 16, repeated checksum took 13.51% less time and the 512-row policy 7.10% less time; zero extra allocations on the eight-row specimen. This is an operator-reported same-binary prototype comparison, not qualification of a production change. |

Neither result is an adoption decision or a language-wide performance claim.

See [cumulative same-session evidence](evidence/2026-12-18-cumulative/README.md),
[integer-array ingestion evidence](evidence/2026-12-18-integer-json/README.md),
and [wide-integer ledger evidence](evidence/2026-12-18-wide-integer/README.md).

## H.8f/H.8g evidence (2026-12-20)

- The [hardened Fold run](evidence/2026-12-20-config-qualification/results/fold-hardened.md)
  used the enabled research overlay. Its confirmation did not establish a
  policy regression from hardening. The timing label "default" referred to
  build layout, not disabled feature switches.
- The [maintained-source candidate](evidence/2026-12-20-config-qualification/README.md)
  runs without optimization switches. The old overlay was also qualified
  separately with switches unset and enabled. The tracked candidate requires
  its own independent review and native run; do not reuse the old native pass.

### Cross-language re-benchmark of the Fold-qualified runtime

The [same-host comparison](evidence/2026-12-20-maintained-cross-language/README.md)
pinned the maintained runtime at `ef70e8d`. On 512 rows it took 52.30%
less paired fresh-process time than CPython and 49.19% less paired warm
checked-tree time than Gate H. At 5.467 ms warm it still trailed both
Go and CPython (about 0.4 ms). On the checksum, SIC finished before Node
fresh on this host, but every direct control led warm. The runnable
evidence and 1,428 timing rows give targets for reducing execution
overhead, not a proof of broad parity or matched engine assurance.
