# FV.1e — bounded composed WORK correspondence

**PASS within declared formal and empirical scope; research only.** Maintained baseline 4d7748b59a3b36973155a69b9e769979c104ae1c, exact tree 081c3091acdfac0df599c51605bf41e133902e7b. Inherited FV.1a–d proofs drawn unmodified from public research checkpoint 44e32c3c1595a5f722892b158345a1998de6e943. No maintained code changed. Overlay only adds a test.

## Formal boundary

FV1e.lean proves six new declarations in Lean 4.37.0 (commit 8ace68f13a4e75a6379035dc8cb6366221ca8c1d; official Linux archive SHA-256 7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43). Same-kernel leanchecker replay passed; unlike FV.1d no independent lean4lean replay was performed here. Axioms are only propext, Classical.choice and Quot.sound, no sorry or custom axioms. The 76 cumulative theorem declarations are not 76 distinct full-language guarantees.

The model covers one acyclic two-argument call, argument evaluation left-to-right, fresh callee expression stack, callee single BESTOW, return to caller, uncharged post-return lifetime observation, capture, and caller continuation using original first caller parameter and captured value. The source model evaluates recursive FV1a expressions; the record model invokes the FV1d numeric expression interpreter on emitted expression segments, then composes the fixed admitted call protocol. Equality is by functions State → Outcome Int, for all modeled expressions, admitted inputs, caps and initial states; this entails the modeled trace, exact result or refusal with span, budget and poll count. Failure propagation and post-return cancellation before capture are explicit theorems. Modeled call/return effects use the shared primitive semantics of FV1a.

The composed record model assumes the exact fixed call protocol and does not prove a general raw record decoder. Actual opcode 30–35 fields and source positions are independently validated in Python before the normalized Lean expression-segment comparison. Caller capture slot 2 is normalized to the second abstract expression parameter, not confused with actual caller parameter 1. Call frames are modeled by immutable argument values and fresh expression stacks; physical erasure, Go storage aliasing, general mutable locals, loops, branches, call depth, general multi-WORK graph correctness, effects, recursion, protected values, nested division and remainder, parser/compiler implementation correctness, native execution and timing are not proved. Generalized FV1a expression arguments exceed actual SIC invocation syntax in this specific empirical subset (actual invocations accept only explicit SIGIL/literal). No claim of general compiler correctness.

## Actual implementation correspondence

Twelve distinct fixed-form real source manuscripts; a Parent calls Pair with a SIGIL and a positive integer literal, captures r, returns a-r; Pair BESTOWs a noncommutative or commutative exact arithmetic expression. Three arithmetic operators and varying constants. Four input values per manuscript (negative, zero, positive, > signed 64-bit). Three additional 65,536-bit input cases deliberately overflow the callee. Both maintained canonical and admitted nested Runic implementations compared for all budget/poll boundaries on ordinary inputs, plus public named invocation result and exact wide refusal. The Go bridge emits actual privately admitted record streams from PrepareRunicNested and fingerprints canonical/nested outcomes; no records staged from expected data.

Python independently reconstructs exact source bytes from template and all numeric records and source span positions (not the producer or matcher). It rejects 3,192 single-field changes across 456 actual records and directly interprets the independently validated streams with arbitrary precision integers, independent budget/cancel handling and fresh child parameter list. Python then emits the specification source and normalized matching input for Lean. Lean executes both source and numerical expression models on every case, compares full modeled outcomes including event lists and compares all actual Go summaries (status, value, source span, steps, polls). Actual Go events beyond these summaries are not traced by this campaign; earlier COV.2d actual capture trace evidence is separate.

| Gate | Result |
|---|---:|
| Actual source manuscripts | 12 |
| Actual numeric records | 456 |
| Field changes rejected | 3,192 |
| Go / Python / Lean paired summary rows | 22,851 |
| Successful | 192 |
| Logical budget refusal | 10,944 |
| Host cancellation | 816 |
| Source cancellation | 10,896 |
| Numerical ceiling refusal | 3 |

Two broken semantic models (swap callee argument order and omit post-return poll) are rejected by Lean theorem checks. Initial Go fixture attempt with expression-valued argument syntax correctly refused; repaired fixtures use admitted grammar. Raw previous attempt retained. No production adoption, automatic dispatch, physical Android or performance claim.

## Reproduction

Run reproduce.sh from this packet with a Git repository containing the exact pins, official Lean 4.37.0 and Go 1.26.4 bin directories, and a new disposable output path. It validates manifest, regenerates test-only Go records and outcomes, independently checks records in Python, replays inherited and new Lean proofs, compares complete modeled trace and Go summaries, tests two proof mutants, and validates deterministic decoded evidence hashes. No remote writes; no source modifications outside disposable archive.

Fresh cold reconstruction passed all five deterministic decoded hashes, all six theorem audits, leanchecker replay, both proof mutants and 22,851 model/Go summaries. A final refinement to the Python interpreter consumes actual certified record arrays directly instead of the identical reconstructed arrays; the fresh data was rerun through this final checker and all five hashes remained identical. Full Go regression, vet, CLI build (local VCS stamping disabled), canonical and nested demo (11 each), single-WORK preview (35) and focused Linux race qualification all passed. Race and non-race record and outcome streams were byte-identical.
