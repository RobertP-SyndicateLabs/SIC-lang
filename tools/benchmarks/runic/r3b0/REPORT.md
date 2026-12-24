# R.3b.0 — lossless intrinsic representation and independent verification

**Experimental feasibility: passed within scope; R.3b.1 remains HOLD for
independent review and Creator authorization.** The actual operation record
is 16 bytes on Linux AMD64. It is independently verified and privately owned,
without a retained generic operation stream. No compact operation has been
executed. Preparation cost increases, so no execution speedup or adoption
claim. Keep the R.2b/R.2c control, all R.2d dispositions and main unchanged.

## Architecture and evidence boundary

Pinned R.3a 2de79db5c459f41c1fd326faed99543d72ba48a7; canonical ef70e8d;
Runic 1a4ed00; historical R.2c ee68a41. Exact source trees pinned in
reproduce.sh. Only new test research files; no modifications to older work.

The selected initial layout is an internal **unpooled** fixed numeric
record: 16-bit operation kind, 16-bit reserved (zero), two 32-bit
operands, 32-bit span index. Observed alignment 4, field offsets 0, 2, 4, 8, 12 (see extra.txt). No permanent opcode assignment or serialized
format. Original 23 semantic operations, same PC, no fused/reordered
operation. Binding identity, scope ranges, control edges and every
charge/poll/history/return/commit identity retain precise correspondence.
The span index must equal PC; complete original 48-byte spans and
16-byte adaptive INTEGER descriptors retain one entry per PC. Typed
literal constants carry canonical exact values instead of normalized
decimal string fields; their source spelling remains in the checked
manuscript. Unused constants and operands must be zero. Span/constant
pooling, fact analysis, specialization, width-adaptive verifier and
arithmetic changes are deliberately absent.

### Actual-stream independent admission

1. Producer encodes the first source-checked generic plan, validating
   original-width arguments and every subtype's field domain before
   converting to u32 (no unsafe or truncation). Header/size bounds are
   checked before allocations. Unknown or noncanonical fields reject.
2. Submitted compact arrays are copied into private exact-length arrays;
   retained wide constants are independently copied after rejecting
   noncanonical/oversized descriptors. Immutable source/WORK identity,
   version and all array shapes are retained. A concurrent writer during
   snapshot is unsupported Go data-race behavior; after admission, mutating
   the submitted object cannot change admitted storage.
3. An independently enumerated decoder (not encoder table, not an
   originating-plan reference) reconstructs the normalized generic records
   and full spans **from the actual private numeric records**. It checks
   header/record domains, exact span index, unused fields, all indices
   and normalized constant domain. No compact input can be admitted solely
   because its originating source was previously verified.
4. Run the existing independent CHECK/lower regeneration and exact deep
   comparison against the decoded actual plan, then the existing independent
   consuming source fidelity matcher and structural/cycle verifier on
   that *decoded actual stream*, not the regenerated lookalike.
   Existing generic regeneration rejection string is preserved when the
   compact format permits a semantically altered plan. Format errors are
   separately identified, never fabricated source-language diagnostics.
5. The returned private representation retains only compact Code, Spans,
   Constants, identity, checked manuscript and WORK pointer. No original or
   decoded r1Plan, generic record array or callable candidate evaluator.
   Temporary generic plans and all verification allocations count in full
   preparation. This stage supplies exact lossless mapping evidence in the tested
   subset; it does not prove an evaluator for the mapping. Future candidate
   dispatch must independently establish numeric-to-execution semantics;
   decoder correctness by itself does not qualify dispatch.

### Qualification

Primary test: 60 distinct valid manuscript fixtures, including 24 generated
mutation/conditional and 16 generated nested-loop structures. All 23 opcode
kinds covered. Each independently checked compact plan decoded exactly to
the generic reference, including raw source identity and complete span
coordinates. None executes through the compact representation.

- 30,852 malformed controls rejected (invalid opcode, reserved field,
  invalid indices, noncanonical/unused constants, out-of-domain values,
  length/version/header defects).
- 12,237 well-formed but changed-meaning/identity/position controls
  rejected with **exact same regeneration rejection** as the altered
  generic plan. Independent fidelity separately rejected all 12,237;
  the existing structural verifier rejected 10,743 and accepted 1,494.
  This is intentional evidence that structural well-formedness alone
  cannot establish semantic fidelity. All mandatory verification layers
  remain enabled. Examples include ADD/SUB replacement, incorrect live
  slot, changed literal, omitted semantic obligation, backward/forward
  redirection and changed source positions.
- 60 additional stale-source controls rejected. Supplemental 2,410
  malformed controls (including deterministic 2,048 randomized record
  field mutations, valid-index span substitutions, aligned delete/append,
  UINT32_MAX targets); two equivalent-normalized but different exact
  source/provenance cross-admissions rejected.
- Total 45,499 malformed or meaning-altering controls, plus 62 stale
  source/cross-source controls. Counts are comparisons, not guaranteed
  unique adversarial programs or a formal compiler proof.
- Real checked sources at 0,1,63,64,65,255,256,511,512,513 slot boundaries,
  4095/4096/4097 operation boundaries; 513 and 4097 refused, matching the
  existing structural bound classification. Six invalid original-width
  index mutations (negative, max int and 65536 in both fields) rejected
  before conversion. Exact maximum 65,536-bit positive literal and its
  unary negative, ±2^63 and zero matched. Wide literal backing remains
  privately owned; arbitrary out-of-domain submitted constant rejected.
- Six explicit valid-unsupported vs invalid canonical source classification
  controls and three original classification controls matched exact errors.
- Mutation of submitted Code/Spans/digest/wide payload after admission cannot
  alter admitted storage. Independent admissions do not share array/limb
  receivers; 256 concurrent read-only private decodes and admissions matched.
  Caller-owned concurrent mutation during snapshot is not supported.
- Focused Go vet, all primary/supplemental tests, Linux race (qualification and
  ownership) and clean maintained canonical/CLI/compiler/diagnostic registry
  suites and Go vet passed. See results/qualification.txt, extra.txt,
  race.txt, clean-reference.txt. No Runic evaluation
  through compact records, no native Fold qualification. Historical
  execution-fingerprint evidence remains as R.2b/R.2c evidence, not a new
  compact execution qualification.

## Measurements

Linux AMD64 EPYC 9V74, Go 1.26.4, PGO disabled, GOMAXPROCS=1, CPUs 0/8.
Seven original source workload shapes at admission only: counter,
accumulation, conditional, fresh local, nested loop, wide-parameter loop,
empty refusal. Two sequential sessions, 50 ms preparation phases, seven
blocks with block zero warmup, six retained orders of the three primary
full-preparation labels. Both generic labels execute identical code.
Separate memory probes: 64 plans/batch, four blocks/session with first
discarded, alternating order. 980 timing records, 112 memory records and
14 layout records = 1,106 raw measured records including warmups. No
execution time measurement. Sample counts differ by experiment.

### Actual operation layout and retained payload

reflect.Type.Size measured original 48 B, numeric 16 B (66.67% smaller
record; 3x records per fixed payload). Span 48 B, constant descriptor
16 B unchanged. Per-PC equal-length payload: 112 B -> 80 B (28.57% lower).
Actual old append-grown array capacities differ; compact private arrays
are sized to actual length, so measured retained backing capacities show
additional savings. Do not attribute this extra effect to numeric dispatch.

| Workload | PC | Old backing payload B | Compact payload B | Reduction |
|---|---:|---:|---:|---:|
| counter | 34 | 5,392 | 2,720 | 49.6% |
| accum | 49 | 7,936 | 3,920 | 50.6% |
| conditional | 72 | 11,376 | 5,760 | 49.4% |
| local | 68 | 11,312 | 5,440 | 51.9% |
| nested | 120 | 16,224 | 9,600 | 40.8% |
| wide | 53 | 8,000 | 4,240 | 47.0% |
| empty | 19 | 3,616 | 1,520 | 58.0% |

Backing payload excludes headers, manuscript, literal text bytes and
arithmetic limbs, allocator rounding and other object metadata. Raw layout
also provides original array capacities and logical literal byte sum. No
span or constant interning used. No retained generic stream in the candidate
object graph. Independent corpus includes wide literals, but timed shapes
contain small literals only; wide computation itself is not executed.

### Transient versus retained heap

Forced-GC delta per admitted plan, median across six retained batch probes
per lane. Separate no-auto-GC high-water proxy measured before collection
includes unreclaimed temporaries and is intentionally conservative for
preparation. Not actual peak-live memory or normal-GC RSS; no inference
about device energy consumption.

| Workload | Old retained B | Compact retained B | Reduction | Old unreclaimed prep B | Compact unreclaimed prep B | Increase |
|---|---:|---:|---:|---:|---:|---:|
| counter | 8,828 | 6,332 | 28.3% | 76,466 | 85,362 | 11.6% |
| accum | 12,252 | 8,668 | 29.3% | 123,506 | 136,946 | 10.9% |
| conditional | 17,211 | 11,579 | 32.7% | 152,626 | 170,674 | 11.8% |
| local | 16,924 | 11,292 | 33.3% | 152,306 | 169,586 | 11.3% |
| nested | 25,468 | 19,324 | 24.1% | 210,514 | 241,234 | 14.6% |
| wide | 12,508 | 8,924 | 28.7% | 134,162 | 147,602 | 10.0% |
| empty | 5,657 | 3,673 | 35.1% | 58,920 | 63,976 | 8.6% |

The smaller admitted object is real in this controlled batch experiment;
it does not imply lower peak live memory during preparation. The
additional encode, snapshot and independent decode contribute transient
storage. Construction is deliberately conservative rather than optimized;
future independently verified direct compact lowering may reduce transient
duplication. R.3b.0 does not authorize it.

### Individual preparation phases

Median microseconds, separate independently measured boundaries; do not
sum or subtract them. All semantic/cycle checks still run.

| Workload | Encode | Decode | Snapshot | Verify/regenerate | Fidelity | Structural | Admit (snapshot+decode+all checks) |
|---|---:|---:|---:|---:|---:|---:|---:|
| counter | 0.75 | 1.11 | 0.49 | 28.01 | 1.56 | 13.50 | 48.59 |
| accum | 1.10 | 1.60 | 0.77 | 40.73 | 2.06 | 19.21 | 67.06 |
| conditional | 1.46 | 2.38 | 0.91 | 51.83 | 2.63 | 29.31 | 96.71 |
| local | 1.46 | 2.10 | 0.87 | 50.35 | 2.97 | 25.62 | 95.52 |
| nested | 3.10 | 4.46 | 1.68 | 84.86 | 4.83 | 52.50 | 160.16 |
| wide | 1.27 | 1.95 | 0.81 | 42.83 | 2.39 | 22.57 | 75.23 |
| empty | 0.52 | 0.69 | 0.39 | 23.25 | 0.87 | 8.63 | 33.94 |

### Full preparation comparison and noise control

Time ratios original / alternative (>1 favors alternative). Generic-a
and generic-b execute precisely the same reference (placebo noise).
Compact-full includes first CHECK/lower/encode, private snapshot,
independent decode, exact regeneration, source fidelity and structural
verification; no omitted verification. All full boundaries retain their
private object. Values are paired medians, not ratios of unpaired medians.

| Workload | Generic A/B | Generic A/Compact | Generic B/Compact | Generic A / Compact allocation count | Generic / Compact bytes |
|---|---:|---:|---:|---:|---:|
| counter | 0.991 | 0.936 | 0.975 | 280/287 | 76,467/85,364 |
| accum | 1.005 | 0.936 | 0.945 | 361/368 | 123,510/136,950 |
| conditional | 0.996 | 0.923 | 0.902 | 491/498 | 152,631/170,680 |
| local | 1.028 | 0.869 | 0.878 | 466/473 | 152,311/169,592 |
| nested | 1.014 | 0.946 | 0.989 | 755/762 | 210,523/241,244 |
| wide | 0.999 | 0.970 | 0.953 | 386/393 | 134,166/147,607 |
| empty | 0.939 | 0.912 | 0.938 | 194/201 | 58,920/63,976 |

All seven paired full-preparation compact medians are adverse against both
generic labels. Generic-a vs compact wins 23/84 pairs, generic-b vs compact
wins 22/84. Even identical generic labels show variance (e.g. empty placebo
0.939x; wide session medians 0.941 and 1.104). Individual nested unpaired
median appears favorable for compact, but paired ratios 0.946 and 0.989
show why this is not evidence of improvement. Full preparation adds seven
allocations in every tested shape and raises allocated bytes. A cost increase
at this stage is unsurprising: generic stream exists transiently, encode,
private snapshot, decoded stream and audits are included. Do not hide this
cost behind fixed-source preparation, and do not assume future execution
speed reimburses it.

## Disposition and next independent review

The initial 16-byte layout target was attained without pooling or changing
operation count. Source correspondence and exact raw operation/provenance
integrity established by independent checks of the actual private compact
stream. No extra original retained array. These unexported Go fields are an internal ownership boundary, not protection against arbitrary hostile code with process memory access. Retained representation and total
retained heap reduced; construction and verification overhead remain.

Recommend **experimental representation-feasibility acceptance only**.
No deployment, adoption or R.3b.1 authorization follows automatically. If
reviewed and authorized, R.3b.1 should use this numeric record stream
directly with unchanged per-PC semantics and checks, specifically observe
source-defined charge/refusal and last committed state on every prefix, and
compare full fresh and prepared costs against unchanged R.2b. Keep exact
regeneration, independent decoding/verification, source matcher, structural
audit and ownership. Do not add span/constant pooling, specialization, fact
checker, new verifier layout, fusion, native code or production dispatch
in the same experiment. Repeated reference-vs-reference noise controls
remain mandatory. The measured transient cost is a real design burden;
we should look for direct compact lowering only in an independently reviewed
later substep, not bypass checks to recover it.
