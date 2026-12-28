# COV.2b — independently checked executable nested WORK record representation

**Disposition: representation qualified within the bounded ordinary INTEGER
subset; no Runic call evaluator implemented, installed, or authorized.** This
is an isolated test-only overlay. Integration III remains authoritative:
`5799f03faa4d7e4491b0a76b1af3b824d3070f25`, tree
`a8d0c3141fdcef23e1568e30e0c44c27472c588a`. The disposable augmented tree
is `57cab1794e4509115a852df0d8cd3d01a01b4e7a`. All 550 baseline blobs
were authenticated separately; precisely five test files were added.
No maintained source, dispatcher, CLI, grammar, diagnostic registry,
production execution, or main modification.

## Reconciliation with COV.2a

COV.2a `434769d2b242c17d0a38646eadae9dc8a4c79942` used Integration II
`30230221b2756b8c6f06f5acd48bf062596802d5`. Integration III changed 19
maintained paths to qualify exact FRACTION text and opt-in INTEGER quotient
and remainder. The two historical COV.2a test files are included byte-for-byte;
all their tests and three evidence streams replay byte-for-byte on the new
baseline (512 generated graphs plus 1,422 explicitly modeled canonical
budget/cancellation prefixes). No new implementation of division or remainder
is combined here: COV.2b deliberately refuses both inside the selected
closure despite the maintained preview now implementing them in single WORKs.
FRACTION, protected, temporary, sealed, contextual, effectful, unsupported
operations, recursive graphs and arbitrary invocation argument expressions
remain excluded. Canonical whole-source CHECK is still required; an unselected
canonical-valid unsupported WORK need not enter the reachable closure.

## Actual representation

A descriptor is not a program counter. This gate constructs separate numeric
streams for each reached typed WORK. `cov2bRecord` has five numeric fields
(16 bytes by Go field layout: Kind/Reserved two uint16, A/B/Span three uint32;
the span side table and string constants are not included in 16 bytes).
Ordinary PC kinds 1–23 follow the existing private preview's operations,
but 24–29 are unadmitted. The versioned COV.2b research format adds six
operation identities:

| Kind | Meaning | A | B |
| --- | --- | --- | --- |
| 30 | capture precheck | capture slot+1 or 0 for discard | exact argument count |
| 31 | stage one owned argument | caller precheck PC | zero-based argument ordinal |
| 32 | call entry | target source WORK ordinal | immediate next PC (restore) |
| 33 | owned-return restoration boundary | caller precheck PC | 0 |
| 34 | post-call lifetime | caller precheck PC | 0 |
| 35 | commit capture or discard | caller precheck PC | same capture slot+1 or 0 |

Each invocation begins with the ordinary instruction charge, then capture
precheck, then each argument's root lifetime/entry charge/value record and
ordered stage. Kind 32 denotes the existing canonical callee-entry charge
at the caller site, cancellation before resource exhaustion, active depth
check (128), arity validation, independent by-value parameter bindings,
and entry into a fresh independent frame. Ordinary INTEGER values are
immutable; local binding slots belong to individual dynamic activations, not
to the shared WORK records. Callee BESTOW invokes the existing historical
and value-publication obligations. Mandatory return and result domain are
checked before the caller's success continuation. Failure unwinds all owned
frames/depth and cannot execute the caller continuation. On success, kind 33
marks already-required owned execution/depth restoration, not an additional
charge or cancellation poll; kind 34 encodes the distinct uncharged caller
lifetime check; kind 35 can finally establish a fresh caller slot or discard
the value. Host entry/return obligations remain outside the selected stream.
Actual unwind, frame allocation, by-value transfer and runtime result-token
ownership must be implemented and independently verified in the next gate;
this test-only representation does not make those runtime guarantees.

The producer queues reached source declarations, lowers all syntactic
instructions including dead source and branches, encodes actual records, and
rejects cycles by indegree elimination. It uses canonical CHECK, and the
maintained producer-side arithmetic encoding identities. The admission gate
does **not** call that producer. It independently CHECKs the original source,
validates source digest/file/root and bounded shape before copying, detaches
the submitted array storage (Go strings immutable), decodes the actual
numeric records with a separate decoder, and consumes them against fresh
typed syntax. The matcher uses lexical declaration stacks, checks
source declaration ordinals, each argument root/order/provenance, exact
capture identity, instruction and span order and exact forward/backward
source extents. Independent big.Int parsing checks exact constant identity and
normalization. All unused fields and trailing records are rejected.

A separate abstract control-flow audit tracks ordinary live bindings, expression
stack depth, mutation/history/Boolean state and pending-call anchor,
phase, capture slot and argument counters. It rejects pending regions without
an instruction charge, jumps into precheck or into/out of the staging,
restore, lifetime and finish interior; continuation must target the immediate
restore. It requires argument stages in exact sequence, entry arity agreement,
restore then post then finish, and no capture alias with an active binding.
It accepts a loop back edge only when the complete state equals the checked
loop-entry state. The verifier uses a distinct DFS active-path cycle test and
requires exact reached membership, rejecting both missing/extraneous
executable members and source-corresponding cyclic graphs. The static audit
and source matcher are complementary, not a general proof of arbitrary
optimization or arbitrary hostile Go memory.

Research bounds (not new language constraints): after canonical CHECK,
source <=1 MiB, <=128 WORKs, <=4,096 actual numeric PCs and <=512 binding
slots per WORK, aggregate <=16,384 PCs, <=8,192 frame slots, <=20,000 bytes
per name/literal and <=2 MiB aggregate constant text. COV.2a separately
limited structural descriptors; its descriptor count is not an actual
numeric-PC limit. The new numeric bounds constrain the admitted storage
instead. Acyclicity means no simultaneously active activation of a WORK
on its own descendant path; aggregate frame-slot and record caps bound
the static inventories, not the complete runtime heap. The caller must not
concurrently mutate submitted Go slices during snapshot. No wire decoder,
general untrusted deserialization, secret protection or actual evaluator
is supplied.

## Qualification (Go 1.26.4 Linux AMD64)

| Gate | Result |
| --- | ---: |
| Distinct generated DAG manuscripts (same seeds as COV.2a) | 512 |
| WORK declarations / actual call entries | 1,528 / 1,276 |
| Actual numeric records | 50,944 |
| Independently generated mathematical oracle vs real canonical execution | 512 / 512 |
| Record-derived schedule coordinates / successful full step-poll fingerprints | 36,947 / 512 |
| Changed actual call continuation rejected | 512 |
| Direct actual record/provenance field mutations | 270 |
| Header/shape mutations | 14 |
| Direct flow phase bypasses / additional pending-state controls | 5 / 5 |
| Same-arity target substitution, swapped argument values, branch into pending interior | rejected |
| Exact-source cyclic and unreachable extra-member submitted bundles | rejected |
| Stale source/file, detached arrays | PASS |
| Handwritten call shapes / concurrent admissions | 6 / 32 |
| Wide literal exact value (65,536 bits) / corrupted wide constants rejected | PASS / 3 |
| Actual per-WORK PC bounds | 4095, 4096 accepted; 4097 rejected |
| Synthetic shape-only adjacent aggregate PC bounds | 16383, 16384 accepted; 16385 rejected |
| Synthetic shape-only adjacent aggregate slot bounds | 8191, 8192 accepted; 8193 rejected |
| Actual-record-derived straight-line schedule | 18 charges, 31 polls |
| Real canonical cross-budget/cancellation prefix comparisons using that schedule | 660 / 660 |
| Omitted post-call lifetime actual-record negative | rejected; distinct schedule |
| Prior COV.2a canonical prefix rows (includes same 660 cases) | 1,422 byte-identical |
| Prior COV.2a generated descriptor/oracle rows | 512 byte-identical |
| All five deterministic streams after fresh reconstruction | 3,106 rows byte-identical |

The record-derived schedule projects only the charge and lifetime coordinates
of admitted actual numeric records, following straight-line calls and returns.
No numerical computation, binding mutation, continuation execution or frame
publication is simulated. Branching streams are deliberately excluded from this
projection; independently verified branch/loop records are present in the hand
fixtures. The mathematical answer comes from COV.2a's independent big.Int
generator oracle, and the result/steps/polls from actual canonical execution.
The 660 schedule-prefix comparisons overlap an existing COV.2a canonical
witness: they newly connect actual numeric PC records to the old independent
expected schedule but are not 660 newly sampled programs. The new empirical
schedule evidence establishes tested correspondence only; no evaluator
performance or execution-equivalence finding is claimed.

Full Go regression, vet, build, focused Linux COV.2a/COV.2b race and public CLI
checks passed in fresh disposable reconstruction of the exact candidate tree.
Canonical `sic run parent.sic` prints 28. The unchanged explicit
`sic runic parent.sic Parent 5` returns status 1, no stdout, exact historical
unsupported invocation refusal. No Android race, physical execution, or
performance qualification was performed.

## Next gate

COV.2c may separately investigate a test-only evaluator that consumes only
this admitted representation under canonical invocation ownership and
accounting wrappers. Implement fresh frames and owned transfer, exact return
token/continuation state, cleanup of all pending state on abort, runtime
depth/budget/cancellation order, mandatory result admission and caller
capture commitment. Use actual ordered runtime and mutation-prefix
comparison including callee failure, wide inputs, repeated scopes, active
depth, real cancellations and deliberate evaluator defects; requalify all
historical controls, whole regression/race and physical device before any
integration. Do not activate the candidate on this evidence alone.
