# FV.1i — combined structured-control and composed WORK correspondence

Research only. Exact maintained baseline `540cd017fc7090c27f6e1944537b5027230982f7`,
tree `706d4c36c212d0002a614fd42e2e71036c7d95f9`; published research checkpoint
`ac435f097ed3a7ac944feeb68dc56a94844aa925`. No maintained runtime or compiler
source changes. The Go witness is a test-only overlay. The trace witness
instruments a separate disposable copy of the maintained source and restores
it before actual evaluator-mutant tests. No push, production activation,
native compilation, performance or physical Android claim.

## Mechanized scope

The prior FV.1f arithmetic and FV.1h guard/structured-control foundations
are copied byte-for-byte from the published FV.1h packet. FV.1i combines
the control-flow and call protocol in one theorem, with unrolled finite
acyclic call trees and bounded structural execution fuel. A WORK has two
ordinary owned INTEGER parameters. A call evaluates two ordinary integer
arguments left to right, starts the child in a fresh parameter frame,
executes the child's own structured statements and final BESTOW, checks
lifetime on return, captures the owned result, and immediately assigns
that result to one parent parameter. No alias or shared mutation is
modeled. A child may itself perform a call, branch, or loop. A repeated
call site inside a loop receives a fresh child frame each time. Captures
may be used only in their immediately following assignment in this
model; physical scope exit is independently verified. The parent frame
remains unchanged until the assignment's post-expression lifetime check.

Four new generalized declaration proofs:

* `statement_correspondence`: induction on structural execution fuel,
  including sequence, mutation, two-way branch, first and repeated loop
  guard, and composed call/assignment. Both representations preserve
  entire modeled runs, including ordered poll, charge, intermediate
  arithmetic, return, capture and refusal events.
* `program_correspondence`: complete root invocation with initial host
  cancellation, root charge, combined statement execution, final BESTOW,
  host capture poll, and returned integer if successful.
* `failed_statement_no_continuation`: a modeled refusal preserves its
  recorded state and cannot enter the continuation.
* `bounded_cutoff_no_continuation`: structural-fuel exhaustion cannot
  enter the continuation or publish a result. It is a meta-level
  `none`, not a SIC diagnostic or logical charge.

The structural theorem is over source-level models and normalized
numeric records; it is **not** a proof of physical byte decoding,
compiler correctness, arbitrary graph admission, actual Go evaluator
implementation, or general termination. The model excludes arbitrary
additional locals, capture reuse beyond immediate assignment, effects,
protected or observation-bearing data, recursive calls, early return
inside loops or branches, arbitrary call arity, and general mutable
state. The separately implemented source scanner and physical checker
cover only the tested fixture envelope. The model represents the capture
reference by a projected one-value frame after the independent checker
verifies the physical capture/assignment slot. It does not prove that
projection for arbitrary physical streams. No meta-level cutoff occurs
in the empirical runs (fuel 64).

Linux AMD64 official Lean 4.37.0 archive SHA256
`7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43`,
commit `8ace68f13a4e75a6379035dc8cb6366221ca8c1d`. Kernel and same-kernel
leanchecker replay passed. Independent leanexport/lean4lean checked
1,780 transitive declarations for the four generalized proofs, and 309
transitive declarations for eight new concrete actual-record
normalization certificates. The generalized proofs use only standard
propext, Classical.choice, Quot.sound; the concrete certificates have
no axioms. No admitted theorem or sorryAx. The certificates validate
normalized source/record equality for the two physical fixture families,
including each of their four WORKs. The new four generalized and eight
concrete declarations bring the cumulative FV.1a–i inventory to 122,
including overlapping theorems and concrete witnesses: not 122 independent
language guarantees.

## Actual admitted records and governed outcomes

Two full source manuscripts, each with four WORKs. Parent runs a bounded
countdown loop. Each iteration chooses one of two child WORKs, passes two
ordered arguments, captures and assigns the child result, mutates its
counter, and resumes. High contains an independent two-way mutation
branch; Low runs its own countdown loop and mutates its local parameters.
Both then call a shared Leaf, which performs exact addition or signed
division. Parent also calls Leaf after the terminating false guard.
The two manuscripts have identical control structure but distinct Leaf
arithmetic. All calls have two ordinary by-value arguments, each capture
is fresh and immediately assigned, and branches/loops clear their local
scratch ranges. The tested input pairs cover both parent branch directions,
nested calls, unequal branch lengths, repeated iterations, initially
false guards, signed zero/negative values, an operand above 64-bit, and an
isolated positive 65,536-bit ceiling witness.

The independent exact typed record checker reconstructs source spans,
opcodes, literal and slot fields, conditional edges, backward guard
destination, scope exit range, call-stage ordering and anchor, child
target ID and continuation, capture destination, reserved fields and
WORK metadata. It validates 464 physical numeric records (2 manuscripts,
8 WORK instances) and rejects 4,176 single-field altered records,
including numeric-equivalent Boolean and float substitutes for integer
fields. Separate decoding consumes the validated actual PC arrays to
produce structured Lean code; it does not copy the expected source model.
Lean verifies each concrete certificate by deciding the equality. The root and child return coordinates shared by both normalized models were independently matched to physical records and WORK metadata before the modeled comparison, not mechanically derived by Lean.
A separate Python PC interpreter uses those physical arrays directly,
owns fresh child frames, clears scope slots, and independently computes
complete returned/refused outcome, exact range, logical budget and
lifetime schedule.

83,043 actual unmodified Go canonical named WORK versus nested Runic
governed outcome comparisons, independently replayed by Python and Lean.
The six input pairs per manuscript cross every budget and lifetime poll
prefix through one past full execution, plus one wide ceiling witness.
Each ordinary input also verifies actual public RunicNested.Invoke.
All exact:

| Outcome | Observations |
|---|---:|
| Logical budget refusal | 41,833 |
| Initial host cancellation | 670 |
| Source-bound cancellation | 40,491 |
| Successful execution | 28 |
| INTEGER ceiling refusal | 1 |
| Zero-divisor refusal | 20 |
| Total | 83,043 |

Full end-exclusive refusal source coordinates, value, completed
charges, attempted polls, zero residual calls, and absence of output
agree. There is no external runtime effect. Independently generated Lean
summary rows agree byte-for-byte with all Python rows, while both Lean
representations compare the entire modeled ordered event list in every
run. Separately, a trace-only disposable Go build directly compares 588
actual canonical/nested ordered traces (38,564 recorded events, 452
intermediate capture values), including charge/poll, call/restore,
mutation poll, WORK entry/exit, owned-result, refusal and capture coordinates. Actual
Go trace events are not asserted identical to the Lean abstract trace
format; these are distinct qualification surfaces.

14 actual command-line observations (2 canonical empty MAIN, 12 nested
WORK outcomes including 5 zero-divisor refusals) matched an independently
authored source-shaped arithmetic oracle. Both full ordinary regression
and focused Go witness regenerate identical physical/outcome records
under pinned Go 1.26.4 on Linux AMD64. Full five-package regression,
vet and CLI build passed. Focused Linux race witness also passed, regenerating identical records and outcomes (47.681 s compiler package). Full-package race was not run.

## Fault sensitivity

Five altered Lean record models intentionally omit the mutation poll,
reverse branch selection, omit repeated guard charge, swap child
arguments, or omit the post-call poll. Each breaks the preexisting
correspondence proof. Five independently altered actual Go evaluator
versions fail the focused witness, not compilation or panic; original
source bytes are restored. A third surface checks the independent PC
interpreter's wrong alternatives: omitted guard charge diverges in 77,579
outcomes, reversed branch 62,351, swapped arguments 10,701, omitted
mutation poll 40,657, omitted post-call poll 30,638. These overlap and
are sensitivity counts, **not** new operational defects.

## Reproduction

Supply a checkout containing the exact base and prior research commit,
the pinned Lean and Go binary directories, and a new output directory:

`bash reproduce.sh REPO LEAN_BIN GO_BIN NEW_OUTPUT`

The wrapper verifies packet checksums and archived source tree, prior
foundation bytes, toolchain versions, all physical and proof
certificates, direct trace replay, negative controls, full regression,
vet/build, CLI observations and decoded deterministic stream
fingerprints. It creates only disposable local files. All underlying
core commands were run; final wrapper itself has not been independently
run end-to-end. Android correctness-only wrapper `bash fold.sh REPO NEW_OUTPUT`
replays the unmodified Go witness, Python physical/PC checker and CLI
plus vet/build and deterministic stream checks. It requires Go 1.26.4
android/arm64, does not claim Android race or Lean replay, and awaits
actual physical Fold execution.
