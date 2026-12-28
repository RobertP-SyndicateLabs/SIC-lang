# FV.1b — mechanized source-to-model correspondence witness

**Disposition: PASS, exact bounded source language and mathematical model;
actual SIC implementation correspondence is empirical.** This does not
prove the maintained Go parser, CHECK, compiler or arbitrary SIC semantics.
No runtime/grammar changes, source restrictions, native lowering,
automatic backend selection, or release are authorized by this gate.

## Identity and reconciliation

- Exact Integration III main: 5799f03faa4d7e4491b0a76b1af3b824d3070f25.
  Tree a8d0c3141fdcef23e1568e30e0c44c27472c588a.
- Prior FV.1a publication: e165f68f2fe89254a14d288b2e36d7d5adfff041.
  Its maintained base was Integration II 30230221b2756b8c6f06f5acd48bf062596802d5,
  tree 2f9f266fabee4aeafc204e3889376724c6423269.
- Integration III changed 19 paths, including canonical/validate.go, the
  canonical bridge and Runic quota/remainder implementation. This
  investigation authenticates the new tree, not the previous tree.
  FirstLight.sic and the two FV.1a proof modules are byte-identical to the
  prior published witness. Exact path and hash reconciliations are retained.
- Linux AMD64, Go 1.26.4, PGO off; official Lean 4.37.0 x86_64 commit
  8ace68f13a4e75a6379035dc8cb6366221ca8c1d, archive SHA256
  7b808df6098591a7f3ce1d473e7a6d55043683fc9fb35242db744ce871f25a43.
  No physical Android Lean or race run. The toolchain is not a runtime
  dependency.

## What the source theorem says

A strict *research witness language* is defined independently as exact ASCII
bytes, preserving the original FirstLight.sic header, Calibrate signature,
and entire MAIN suffix. Its selected Calibrate BESTOW expression has either
one term, or two terms separated by single ASCII spaces and one of +, -, *.
A term is capacity, demand, 0, 1, 7 or 9, optionally with a leading minus.
This yields exactly 12 + 12*3*12 = 444 possible distinct complete manuscripts.
This is **not** the extent of SIC grammar, not a new admission restriction,
and not a proof of the envelope's MAIN execution. Variations in whitespace,
spelling, parameters, larger literals, nesting, division, comments,
authority and effects are deliberately outside this particular witness.
An outside result is not necessarily a SIC CHECK refusal.

The model defines an independent reader: extract candidate expression
bytes, split exact tokens, parse term and operator identity, then verify
complete source byte equality against the exact rendered shape and
envelope. This is not enumeration of 444 complete source strings by the
reader. Render/decode inverse and injection theorems establish complete
membership and no two shapes with the same bytes. The certificate
then requires equality of the complete structured FV.1a Work model
(projected selected WORK span, BESTOW span and recursive typed expression
including every node's source span, operand order, operator, and
literal/reference identity). It does not accept a matching hash as a
substitute for exact bytes or matching structure.

Theorems prove completeness (all generated shapes are accepted with their
exact AST), soundness (accepted certificate implies exact rendered source
and exact model), uniqueness (a source cannot certify two different
models), and expression span correspondence. The FirstLight source shape
produces the old Calibrate AST exactly and inherits the full successful
governed subtraction theorem. A second independently defined source-shape
mathematical meaning is linked to FV.1a's structural mathematical
denotation. All successful modeled full invocations for any certified
source return that independent meaning and are inside the numeric
domain, assuming two domain-valid arguments. The theorem does not
promise success on budget exhaustion, cancellation or overflow. It
applies to the abstract governed execution model, not compiled Go code.
The same distinct source positions, return obligations, exact arithmetic
and cancellation semantics of FV.1a are retained.

## Proof evidence

30 new Lean theorem declarations passed kernel elaboration and same-kernel
replay. Their transitive axiom inventory contains only allowed standard
Lean axioms propext, Classical.choice, Quot.sound (several declarations
require none). No custom axiom, proof hole, unchecked proof, native proof
evaluation or kernel bypass. Exported declarations independently replayed
with lean4lean: 2160 transitive declarations checked. Decoded proof export
SHA256 109ce5ad76a735b9e4cfa5cee5be470f9653315d8dffb75a2aac945fa48b8227.
The standard library, toolchain and independent checker's implementation
remain in the trust base. This is an exported-declaration replay, not a
separately authored external comparator/challenge validation.

The independent checker initially failed to launch because its subprocess
could not find Lean on PATH; the original tool error is retained.
Retry with exact pinned toolchain path passed. An earlier 20-theorem
source-only gate also replayed 2107 declarations; the final result above
includes the ten meaning/span theorems.

## Actual CHECK-to-model bridge and adversarial evidence

A separately written Python generator enumerates all 444 profile members,
then creates 606 distinct outside-scope cases (single-bit alteration
throughout actual FirstLight and representative unsupported formatting,
identities, expressions and envelope changes). Positive expectation
depends on exact byte membership, not on Go or Lean output. Actual Go
canonical.Check runs on every source. Adapter requires selected ordinary
Calibrate, exact two immutable named INTEGER arguments, INTEGER result,
one ordinary BESTOW and supported typed expression nodes without extra
public payloads. It emits a transparent recursive wire descriptor with
every relevant byte offset, line and column. Lean parses the wire into
the structured FV.1a Work and checks its exact byte/AST certificate.
Unexported parser annotations, parameter/name spans not in the FV.1a Work
model, general CHECK and wire parsing itself remain trusted empirical
boundaries. The adapter is test-only and does not add a production path.

| Evidence | Result |
|---|---:|
| Exact source corpus | 1050 |
| Profile members actual CHECK + structured certificate | 444/444 |
| Outside-profile source rejected by independent byte reader | 606/606 |
| Actual Go CHECK refusals among outside-profile | 535 |
| Go accepts outside profile but projection refuses | 4 |
| Go produces compatible AST but exact source outside profile | 67 |
| Deliberately altered AST instances rejected | 18846 |
| Stale/malformed wire controls caught | 8 |
| Deliberately unsound proof/model mutations caught | 4 |

The 67 compatible projections outside the strict byte grammar demonstrate
why source identity is independently enforced; these are not Go bugs.
Altered AST controls change each relevant source-span field at each
recursive node, work or return coordinates, reference/literal/operator
identity, operand order or structure; unchanged (e.g. identical swapped
children) variants are excluded. Separate wire mutations alter valid
source identity, stale model, span, reference, missing/trailing node,
malformed hex and empty wire. All are rejected. Four deliberate proof
changes omit the exact source guard, omit AST equality, replace
subtraction with addition, and shift a source coordinate. Each causes
kernel checking to fail. The intentional broken-proof logs retain
expected errors and axiom diagnostics of the rejected versions.

## Execution correspondence and implementation verification

For every accepted source, actual canonical/Runic/API equality is tested
with three signed input pairs and seven budget/cancellation schedules:
444*3*7 = 9324 rows. The structured Lean model is executed using the
actual accepted Go projection, not merely the generator's intended AST.
Actual value/refusal, diagnostic and source coordinates where applicable,
completed logical charges, lifetime poll attempts, and exact output/API
fingerprints agree. The uninstrumented Go fingerprint additionally checks
ownership restoration/no output and absence of observation metadata.
Independent Python verification recomputes the projected source byte
coordinates and separately interpreted arithmetic for successful cases.

| Outcome | Rows |
|---|---:|
| Successful host capture | 2394 |
| Budget refusal C1-R001 | 2646 |
| Initial host cancellation | 1332 |
| Source cancellation C1-R018 | 2952 |
| Total | 9324 |

Go and Lean execution-summary streams are byte-identical, SHA256
11178c3e33452475960b9d8a7d84cb53d218ed007d0497a265528b5fcf701720.
No additional full ordered actual Go trace qualification or physical
Android/ARM64 run is claimed for this gate. The prior 1008 precisely
frozen wide-boundary/cancellation summary observations were replayed on
the Integration III pin using the original FV.1a test adapter, matching
canonical/Runic/API and 12 actual public Invoke calls. Prior FV.1a
instrumented trace evidence remains historical at its original pin.

Full Linux ordinary regression, vet, actual CLI build and FirstLight
canonical/explicit Runic results (stable/35, 35, 5) passed. Focused
Linux race qualification of the new bridge passed and regenerated both
actual admission and actual execution streams byte-for-byte. No maintained
tracked source file modified; only test-only adapters in disposable copy.
No performance claims.

## Next scope

FV.1b closes a concrete narrow source/typed-model checkpoint rather than
formalizing the general SIC parser. Meaningful next work: widen the
independent source relation to recursive expressions, additional literals,
and real selected WORK admission; then prove the independently checked
Runic record relation and its modeled execution trace preservation.
Keep mathematical model correspondence, implementation evidence, runtime
checks and real-world authorization distinct.

### Fresh standalone reproduction

The exact standalone procedure completed from a newly reconstructed source
tree and cold separate Go cache. It passed all regular/focused race/CLI and
prior-boundary tests, reran all 30 axiom audits, replayed 2160 transitive
declarations using the independent checker, requalified all 1050 source
rows, 18846 structural corruptions, 9324 execution rows and all 12 separate
negative controls. Every one of six frozen decoded fixture, admission,
execution and proof export hashes matched exactly. Fresh complete log ends
FV1B_REPRODUCTION_PASS. No repository source changes or toolchain publication.
