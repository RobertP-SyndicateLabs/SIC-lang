# FV.1h — bounded governed structured-control correspondence

Research only, fixed Integration VI main `f9963d434850457e7fa5917676a0bee28cb27471`,
tree `061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`. The unmodified FV1f
foundation is copied from FV.1g checkpoint
`5e1a218d30a11e050ced266ddc5cd22f56305eec`.
No maintained compiler or runtime source change. The public packet contains
a test-only inert Go witness, independent Python source/record checker,
numeric PC interpreter, Lean proof and actual-record bridge.

## Mechanized scope

Five generalized theorem declarations:

1. Guard correspondence for signed INTEGER comparisons: exact arithmetic
   child records, source span poll and charge, ordered left/right evaluation.
2. Statement correspondence for sequence, ordinary owned two-slot mutation,
   two-way DISCERN, and bounded REPEAT WHILE, by induction on structural
   execution fuel.
3. Invocation correspondence through root host poll, root charge, statement
   execution, BESTOW and final host-capture poll.
4. Failed statement cannot enter its continuation.
5. Model-fuel cutoff cannot enter its continuation.

Equality is for complete modeled `Run State -> Outcome`, including ordered
modeled events, source spans, committed steps, attempted lifetime polls,
intermediate arithmetic, final value, and refusal. The repeat instruction
entry is charged once, and every loop guard (including the terminating false
guard) is charged; an assignment commits only after its post-expression
lifetime poll. A distinct meta-level structural fuel bound may yield
`none`; this is **not** a SIC refusal or logical charge. It never publishes
a result. The empirical family uses fuel 64, has 0–4 completed ordinary
loop iterations, and no observed model-fuel cutoff.

The proof assumes two admitted ordinary INTEGER slots, no protected or
observation-bearing values, fixed comparison/assignment operations, no
new local slots, early return inside a branch or loop, or inter-WORK
composition in the same theorem. The new result does not extend FV.1g's
call-tree theorem to arbitrary composed control. General source parsing,
physical numeric decoding, PC/control-flow graph verification, compiler
and evaluator implementation correctness, arbitrary unbounded termination,
side-channel properties and native compilation remain outside theorem
scope. Physical edge/slot/span checks are independently executed Python,
not Lean proofs. Equal complete **modeled** traces are not a direct trace
capture of Go events; real Go results do match full observed outcome structs.

Pinned Lean 4.37.0 official Linux AMD64 archive SHA256
`7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43`
(commit `8ace68f13a4e75a6379035dc8cb6366221ca8c1d`).
Kernel and same-kernel leanchecker passed; independent leanexport/lean4lean
checked 1,779 transitive declarations. Printed axioms are only standard
propext, Classical.choice, Quot.sound. No admitted theorem or sorryAx.
Three altered proof implementations (mutation-poll omission, reversed
branch, loop guard charge omission) fail the existing correspondence
proof. Five additional concrete certificate declarations establish equality
between each externally decoded, validated physical code and its compiled
source model. These proofs have no axioms; same-kernel replay and independent
lean4lean checked 272 transitive declarations for those certificates. Ten new
general/concrete declarations bring FV.1a–h to 110 cumulative declarations
(including overlaps and concrete witnesses), not 110 distinct language guarantees.

## Actual admitted-record and governed qualification

Five full source manuscripts: a two-way comparison with ordinary mutation,
a signed quotient/remainder branch (including zero divisor), two countdown
loops with differing arithmetic branches, and a countdown loop with nested
DISCERN whose inner and outer branches both vary with the inputs.

The independent checker validates the exact fixed source envelope and
reconstructs every expected physical record, including full source spans,
opcodes, mutable slot IDs, jump destinations, backward guard PC, scope-exit
range, constants, reserved fields, span indexes and WORK metadata. It
rejects 2,583 individually changed record fields, including numerically
equal Boolean or floating-point replacements for integer fields. The
checked actual arrays are then decoded separately to Lean normalized
structured code (not simply reusing the expected source compiler's output).
Lean checks that the normalized actual code equals the compiled source
model for each fixture and interprets both full modeled traces. A separate
Python PC interpreter operates over the actual validated arrays, not the
Lean model or source AST. This bridge is an empirical exact witness family,
not a mechanized physical-code decoder.

287 physical records in five admitted WORKs. 87,736 actual Go full outcome
comparisons (canonical named WORK vs nested Runic), independently replayed
by Python and Lean. All exact:

| Outcome | Observations |
| --- | ---: |
| Logical budget refusal | 43,546 |
| Source-bound cancellation | 42,896 |
| Initial host cancellation | 1,132 |
| Successful execution | 152 |
| Zero-divisor refusal | 8 |
| INTEGER numerical-ceiling refusal | 2 |
| Total | 87,736 |

Forty ordinary full-input grids cover signed, zero, small loop counts,
both branch decisions and a value beyond signed 64-bit. Each grid crosses
every budget/poll prefix through one past the full observed execution.
Two additional isolated full-input ceiling witnesses use 65,536-bit
magnitudes. Returned value, refusal identity and location (full
end-exclusive source coordinates), completed charges and attempted
polls agree. No premature output or external effect. Actual public
RunicNested.Invoke checked against canonical full values/refusals.
45 actual CLI observations: 40 nested route cases (38 successful, 2
zero-divisor refusal), 5 empty canonical MAIN controls. The separate direct
source-shaped arithmetic oracle matches each actual CLI result.

Three deliberately changed **actual Go evaluator** implementations (omit
mutation poll, invert branch condition, skip the loop back-edge guard charge)
are detected by the focused test; source restoration confirmed. The
independent PC interpreter's deliberately wrong alternatives diverge:
reversed branch 1,249 outcomes, omitted mutation commit poll 48,669,
omitted repeat-guard charge 76,669. These are sensitivity counts, not
new operating failures. Full Linux Go 1.26.4 regression, vet and build pass
and reproduce the records/outcomes byte-for-byte. No Android, race, or
performance claim.

## Reproduction

From a checkout holding the exact maintained baseline and FV.1g commit:
`bash reproduce.sh REPO LEAN_BIN GO_BIN NEW_OUTPUT`. The script verifies
this packet, exact archived Git tree and copied foundation, pins toolchain
identities, regenerates actual Go observations, validates and independently
replays every record, checks proofs with independent kernel replay and
negative controls, replays full regression/vet/build and CLI, and checks
the decoded deterministic evidence fingerprints. It does not alter the
supplied checkout and creates no remote refs. Evidence archives contain
only the five generated fixtures and bounded computation outcomes. The
core commands were all run, including negative controls and full regression.
The final frozen checksum wrapper is provided for an independently clean replay.
