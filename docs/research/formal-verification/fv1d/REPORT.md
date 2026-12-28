# FV.1d — mechanized governed numeric record correspondence

**Disposition: PASS within the bounded, single-BESTOW recursive INTEGER model.** Not a Go parser/compiler/runtime correctness theorem or native lowering qualification.

Integration III exact baseline 5799f03faa4d7e4491b0a76b1af3b824d3070f25, tree a8d0c3141fdcef23e1568e30e0c44c27472c588a. FV.1c publication 815c3f128c2e8df5cf777b4375d1295809319f9d. All four inherited model files and FirstLight are compared to the pinned FV.1c publication in the runner. No maintained paths changed; disposable Go test-only overlay tree e9620b3c4bfa1264f771e29d895116203f186cb9.

## Mechanized result

FV1d.lean adds a recursive list-of-numeric-record interpreter, which performs stack operations under the exact FV1a checked-Int arithmetic, charge, poll, return and capture effects. The independently defined source evaluator and this interpreter share these primitive **modeled** operations; they do not share expression traversal. The record machine traverses the emitted sequence and independently interprets numeric opcodes. No pure stack result is substituted for the governed result. On certified code all arithmetic is independently checked against the strict symmetric open magnitude domain (-cap,cap) including literal, negation, addition, subtraction and multiplication. The SIC cap is 2^65536. Parameter values are assumed already domain admitted, as in FV1a. A charged operation polls before checking budget; uncharged lifetime polls are distinct. Failures propagate without acting on subsequent records; the source span of each semantic event is part of the outcome. Work-entry host poll/charge and publication poll/capture are explicitly modeled around actual record stream interpretation. Unsupported/malformed record fallback is merely a total function case, not a claim of actual runtime malformed-input diagnostics; exact certification excludes it.

Six new kernel theorems: bind associativity, left/right identities, sequence composition, expression governed stack correspondence (all recursive FV1a Expr, caps, Int inputs, initial states and initial stacks), and certified invocation equality (all admitted exact FV1c source/typed AST/record certificates, cap/args/initial state). The latter proves equality of **functions State → Outcome Int**, hence exact resulting state, refusal kind/span, step and poll counts, complete modeled event list (incl successful arithmetic, return and capture values), and result. Unlike FV1c's unbounded mathematical stack projection, the full modeled budget/cancellation/ceiling consequences are included. No proof that real Go implements the primitive operations; correspondence there remains empirical. No generalized parser or whole SOURCE semantics, arbitrary unadmitted stream, nested WORK, fractions, division/remainder, effects, protected values or nontrivial mutable state.

Lean 4.37.0 exact commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d archive SHA 7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43. Axiom audit only standard propext, Classical.choice, Quot.sound where used. No custom axioms, proof holes or unchecked proof evaluation. Same-kernel replay and independent lean4lean export replay (758 transitive declarations) passed. Four implementation stages now have 70 declarations, not 70 distinct end-to-end properties.

## Empirical correspondence

The previous 256 seeded recursive manuscripts are preserved; five new purpose-built source shapes exercise positive/negative arithmetic ceiling and an intermediate overflow before an otherwise cancelling subtraction. Four extreme inputs per new shape and seven budget/poll schedules generate 140 wide rows in addition to 5,376 historical rows. Input magnitudes remain admissible; exact +/- (2^65536-1) are included. Actual public PrepareRunicPreview admitted streams are independently certificate-checked. Each row passes real canonical vs Runic vs API fingerprint comparison; the numeric model is run on the actual checked records and its **full modeled Outcome (including actual modeled event trace)** compared to source model. Go observed summaries then compare status, exact output value, refusal/span, steps and polls. Go full event trace not instrumented for this campaign; full modeled trace equality is both theorem and empirical check, not a claim of actual Go full trace evidence.

| Gate | Result |
|---|---:|
| Actual source/AST/record certificates | 261 |
| Actual 16-byte numeric records | 6,718 |
| Modified individual record fields rejected | 80,616 |
| Forged typed ASTs rejected | 26,312 |
| Appended source / duplicate record controls | 261 each |
| Actual Go/Lean summary rows plus model full outcome equality | 5,516 |
| Successful | 978 |
| Budget C1-R001 | 1,558 |
| Numerical ceiling C1-R001 | 30 |
| Initial host cancellation | 788 |
| Source-bound cancellation C1-R018 | 2,162 |

Of 140 wide rows: 18 successes, 40 budget, 30 ceiling, 20 host cancel, 32 source cancel. Three deliberate semantic proof mutations rejected: subtraction changed to addition, omitted explicit polls, omitted arithmetic ceiling checking. No performance, Android, or production adoption claim.

Full ordinary Go regression, vet, maintained CLI canonical and explicit Runic, focused Linux race passed. Initial attempt at full regression omitted the fixture environment required by the test-only bridge and failed at input open; rerun with correct environment passed and produced identical deterministic artifacts. The initial host setup failure is preserved privately, not attributed to maintained code. Fresh reproducibility is separate from initial qualification.

Fresh standalone reconstruction from exact source archive and separate cold Go cache completed: full regression/vet/CLI, focused race with byte-identical streams, six theorem audits, independent declaration replay, all 261 actual certificates and controls, full model result/trace comparison and all five frozen decoded hashes passed. Prior FV1c's 256 actual record rows and 5,376 Go execution rows were separately verified byte-identically against the published archives.
