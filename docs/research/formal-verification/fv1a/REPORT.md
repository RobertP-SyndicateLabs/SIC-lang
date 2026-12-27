# FV.1a — first mechanized SIC typed INTEGER and governed execution witness

**Disposition: PASS for a bounded independent mathematical model and empirical
implementation correspondence.** No proof of the SIC parser, CHECK, general
compiler correctness, actual emitted native code, or arbitrary source-language
semantics. No maintained runtime, grammar, branch or execution selection change.
No native specialization is authorized by this work.

## Exact identity and tools

- Maintained source commit: 30230221b2756b8c6f06f5acd48bf062596802d5.
- Maintained tree: 2f9f266fabee4aeafc204e3889376724c6423269.
- Prior design: FV.0, 37886619c92216d07c07efde29d293bd355a8707,
  docs/research/formal-verification/fv0/REPORT.md.
- Actual witness: conformance/canonical/valid/FirstLight.sic, exact SHA256
  8629d5f2a8e35b515f253af59463554fea3e3668447e12c9471ac5fae5febc80.
  Its independent typed AST mapping is Calibrate(capacity,demand), returning
  capacity minus demand; exact six-field spans are in the model and
  evidence/checked-ast.txt.
- Official Lean 4.37.0 Linux x86_64, commit
  8ace68f13a4e75a6379035dc8cb6366221ca8c1d. Downloaded official release archive
  was 661,249,391 bytes, SHA256
  7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43;
  matched the digest in the official release API. Toolchain is isolated
  from the maintained Go runtime; no extra package or Mathlib dependency.
- Go 1.26.4 Linux AMD64, PGO off for witnesses. No physical Fold Lean execution.

## The formal object, not a new SIC grammar

FV1a.lean independently defines a typed INTEGER-only AST containing ordinary
literal, parameter reference, unary negate and binary add/subtract/multiply;
a named WORK consists of one BESTOW. References denote exactly the two
admitted immutable ordinary parameters. An explicit state records logical
budget, completed step count, poll count and ordered events. Math uses
Lean's exact Int with strict symmetric bound -2^65536 < x < 2^65536,
the mathematical magnitude counterpart of SIC's 65,536-bit ceiling.

Every charge first observes the scheduled lifetime; only a successfully
admitted charge increments steps. Each evaluated arithmetic intermediate
is checked, left operands precede right, and a refusal halts sequencing.
The root host-lifetime poll has no SIC source span, while source-bound
cancellation, budget and ceiling refusals map to actual source spans and
diagnostics (C1-R018 and the two distinguishable C1-R001 causes).
The modeled root invocation, BESTOW instruction, pre-publication lifetime
check, independent root expression consequence-admission lifetime check,
expression entries, arithmetic result, post-expression publication check,
typed return, and host capture are separate events. The successful
Calibrate witness uses 5 logical charges and 10 lifetime polls.

Assumptions: already CHECKed ordinary selected WORK, two valid typed
INTEGER arguments in the admitted domain, no taint/observation/authority,
fresh invocation frame, no effects or calls, deterministic sticky
cancellation indexed by lifetime polls (not wall-clock time), valid
nonnegative budget, no host failure. The reference AST mapping and actual
Go source correspondence are empirical and separately reviewed; run
does not model invalid decimal input, source CHECK failure, host API
argument error, active observation freshness, allocation failure, or
implementation details of adaptive integer storage and frame restoration.
The model is single-WORK expression semantics, not a language restriction.

## Mechanized theorems

The three Lean proof modules contain 26 named checked theorem declarations.
The model proves the exact effect of successful, exhausted and cancelled
charge attempts; cancellation precedes budget refusal even at coincidence.
The Calibrate theorem is general over the arithmetic operands and budget:
when the exact difference is in range and budget is at least 5 with no
cancellation, the outcome equals mathematical subtraction with the exact
success trace; outside the magnitude domain it refuses at the arithmetic
span, with no host capture. Positive/negative boundary overflow and maximum
admitted magnitude are proved, as are explicit budget and cancellation
prefixes, including cancellation during host capture after a typed return.
The independent meaning interpretation and structural induction theorem
establish successful evaluation exactness and domain membership for all
expressions of this typed AST, conditional on both parameter values being
domain-valid. Totality is not claimed because intermediate results may refuse.

The FirstLight witness gives 35 for 120,85. The separate direct named
invocation proof gives 5 for 120,115; this is not authorization of MAIN's
reserve policy (MAIN is outside the formal model). A small-cap model
witness proves overflow before later demotion cannot be skipped.

A general bounded-domain theorem proves for both operands in [-1000,1000]
the mathematical difference in [-2000,2000], inside SIC's ceiling. A
separate theorem relates subtraction of actual Lean BitVec 64 values and
signed interpretation to that exact difference throughout that domain.
This authorizes no optimization: the theorem is about the abstract bitvector
operation, not CPU instructions, actual Go storage, Runic tags, host input
guard, lowered code or emitted artifact.

Kernel elaboration succeeded for all 26 declarations. The transitive axiom
inventory for every theorem reports only the allowed standard Lean logic
axioms: propext, Classical.choice, Quot.sound. No new axiom, proof hole,
unchecked definition, native proof evaluation or kernel bypass was used.
The official bundled leanchecker replays all three generated declaration
modules successfully. A direct .olean attempt with the separately
implemented bundled lean4lean checker failed to read the header; retained.
Using its supported export route, leanexport FV1aAudit -- followed by
26 names and lean4lean --import, **1,731 transitive declarations checked**
successfully. This is an independent checker replay, not the full
challenge/solution comparator security protocol and not verification of
the intended statement by a separate human. Exact proof export and hash
are retained. The toolchain and libraries remain part of the trust base.
The proof checker initially exceeded available constraints on monolithic
normalization; the same claims were organized into small modules and
proved by bounded simplification rather than bypassing verification.

Primary verification guide:
https://lean-lang.org/doc/reference/4.37.0/ValidatingProofs/
Toolchain release:
https://github.com/leanprover/lean4/releases/tag/v4.37.0

## Implementation evidence (Linux only)

The Lean executable model and Go actual execution adapter use a frozen finite
matrix of 12 operand pairs (including signed int64 promotion boundaries,
positive/negative 65,536-bit magnitude boundaries, cancellation and wide
demotion), budgets 0..6, cancellation schedules 0..11 (0 = no cancellation).
That is 1,008 comparisons. The Go adapter runs the actual maintained
canonical named-WORK interpreter, Runic evaluator and bounded invocation API,
compares complete existing fingerprints (return value, diagnostic, source
span, cause, output, completed steps, poll count, call restoration), then
records the actual ordered canonical poll, charge, arithmetic, return,
capture and refusal trace via narrowly added observers in a disposable
copy. Actual host boundary wrapper matches the maintained named invocation
contract. The observer does not change the underlying operations or
release a value early. An independent second test on a pristine pinned
maintained runtime (only a test-only adapter) repeats the 1,008 model
summaries and canonical/Runic/API fingerprints, with twelve extra actual
public default-budget Invoke calls. Actual CLI:
canonical FirstLight prints "The core is stable." and 35; explicit Runic
Calibrate 120 85 returns 35; explicit Calibrate 120 115 returns 5.

| Refusal/result | Cases |
|---|---:|
| Successful complete host capture | 36 |
| Budget refusal C1-R001 | 408 |
| Numerical ceiling refusal C1-R001 | 24 |
| Source lifetime refusal C1-R018 | 456 |
| Initial raw host cancellation | 84 |
| **Total** | **1008** |

All 7,644 ordered events and exact trace rows match bit-for-bit; event
counts: 4,686 poll attempts, 1,824 completed charges, 72 arithmetic-result
events, 54 typed return events, 36 final host capture events, 972 refusals.
Both raw TSV streams SHA256:
7234a427845aa1ff3e24cc44d235be3dff749f91e9bb4c31d1eb0f5c093c1092.
These are finite repeated observations, not a formal proof about already
compiled Go bytes. In particular the trace correspondence is instrumented;
the pristine test qualifies summaries and outputs without tracing.

**Important adverse witness preserved.** The first independently written
model omitted the uncharged root expression consequence-admission poll,
which lives in canonical_consequence_admission.go, not the expression-entry
charge itself. Although its initial mathematical theorems accepted, the
empirical model differed in 360 of 924 initial rows, including 180
status-coordinate disagreements. Actual canonical/Runic/API fingerprints
still matched. The additional poll was confirmed from the exact source,
added to the model, the theorem statements reviewed/reproved (success
changed from 9 to the correct 10 polls), and the full matrix extended to
one-past-final cancellation cutoff 11. Original initial rows and mismatch
counts are retained, final rows match all cases. This concrete discrepancy
illustrates why mechanization is not sufficient without checking the
semantic correspondence of the definitions.

## Reproduce and disposition

The pinned reproduction runner uses a full local SIC checkout containing the
maintained source pin, an official verified Lean 4.37.0 installation and
Go 1.26.4. It never modifies the checked-out branch or reaches the network.
It authenticates exact base tree and selected source identities, builds
in a new disposable workspace, checks theorems and prints axioms, replays
both kernel paths, exports proof declarations, executes the model and
compares actual uninstrumented summaries and instrumented ordered traces,
then runs the actual user CLI. Raw numerical/trace evidence and proof export
are compressed losslessly; no owner device paths or private data.

FV.1a meets a meaningful first mathematical subset milestone: independent
typed AST semantics, exact arithmetic, selected formal governance properties
and finite actual implementation agreement. It does NOT prove any actual
arbitrary source parser/validator, representation transformation, Runic
evaluator correctness, cancellation scheduler, native code semantics, or
real-world authorization. Recommended next separate gate: FV.1b source-byte
and CHECK correspondence for this typed AST, then FV.2 actual admitted
record relation, validator and trace-preserving model/implementation proof.
Keep grammar and maintained runtime untouched.

### Fresh standalone reproduction result

The exact standalone reproduction script was rerun end-to-end in a fresh
disposable Linux AMD64 workspace with a cold separate Go cache. Kernel
checking, same-kernel replay and independent exported-proof checker all
passed; 1,731 exported declarations and all 26 selected theorem axiom
inventories rechecked. The new proof-export raw SHA256 exactly matched the
preserved export. Both model and observed Go TSV byte streams matched the
original reference exactly. Actual uninstrumented and instrumented tests,
CLI and independent recount all passed. The complete output is preserved
in evidence/runner-validation.txt, ending FV1A_REPRODUCTION_PASS.
