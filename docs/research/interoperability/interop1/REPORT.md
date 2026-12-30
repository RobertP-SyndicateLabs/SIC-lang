# Interop.1: source-directed admission and generated target artifacts

Disposition: isolated implementation witness on maintained Integration VI, not a
maintained SIC backend or general transpiler. Baseline
`f9963d434850457e7fa5917676a0bee28cb27471`, tree
`061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`.
Go 1.26.4 linux/amd64; Python 3.12.16. Historical Interop.0 code and evidence
remain unmodified, pinned at `45229b60c515140a151c5415974532921fce74a8`.

## What was built

1. `legacy_strict.py` replaces Interop.0's permissive structural equality at
   the isolated checker boundary. Every nested field is type-exact; Boolean
   False is not integer zero and floating-point 6.0 is not integer six.
   The original checker counterexamples are reproduced rather than erased.
2. An inert Go witness produces and independently admits actual version-2
   nested Runic records, compares the owned executable plan's streams with
   the admitted bundle, and collects canonical and explicit nested execution
   outcomes. The distinct Python source recognizer independently reconstructs
   every actual numeric field, WORK identity, argument staging, continuation,
   slots, constants, source SHA, exact byte offsets and full end-exclusive spans
   from source. It rejects any divergence rather than deferring to the supplier.
3. A Go lexical/typed transport gate independently rejects malformed record
   JSON and compares it to a trusted source-checker-authorized reference.
   This second gate does not itself parse SIC or establish semantic equivalence.
4. A generator consumes admitted numeric records and emits actual specialized
   Python and Go source bodies. At **generation** time it resolves a bounded
   stack to named target locals and call arguments. At execution time there
   are ordinary calls, assignments, arithmetic helpers, charge/check calls and
   return statements. The emitted target does not load a Runic/portable record
   file, dispatch over numeric opcodes, invoke SIC, or use a generic interpreter.
5. A separate source-directed artifact checker (no generator import) reconstructs
   the exact allowable target statement sequences and source span arguments from
   the fixed source envelope; it checks byte identity with the expected source
   artifact including the trusted helper template. An artifact binding ledger
   identifies exact source, admitted certificate, target bytes, baseline,
   profile and runtime-template SHA-256. Hash identity alone is not proof.
   Semantically equivalent but differently expressed target source is refused.

## Narrow, real composed program

Every one of the 25 programs uses the same fully specified source envelope:
`Parent(a,b,c)` invokes `Child(a,b)`, captures the result, and computes
`result op2 c`. Child returns `x op1 y`. The two operators independently
range over +, -, *, /, %. MAIN is empty. The witness uses fixed diagnostic
source identity `cov2-witness.sic`; archived artifact file names are
`program00.sic` through `program24.sic`.
There are 850 actual numeric records (24 Parent and 10 Child per program).
This represents true call entry, ordered stage, return, restored continuation,
post-call lifetime check and capture in maintained Runic; target code uses a
fresh ordinary function invocation with immutable integers or new big.Int
results. No cross-invocation slot persistence is modeled.

Inputs are ten fixed signed triples including zero divisors, 64-bit and
65,536-bit magnitude boundaries; selected success, zero and ceiling cases
include complete budget x cancellation prefix grids. Source and outcome
comparison includes exact value, diagnostic code/cause, both endpoints of the
source span (line/column/offset), diagnostic source, steps, polls, calls after
unwind, returned and output. These are bounded deterministic context-poll
cutoffs, not OS-level asynchronous target cancellation. Intermediate numeric
ceilings are checked before proceeding; quotient truncates toward zero,
remainder has dividend sign. Cancellation has precedence at each charge.
No final result is published through the modeled result field on any failure.
The harness itself emits a diagnostic JSON row, not a program side effect.

## Qualification

Canonical and admitted nested Runic matched 9,864 exact observations:

| Outcome | Count |
|---|---:|
| Success | 274 |
| Logical budget refusal | 4,487 |
| Source-bound cancellation | 4,630 |
| Initial host cancellation | 389 |
| Numerical ceiling refusal | 48 |
| Zero-divisor refusal | 36 |

Decoded rows SHA-256:
`7b0f85a8f7a009f38c0bc5b14e93de3694f0ffa2454e8670697dab2dbae9ba3b`.
Decoded actual bundles SHA-256:
`fe85b44cfede0ba5811995f424c41f73396f0eedd27f33cc0366675d44189c56`.

A separate mathematical/scheduling source oracle (oracle.py)
uses floor-division adjustment rather than either target arithmetic helper,
and reconstructs all 9,864 governed outcomes without interpreting records or
generated target source. All exact fields matched.

The final clean qualification executed 25 Python source files and compiled
and executed 25 Go source files. All 9,864 cases per target matched (19,728
foreign-target observations), including full span endpoints, publication and
counters, with no disagreement. The prior original checker accepted 500
malformed type counterexamples (450 floats and 50 Booleans); the new strict
Python and Go gates accepted 50 intended references and both rejected 33,175
malformed/stale field submissions plus seven additional raw encoding/decoded
key controls. Independent artifact checking rejected 250 code/helper mutants.
The actual foreign processes refused 550 malformed input wires without output.
All 14 executed semantic mutants were both denied by artifact checking and
detected by differential execution, including wrong signed quotient/remainder,
omitted ceiling, poll-as-charge, omitted post-call poll, budget-before-cancel,
and failed-result publication. Full outcome details and per-mutant difference
counts appear in the two qualification logs.

The Go source witness was run a second time after formatting its inert
template, and both raw evidence streams matched byte-for-byte. The final clean
qualification was then rerun. The reproduction wrapper's individual stages,
including artifact archive unpack/byte comparison and binding regeneration,
were independently exercised; the wrapper was syntax-checked but not run as
a third complete end-to-end repetition. No maintained source changes or full
new runtime regression/race qualification are claimed for this research-only
translation witness.
The first negative remainder injector bypassed its zero-divisor guard and
raised a foreign-language exception. That was a defect in the injected test,
not the unmodified generated artifact. The injector was repaired to retain
governed zero refusal while changing nonzero remainder semantics; both final
remainder targets were independently re-executed, and the complete qualification
was rerun after correcting the injector.

All deterministic artifacts and evidence are privately staged for separate
authorization; maintained source is untouched. No timing claims.

## Run an independently executable generated artifact

The archives hold 25 exact SIC source witnesses, 25 Python source files and
25 Go source files. Extract artifacts into a disposable directory. For the
division/division witness (program18), using the bounded host input protocol
`a b c step_budget cancel_poll` (canonical decimal, LF-terminated):

```sh
printf '%s\n' '-7 3 2 1000 0' | python3 program18.py
go build -buildvcs=false -o program18 program18.go
printf '%s\n' '-7 3 2 1000 0' | ./program18
```

Both return exact -1 with 13 logical charges and 24 polls in the successful
modeled result. The transport accepts bounded decimal integers up to 65,536
bits, charges/budget inputs up to nine decimal digits, and a line up to 65,536
bytes. The harness is deliberately local and pure; it is not an untrusted
network service or capability-granting production interface.

Run `bash reproduce.sh /path/to/SIC-lang /new/output` with both pinned Git
objects available, Go 1.26.4 and Python 3.11+. It verifies the packet manifest,
constructs a disposable copy of the exact maintained baseline, reruns the
actual canonical/nested witness, compares decoded byte streams, reruns
both target gates and actual generated source artifacts, verifies all binding
digests and compares the generated source files byte-for-byte. No network,
publication, merge, toolchain substitution or updates to the supplied repo.

## Explicit exclusions and next gate

The independent source checker recognizes one fixed ASCII, finite, acyclic,
ordinary INTEGER two-WORK shape; arbitrary source syntax, recursive calls,
branch/loop/effectful/protected or observation semantics, other types,
arbitrary foreign target code and arbitrary optimization are refused.
There is no whole-compiler or target-binary proof. Trusted components include
the maintained Go compiler/runtime, independent recognizer, artifact-checker
and helper templates, Python/Go runtimes, OS and local test harness. Generated
programs have no authority to access external systems. No real asynchronous
cancellation, isolation/security certification, physical device qualification
or performance campaign has been claimed. A translation of a more expressive
program requires independently established source, record, target and governance
correspondence; do not generalize from this finite experiment.
