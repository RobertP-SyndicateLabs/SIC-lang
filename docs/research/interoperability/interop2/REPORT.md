# Interop.2 — source-generated structured and composed execution

Disposition: isolated executable interoperability research, not a maintained
backend, public translation command, or production adoption. Exact maintained
baseline `540cd017fc7090c27f6e1944537b5027230982f7`, Git tree
`706d4c36c212d0002a614fd42e2e71036c7d95f9`. Prior research source at
`ac435f097ed3a7ac944feeb68dc56a94844aa925`, tree
`b9a7cf68abceab5433ea7375be27a2551e00648b`. Go 1.26.4 linux/amd64,
Python 3.12.16. All 590 tracked baseline files verified byte-identical; sole test-overlay addition.
No maintained runtime or parser source changes, no main
merge, no automatic dispatch, no external actions or models.

## Actual artifact generation

Interop.1 already generated ordinary straight-line Python and Go source
for a fixed two-WORK arithmetic envelope. Interop.2 extends the finite
source profile to **actual structured control and composition**:

- Two-way DISCERN with ordinary signed INTEGER comparisons, including
  nested comparisons and unequal branch paths.
- REPEAT WHILE countdown loops, including terminating false guards.
- Ordinary slot mutation and independently checked scope-exit ranges.
- Calls before and inside branches/loops, fresh callee parameter binding,
  ordered argument evaluation, return/continuation and capture. One
  composed specimen specifically mutates both child parameters while using
  the original caller argument after return.
- Signed +, -, *, /, %, exact intermediate 65,536-bit ceiling, zero
  divisor refusal and source-bound cancellation/step accounting.

All 35 specimens are complete SIC manuscripts with empty MAIN. IDs 0–24
are the original Interop.1 fixed Parent/Child arithmetic combinations.
IDs 25–29 are structured forms adapted from FV.1h (three-argument root
ABI, extra unused ordinary parameter), including nested DISCERN inside a
loop. IDs 30–34 compose calls, control and mutation; IDs 31 and 33 call
a child during a loop; ID 32 calls on either branch and executes a
countdown in its child. These are genuine calls with scoped captures,
not hand-written Python/Go fixture equivalents.

`witness_test.go.in` is an inert disposable compiler test. It obtains
actual admitted version-3 Runic bundle objects, checks they equal the
owned executable plan, invokes the maintained public nested execution API
on each full case, and records exact governed canonical/nested outcomes.
No mock numeric record is passed off as emitted.

`semantics.py` independently recognizes the finite exact source envelope
and derives the physical stream from the source: whole WORK spans, both
endpoints including offsets/line/column, every kind, A/B field, reserved
field, slot range, scope range, branch exit/back edge, constant, ordered
call staging/restore/capture, root identity and source SHA. Strict
recursive equality rejects Boolean or floating-point substitution even
where numeric equality would otherwise accept it; duplicate decoded
fields, noncanonical numbers and malformed text are refused.

`generator.py` consumes those independently admitted **actual** streams.
At generation time it recovers the structured regions from their physical
branch and back-edge destinations, eliminates the expression stack, and
emits ordinary Python `if/else`, `while True` and Go `if/else`, `for`,
direct local assignments and direct function calls. No target-side record
file, opcode dispatcher, program-counter loop or SIC interpreter is
required. Exact arithmetic and logical lifetime/accounting helpers are
explicit in each standalone artifact. Python uses immutable integers;
Go uses new big.Int results, never mutating an input pointer in-place.
Callee frames are ordinary fresh target invocations. Python explicitly
clears retired lexical slots; Go's structured local declarations end at
scope exit. Mutable existing slots are changed only after successful
expression completion and the required uncharged cancellation poll.
Targets publish one modeled result only after the required final host
capture poll. An independent source-directed artifact checker
(`artifact_check.py`) reconstructs permissible target bytes from the
source AST, does not import the numeric generator, and refuses any
other target bytes. The source recognizer and trusted runtime templates
are shared by the checker and generator as disclosed assumptions.

`gate.go.in` independently parses strict typed JSON and compares a submitted
certificate with the source checker-authorized reference. This is another
transport gate, **not** another source-to-record semantic checker. The
qualified artifact bindings identify the maintained baseline, profile,
source, certificate, template and emitted target bytes by SHA-256.
Identity alone does not establish binary correctness.

## Qualification

35 admitted bundles, **1,580 physical records** and **74,798 complete
canonical/nested outcomes**, of which 9,864 are exact old Interop.1 rows
and 64,934 extend the structured envelope. The 25 old bundles differ
from archived Interop.1 only in version 2 -> 3; the prior 9,864 outcome
rows are identical, including the original budgets. The old packet remains
untouched. A separate source-oriented mathematical and scheduling oracle
reconstructs every outcome without interpreting records or generated
target code, using a floor-to-truncation adjustment independent of the
target arithmetic implementations.

| Outcome | Observations |
|---|---:|
| Success | 653 |
| Logical budget refusal | 35,905 |
| Source-bound cancellation | 36,943 |
| Initial host cancellation | 1,196 |
| Intermediate INTEGER ceiling refusal | 56 |
| Zero divisor refusal | 45 |
| Total | 74,798 |

Full outcome comparisons include result value, full diagnostic span and
source, code/cause, attempted polls, completed logical charges, remaining
active calls after unwind, publication and output flags. Complete
budget x cancellation grids cover selected signed/refusal and successful
loop/branch witnesses. Other ordinary new cases sweep each cutoff in one
dimension; signed wide-boundary cases are full invocations. The finite
fixture programs use small countdowns in ordinary test inputs; other
admitted wire inputs can require many iterations and are subject to the
host-specified logical budget.

Both emitted foreign languages were actually compiled/executed as
appropriate: 35 Python programs and 35 Go programs. **74,798 per target,
149,596 foreign outcome comparisons**, no discrepancy. A selected
1,414 executed target trace rows (707 per language) yielded exactly
36,748 ordered charge/poll events, matched to the independent source
oracle. Trace mode is local harness-only and refuses budgets beyond
10,000; ordinary execution accepts the bounded decimal wire. These are
actual foreign ordered events, not a direct native Go evaluator event
trace. Canonical/nested agreement was established by full outcomes and
cutoff prefixes, not an assertion of complete physical-trace proof.

All 770 malformed actual target input wires were refused with no stdout.
320 changed target-code artifacts were rejected by the source-directed
checker. Sixteen executed semantic mutants (eight per foreign target)
were rejected statically and independently detected by changed actual
outcomes: inverted branch, swapped call arguments, wrong caller-owned
slot, omitted ceiling, signed floor quotient, loop guard charge
replacement, altered mutation checkpoint and wrong remainder. Separate
supplemental tests executed four more mutants per language: budget-before-
cancellation (1,070 differences each), premature host publication (10 each),
omitted mutation checkpoint (25 each), and omitted nested post-call check
(8,282 each). Both actual target trace-bound controls refuse oversized budgets.
Total executed semantic mutants: 24.

The independent typed certificate gates mutate every numeric coordinate
(including all six span coordinates), per-record type confusion,
array cardinality, stale source/policy/file/constant and raw duplicate,
invalid UTF-8, noncanonical/NaN/null fields. Both independent typed gates
accepted 35 authorized references and rejected all **22,930 malformed/stale
certificate submissions**. Exact per-bundle counts are recorded in
`evidence/qualification.log`.

Maintained baseline five-package regression, vet and CLI build passed.
105 actual CLI observations: 70 explicit nested route and 35 canonical
empty MAIN controls, checked against the source-level oracle.
Focused Linux race ran all 74,798 native witness cases, passing and yielding
byte-identical bundle/outcome streams; full baseline race suite was not run.
Raw deterministic evidence fingerprints:
- outcomes: `3937e07ec6de6d4a01fa36805b71d1a9eeaf266833c4cb912026619df39357ab`
- bundles: `8ea613b16d5fcfdadd61c62aff1c5c02a809d221342fb2f1db5d4dd044798d44`

## Execute an actual generated artifact

Extract `evidence/artifacts.tar.gz` into a new directory. Program 31
has an actual repeated Child invocation, Child conditional quotient or
remainder, caller mutation and countdown:

```sh
printf '%s\n' '-6 4 3 10000 0' | python3 program31.py
go build -buildvcs=false -o program31 program31.go
printf '%s\n' '-6 4 3 10000 0' | ./program31
```

Both targets return exact value 3, 112 completed charges and 187 polls
for this input.

The bounded local wire is `a b c logical_budget cancel_poll`, strictly
canonical decimal and LF terminated. Zero cancellation poll means no
modeled cancellation. The harness emits a single JSON outcome row per
request, not an external effect or live asynchronous cancellation. Set
`INTEROP2_TRACE=1` to observe ordered target charge/poll schedule for
budgets <=10,000, with no change to computational authority. Reports
include source identity `cov2-witness.sic`, not the artifact filename.

`bash reproduce.sh REPO NEW_OUTPUT` verifies every packet manifest hash
and exact Git baseline, reproduces actual native admitted bundles and
outcomes, compares the prior packet archive, independently replays the
source oracle, reruns both foreign targets/typed gates/negative controls,
verifies generated target source and binding bytes, and checks actual CLI,
regression/vet/build and focused Linux race. Supplied Git checkout not
modified. The script's stages were individually exercised on Linux.
Physical Fold execution remains separately gated; no Android result,
performance or production-readiness claim.

## Exclusions

This is a finite fixed-source profile. All unknown manuscripts are
refused, even if an unqualified extension appears semantically similar.
General recursive control/calls, arbitrary source syntax or return
shape, non-INTEGER types, arbitrary branch guards (including compound
BOOLEAN), observations, confidentiality, effectful operations, native
machine-code generation, general foreign-language interoperability,
compiler or target executable proof, untrusted network service or OS
isolation guarantees remain outside this packet. No live OS asynchronous
cancellation qualification, no timing or side-channel claim. The helper
templates, handwritten source/record checker, source AST recognizer,
artifact checker, maintained runtime, both target runtimes/compiler,
OS and local test harness form the trusted assumptions. This is an
empirical correspondence experiment, not a mechanized complete
translation proof. It complements the bounded FV.1h models but does
not claim their theorem already covers this combined call/control family.
