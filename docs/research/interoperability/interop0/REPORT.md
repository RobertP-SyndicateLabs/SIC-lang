# Interoperability.0: bounded semantic correspondence design

Disposition: isolated design witness, not a maintained backend. Canonical SIC
stands on its own; Runic is a meaning-preserving representation, not a mandate
to depend on Python or Go. Baseline main b7e080f0e00a842ed3f044d5045fb80a47498fb8,
tree bacfb164c2b359230796e18a3aff9630d65ecaa2. Go 1.26.4 Linux AMD64.

## Architecture
A future translator emits candidate target artifact and certificate binding exact
source bytes, semantic profile/version, declared WORK, admitted actual Runic
representation, spans, target backend version, target artifact digest, input
domain, capabilities and resource policy. Independent checker reconstructs
admissible correspondence from authority and verifies actual records and target
artifact; stale or uncertain mapping refuses before execution. Hash identity is
not semantic proof. Target execution requires trusted host/runtime, arithmetic,
cancellation adapter, publication barrier and separately bounded effects. Neither
foreign language nor target output has authority to release external effects.

Equal final integers alone are insufficient. Intermediate numerical ceiling,
source-bound cancellation, logical cost and refusal ordering are obligations.
Reassociation, fusion or optimization that changes these is not equivalent.
Python floor quotient differs from SIC truncation toward zero and dividend-signed
remainder. Go fixed-width INTEGER can wrap; math/big Quo/Rem are suitable primitives
when bounded after each operation. Neither target implicitly implements SIC
governance. In (a*b)/c an intermediate can exceed the 65,536-bit ceiling even
when the final value fits.

## Witness
Strict existing canonical source envelope: named WORK Parent with three INTEGER
parameters a,b,c, SIGIL local BE a <op1> b and BESTOW local <op2> c, empty MAIN.
All 25 operator pairs +,-,*,/,% and 8 fixed signed input triples including zero,
64-bit and near-ceiling values. No general parser, calls, branches, effects,
protected or non-INTEGER values. Portable 18-record contract (not actual Runic
numeric encoding) specifies ordering, calculations, bindings and terminal
publication. Producer extracts strict body; independent recognizer fullmatches
exact envelope and reconstructs ordered record template. Python and separate Go
target interpreters consume checked records; no SIC calls. Not generated target
source or verified executable backend. Go JSON transport is a local checked
harness, not safe as an untrusted gateway.

Actual maintained canonical/nested Runic witnesses matched complete fingerprints.
Python and Go targets matched projected value/code/cause/source/output/steps/polls/
calls/returned and start line only. Full source spans, actual emitted Runic to
target records, host isolation and real asynchronous cancellation remain open.
No general proof or claims about external toolchains or physical timing.

## Initial actual evidence and recovery
Initial execution before disk loss passed 4,583 canonical/nested comparisons
and both target comparisons. Outcomes: 246 success, 1,986 budget refusals, 18
numerical ceiling, 2,030 source cancellation, 267 host cancellation, 36 zero
divisor. Checker rejected 1,175 delete/duplicate, swapped operand, wrong operator
and altered source controls. Actual Python semantic mutants detected floor (33),
wrap64 (46), omitted ceiling (18), budget before cancellation (217).
Decoded evidence SHA-256
9d0391e626f65e7fe5aea91b665774e7a8cd0f6221c0d8172b2d8edb40bcdc25.
The initial evidence was lost during a cloud interruption, but a fresh reconstructed
run with GOMAXPROCS=2 / go -p 2 reproduced the exact earlier summary and decoded
row SHA-256. Both target comparisons and all negative tests passed again.
The actual reconstructed raw evidence is archived as evidence/rows.jsonl.gz;
full fresh reproduction log is included. No claim of general-purpose execution.

Run bash reproduce.sh /path/to/SIC-lang /new/output with Go 1.26.4 Python 3.11+.
It verifies manifest and baseline tree, constructs disposable source overlay,
runs actual canonical/nested witness, matches both adapters and negative tests,
and compares deterministic summary and full decoded row hash. It cannot mutate
the supplied repository. No network calls or publication.

Next gate: independently validate actual numeric Runic records and generated
target artifacts, full spans and traces, bind toolchain and host assumptions,
then widen coverage only with evidence. Keep standalone application capability
development independent of this research.
