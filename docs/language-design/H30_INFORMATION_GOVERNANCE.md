# H.3.0 - Governed Information Flow

Status: proposed design, not implemented or ratified in full.

## Foundation

Authoritative H.2: fad6ef687c8e025ac5bfaaf451a6ac5daf31bdd0
Tree: 4c10ec63242c1771cd4723f4ddeeb5e8394c400e
Native adoption report: SIC-H2-ADOPTION.rXLnNP.txt
SHA256: b7be8c40d6442b2e2904d6ee9b5961d2b442b115f32819aa9728e51228336cc8
Creator reported exit 0, local and remote fast-forward, clean tree,
81 commits, 33 files, complete regression and vet. Main unchanged.
Pre-adoption bundle: SIC-H2-PREADOPTION-cb0e5f2fa38b.bundle
SHA256: 6336378be84b6262660f079b89a9bc59c7b8af9340958cb1e1d9caffad864759
Bundle and native evidence remain device-local; remote revision checked.

## Contract proposal

Type, binding alteration, confidentiality, invocation authority and lifetime
are distinct. TO ALTER governs detached binding mutation, not disclosure.
INVISIBLE governs information, including derived and control influence.
Existing direct redaction is not proof of confidentiality.

Use conservative static effect analysis and runtime protection enforcement.
A protected condition must not produce distinguishable public effects solely
through its choice of path. In particular, protecting a destination only
when the protected branch writes it is insufficient: whether a redaction
appears can itself disclose the condition. Analyze potential effects across
all alternatives, including no-op paths, before evaluating the condition.
Do not execute untaken branches. Where effects cannot be bounded or
classified safely, reject the construct before protected-dependent effects.

## Initial semantic obligations

- Direct copies and derived arithmetic, text, comparison and logical results
  retain protection, including short-circuit decisions.
- Mutation cannot implicitly remove existing protection.
- Protected control influences nested passages and invoked WORKs; lexical
  entry or temporary lifetime boundaries cannot reset it.
- For a protected conditional, conservatively classify the union of
  potentially changed accessible destinations before branch selection, or
  reject if the resulting classifications cannot be enforced safely.
- Public output, response publication, persistent writes, network actions,
  externally visible ownership and coordination effects must not differ
  based on protected control without an explicit approved release policy.
- Protected-dependent errors, returns, early exit, loop exhaustion and
  handler selection are observable channels; do not claim them secured
  merely by propagating value labels. Reject unsupported protected control
  constructs or establish a sound effect contract before admitting them.
- EPHEMERAL restoration must not erase persistent protection obligations
  arising from surviving effects. Exact restoration remains required for
  temporary representations; interaction with protection must be specified.
- Invocation authority is not disclosure authority. A seal, TO ALTER, or
  DRAWING UPON cannot declassify information.
- Explicit authorized disclosure requires separate Creator design and
  review. UNVEIL is a vocabulary candidate only; no syntax authorized.

## Threat model and qualification

Initial target: confidentiality of protected inputs against an observer of
ordinary public manuscript effects, including output content and presence,
public final state, externally published results, and visible consequence
identity. Compare executions with equal public inputs and different
protected inputs. Explicitly authorized release is a separate exception.
Timing, physical side channels, host inspection, memory forensics and
resource usage are not guaranteed by this initial contract. Termination,
cancellation and budget exhaustion require explicit treatment; no blanket
noninterference claim until their observable consequences are specified.
No claim of cryptographic protection or hostile host isolation.

Qualification must include opposite branch outcomes, missing ELSE, nested
conditions, loops, calls, CHOIR/WEAVE, temporary restoration, short circuit,
errors and recovery, return/publication, and rejection before effects.
Preserve public-only behavior and exact computational representations.
Use paired executions and compare entire public effect traces, not just
payload redaction. Reproduce the 14 existing INVISIBLE leak probes.
Historical semantics must be characterized and compatibility decisions
recorded before changes to maintained behavior.

## Implementation sequencing

H.3.0 inventory current expression, effect and protection boundaries.
H.3.1 propose common protected expression outcome and propagation.
H.3.2 reconcile establishment and mutation, including proposed BECOMES.
H.3.3 integrate protected control and effect contracts.
H.3.4 differential and adversarial qualification.
Subdivisions are provisional. No production code modified by this record.

Open decisions: release authority, protected control restrictions,
termination/error policy, historical compatibility. H.2 residuals:
selective lookup accounting, characterization helper relocation, dynamic
contextual access, observation freshness, explicit CORE delegation.
Do not silently retire historical capability.

## H.3.1 native qualification

Qualified production candidate: a1f2c93b74dba305f647bc4ee41aa1a3350efe77
Evidence: SIC-H31-EXPRESSION.DWBbm4.txt
SHA256: 21905ff5ccaf3d9f3585a81c1a2367c2f08b135cd08d651c10c0e229d37ad0d1
Creator reported native exit 0. Coherent reference capture, retained
expanded integer identity, empty TEXT, false BOOLEAN, protection
association, unary/binary/text propagation, short circuit, exact steps,
invalid shadow and missing rejection, budget exhaustion, cancellation,
argument transfer and explicit publication qualification passed.
Historical expression, canonical computation, H.2 invocation foundation,
integrated governance, grammar, full regression, vet and repository
preservation passed. Targeted expression suite 0.015s; historical 0.142s;
canonical computation 0.122s; invocation foundation 0.084s; integrated
compiler governance 32.893s; grammar 0.378s; full compiler 11.979s.
No new value representation or evaluator. No grammar change. No adoption.
This qualifies explicit-flow preservation only. Implicit control influence,
protected consequence handling and authorized disclosure remain open.
Next: H.3.2 establishment and mutation reconciliation, including proposed
BECOMES vocabulary and compatibility decision. Do not freeze expression
semantics before confidentiality obligations are settled.

## H.3.2a native qualification

Candidate: 924e72b78aeeedccd4b3136ac6b7ff0cd9fae78e
Evidence: SIC-H32-RECOGNITION.TYViEP.txt
SHA256: 7aa53d1f1f3390d7857247f8f14ccf800f3a4b6ef53e73fd9690a13f171940d2
Creator reported exit 0 on Go 1.26.4 android/arm64; remote candidate
independently confirmed. Contextual BECOMES recognizes identifier plus
case-insensitive contextual second token before consuming either.
Existing Mutation AST and runtime retained. SET TO remains transitional
canonical preview compatibility, not a second execution mechanism.
Original diagnostic tests unchanged. Complete grammar, execution,
expression outcomes, integrated governance, full regression, vet passed.
Prior evidence authenticated: reserved TEXT test identifier corrected;
over-broad identifier dispatch narrowed; failed exact-text patch replaced
by bounded source recognition. No authoritative or historical source
modified. Candidate not adopted. Next: migrate canonical specimens and
active grammar documentation, preserve historical documents and historical
execution, then decide final canonical SET migration diagnostic policy.
Implicit information flow and authorized disclosure remain unresolved.

## H.3.2b migration evidence and H.3.2c candidate

Native migration: 1a76d9209b7992b7e6218ef1b3457c04b22642b3
Report: SIC-H32-MIGRATION.26Z8OR.txt
SHA256: 8038ef9e87983370159673e46e2410b32b647a32a7fc1133280f3a9ef9441ada
Creator reported exit 0, 16 files, full canonical and repository tests,
vet, synchronized isolated branch. Transformation conformance passed.
H.3.2c removes the temporary canonical SET alternative, retaining lexical
recognition for a migration diagnostic at the original token. Historical
frontend and mutation execution unchanged. Creator approved continuation
of the proposed retirement. Candidate qualification pending; no adoption.

## H.3.2c and H.3.2d.1 native qualification

Canonical finalization:
ea671c489bdcd4601a4d0d76cd09fdbfeedd96e6

Evidence:
SIC-H32-FINAL-RECONCILIATION.iwbonp.txt

SHA256:
9d4e7506d346484b6f9dfd4e989bdd1537acbb24ae73b6c2e73ce96301545208

Associated binding outcomes:
7d446d21683c2c5561f54b22ca86d28fa3b596a9

Evidence:
SIC-H32-ASSOCIATED.RedGKo.txt

SHA256:
292fc88de2f63112dfdb8adfeab42c4c57f88643877c304449ff1a7e867aac05

Both campaigns completed native qualification,
complete repository regression and static analysis.

## H.3.2d.2-3 predecessor characterization

The existing computational implementation was
characterized before convergence.

Twelve direct runtime rejection scenarios and
one successful exact-restoration scenario passed.

Evidence:
SIC-H32-BASELINE-RECOVERY.6F6rhB.txt

SHA256:
d736d5b4611c1b2773407102f7891a061eee64a912bd620fe404077e1563d8fa

Qualification fixture SHA256:
3e4c5a0e7c17f3b406393a53ef2b5bbd9debda8f7422e61e6c540d084e1f8080

Initial qualification failures were attributable
to test-context initialization and corrective
script source recognition, not production changes.

## H.3.2d.2-3 computational convergence

Temporary replacement and ordinary mutation share
typed representation compatibility.

Ordinary establishment, temporary establishment
and mutation converge through a common canonical
publication boundary over existing SIGIL storage.

Instruction-specific admission ordering remains
unchanged. No new storage or mutation engine exists.

The identical characterized qualification fixture
must pass against the converged implementation.

Qualification compares exact observed binding
snapshots, protection markers, execution accounting,
lifetime ledger cardinality and predecessor
restoration.

This is not an exhaustive lifetime-ledger-content
comparison or arbitrary transactional rollback.

Implicit information flow and authorized disclosure
remain outstanding governing responsibilities.

## H.3.2d.2-3 native qualification

Candidate:
f4b8fe898bda748b846d9f1f4dd7548b4b0d46b9

Evidence:
SIC-H32-CONVERGENCE.eV6aQ8.txt

SHA256:
0a04fa2c3adeed0498484c62f8b180c494dca63fa3fb62b1705ac1871e028fd0

Native qualification completed with exit zero.

Twelve runtime rejection scenarios and exact
predecessor restoration passed against both
computational implementations using the same
byte-identical qualification fixture.

Typed compatibility and canonical binding
publication are shared computational responsibilities.

## H.3.2d.4 historical reconciliation

Historical RAISE exact-integer publication,
RAISE legacy numeric publication, and LOWER
exact-integer publication use the existing
assignSigilRepresentation boundary.

This is a publication reconciliation, not a
change to historical arithmetic interpretation.

Historical and canonical computational publication
converge through storeSigilBinding, preserving
retained representation and protection metadata.

Existing historical response eligibility,
textual realization, lifetime restoration,
and instruction-specific admission remain intact.

No additional mutation or storage engine is introduced.

Predecessor and candidate qualification coverage
and test outcomes are compared directly.

This does not establish comprehensive historical
and canonical semantic equivalence.

H.3.3 protected control flow and observable effects
remain the next information-governance responsibility.

## H.3.2 final native qualification

Candidate:
326f5ff8bd627df2abd0d5b997a46437abccd9f3

Evidence:
SIC-H32-HISTORICAL.WlmtGC.txt

SHA256:
65c190f738b5d6f0bfab39007aa6d764692792cc1494e39074264b6745096ac5

Historical reconciliation produced 642 matching
qualification test events, zero skipped events,
complete regression and successful static analysis.

H.3.2 is complete on the isolated candidate.
Authoritative adoption remains separate.

## Independent review of H.3.2

Creator supplied Claude's independent review of
candidate 326f5ff.

Reported findings:

- H.2 authoritative adoption verified.
- H.3 build and static analysis passed.
- Complete regression with race detection passed.
- Thirteen additional BECOMES edge cases passed.
- Contextual keyword identity preserved.
- Protected mutation persistence preserved.
- H.3.0 information-governance proposal reviewed.
- Existing implicit information-flow probes remained
  reproducible after canonical spelling migration.

The reviewed revision predates H.3.3 enforcement.

Independent review also proposed more specific
migration diagnostics for SET and incorrectly ordered
BECOMES constructions. These remain deferred.

This record preserves Creator-supplied review findings,
not independently authenticated review artifacts.

## H.3.3a native qualification

Predecessor:
326f5ff8bd627df2abd0d5b997a46437abccd9f3

Initial integration exposed an occupied runtime
diagnostic identifier before bridge modification.

Failure evidence:
SIC-H33-CONTROL.F1sDbw.txt

SHA256:
c4a428e3420d2de32a2fc1a8660b167c942c87f2a7b83229a1b24221906c04f9

Repository-wide diagnostic inspection identified
existing identifiers through C1-R020.

C1-R021 was allocated to unsupported protected
control admission.

Corrective qualification:
SIC-H33-CORRECTIVE.y6b6EK.txt

SHA256:
d20794bd49a4c12137e3aaa53a2b7d63f2ea51934c7ed5067751d7790fbbbd30

Native qualification completed with exit zero.

The implementation inspects potential protected
dependencies before evaluating DISCERN conditions,
REPEAT conditions and explicit OMEN expressions.

All DISCERN alternative conditions are inspected
before initial branch selection.

Binary dependency inspection is conservative with
respect to runtime short-circuit evaluation.

Qualification covered six differential scenarios
using four protected integer values and four
protected OMEN identities.

Twenty repeated campaigns completed successfully.

Observed binding preservation, lexical identity,
uniform rejection and public computational step
accounting passed the supplied qualification.

Complete repository regression and static analysis
passed. Historical runtime, grammar and underlying
storage implementation remained unchanged.

## H.3.3a limitations and subsequent obligations

The initial policy conservatively rejects protected
control rather than admitting protected effects.

It may reject safe computations and unreachable
protected alternative conditions.

Dependency inspection is not separately charged
to the existing computational execution budget.

General protected expression error disclosure,
transitive invocation effects, observation interaction,
lifetime interaction and historical control behavior
remain outstanding.

No comprehensive noninterference, cryptographic
protection or arbitrary transactional rollback claim
is established.

C1-R021 is an enforcement consequence, not an
authorized information-release mechanism.

The next responsibility is safe protected-effect
admission, including totality and observable
consequence constraints before relaxing rejection.

Independent differential probes must be rerun
against H.3.3 enforcement before closure.

## H.3.3b.1 native qualification

Predecessor:
94e4e2e8e3d88e60e7f887213bc56dc7db56ed82

Native evidence:
SIC-H33-PROTECTED-EFFECTS.07kFBC.txt

SHA256:
4104f7f71465a52f6ec0368218772f0947ae6be28ecddf3f18d972fd617aecc3

Native qualification completed with exit zero.

The initial protected conditional subset admits
one conditional alternative and one OTHERWISE
alternative under a conservative effect contract.

Admission inspects both alternatives before
protected-dependent branch selection.

The initial subset includes supported atomic
BOOLEAN conditions and primitive comparisons.

Alternative bodies may contain compatible literal
mutations of existing writable protected bindings.

Both alternatives require equivalent charged
execution steps and sufficient remaining budget.

Each alternative is bounded to 64 instructions.

Existing computational evaluation, mutation
admission, publication and storage are reused.

Qualification covered:

- Six differential protected INTEGER inputs.
- Twelve unsupported effect scenarios.
- Twenty-four rejection trials per campaign.
- Protection and observed binding preservation.
- Equal charged conditional execution requirements.
- Exact-budget admission.
- Insufficient-budget rejection before selection.
- Canonical manuscript execution.
- Existing conservative control admission.
- Complete repository regression.
- Static analysis.

Historical runtime, canonical grammar and
underlying storage remained unchanged.

## H.3.3b.1 limitations

The initial proof assumes valid immutable typed
representations and stable binding classification
throughout admitted execution.

Admission overhead remains outside separately
charged computational execution accounting.

Host cancellation, concurrent mutation, observation
interaction and general protected expression errors
require further explicit treatment.

The qualified successful differential specimens
exercise INTEGER comparison and mutation.
Additional BOOLEAN, TEXT, multi-destination and
multi-instruction qualification remains necessary
for the implemented admission surface.

Automatic protection promotion, nested protected
control, transitive invocation, iteration, external
effects and unsupported lifetime changes remain
outside the admitted subset.

The implementation does not establish comprehensive
noninterference or cryptographic protection.

Independent review and original leak-probe
requalification remain outstanding.

## H.3.3b.1 finalization

Candidate:
822ed15681a9a989dcd311c4d34b87e30fb81452

Evidence:
SIC-H33B1-FINALIZATION.UQeLau.txt

SHA256:
8b109916e13a42335ba6dc8a17b38f3a499ab272578d6a68feac7577e9a5b374

Qualified sources were preserved byte-identically.

The isolated candidate was committed and synchronized.
Authoritative adoption remains separate.

## H.3.3b.2 protected-effect proof qualification

Qualification extends the existing admission surface
without modifying production execution.

Native tests exercise BOOLEAN conditions, BOOLEAN
and TEXT equality and inequality, expanded INTEGER
comparisons, all six INTEGER comparison operators,
compatible multi-domain protected mutations,
distinct alternative destination sets, nearest
lexical binding identity and untaken alternatives.

The initial 64-instruction-per-alternative admission
bound is tested alongside over-bound rejection,
exact execution budgets and insufficient budgets.

Observed protected representations, public redacted
output, fixed-cost execution and pre-effect
rejection are qualified in the tested specimens.

These tests do not constitute a formal proof of
general noninterference.

Admission traversal accounting, cancellation,
concurrent state assumptions, protected expression
consequences and transitive effects remain open.

Independent review remains required before
expanding the admitted protected-effect contract.

## H.3.3b.2 native qualification evidence

Candidate:
2c9afa2be7f3e24eddc8ee6414d89853961983bb

Evidence:
SIC-H33B2-PROOF.OpQWtd.txt

SHA256:
8f9093d2430bc5a47309a827a0b9c2d94a39d2e44d4a4dc7366c432e329a805e

Native qualification passed 42 scenario executions
per campaign and twenty repeated campaigns.

Complete regression and static analysis passed.

## H.3.3 independent review

Creator supplied Claude's independent review of
candidate 2c9afa2 and its associated review archive.

The review reports that all fourteen original
canonical information-flow specimens now produce
protected output or enforcement rejection.

Additional paired admission probes, execution-budget
sweeps, build, static analysis, complete regression
and race-detector qualification passed as reported.

The independent environment used Go 1.24.7 with a
temporary uncommitted go.mod adjustment.

Reported findings:

H1: Historical grammar retains implicit information
channels. Historical INVISIBLE does not currently
establish canonical control-flow protection.

H2: Host cancellation inside an admitted protected
branch may expose its selected source location.

H3: Admission costs and evaluator accounting are
maintained separately and may subsequently diverge.

Historical compatibility remains a convergence
responsibility, not authorization for wholesale
retirement of historical grammar.

The review does not establish complete confidentiality
or formal noninterference.

## H.3.3c.1 consequence admission

The common expression-outcome boundary inspects
potential protected denominators before division
or remainder evaluation.

Unsupported protected divisors produce C1-R021
independently of their computational payloads.

Public arithmetic and qualified protected numerator
specimens retain existing computational semantics.

Protected cancellation diagnostics are normalized
to the enclosing admitted conditional location.

Other runtime failures and implementation panics
propagate unchanged.

This normalization does not establish cancellation
atomicity, transactional rollback, or complete
cancellation noninterference.

General arithmetic totality, expanded INTEGER
resource consequences, TEXT resource consequences,
protected short-circuit accounting, admission
traversal accounting and transitive effects remain
outstanding.

The next increment reconciles consequence admission
with computational accounting and remaining
protected-dependent expression behavior.

Runic architecture, Distillation, capability
development and comparative qualification remain
separate established development responsibilities.

## H.3.3c.1 native qualification

Candidate:
efe24838cb3966e6a0c538d07ea40cdaa8b3695a

Evidence:
SIC-H33C1-CONSEQUENCES.udXqWX.txt

SHA256:
8785cf4332a47a86054de8b2b2fe36209010743c328cfcbc969979e49cf9015f

Native qualification completed successfully.
The candidate was committed and synchronized.

Protected denominator admission and cancellation
normalization unit tests passed alongside complete
repository regression and static analysis.

## H.3.3c.2 accounting convergence

Canonical instruction and expression entry charges
are shared between execution and fixed-cost admission.

The existing generic step boundary delegates to
the common charging primitive.

Protected conditional and mutation cost estimation
derive supported expression costs structurally.

The existing totality and effect-admission
responsibilities remain separate from cost estimation.

Admitted protected execution verifies its actual
completed cost against the admitted cost.

C1-R022 identifies violation of that invariant.

The runtime invariant detects accounting divergence.
It does not undo already performed effects and is not
a substitute for sound pre-execution admission.

Short-circuit expressions are not admitted by the
fixed-cost structural estimator.

Native qualification covers structural cost agreement,
repeated protected conditionals, exact budgets,
unsupported expression shapes, and synthetic
undercharge and overcharge invariant violations.

Existing canonical execution step requirements
remain unchanged in qualified specimens.

This increment addresses the independent review's
accounting divergence concern within the current
admitted protected subset.

Admission traversal resource accounting, arbitrary
protected arithmetic consequences, variable-cost
expressions, cancellation atomicity and transitive
effect governance remain outstanding.

No comprehensive noninterference claim is made.

## H.3.3c.2 native evidence

Candidate: 9bb82bd986c12bfb8937c2ec76d3855b3f05b50a

Evidence: SIC-H33C2-ACCOUNTING.bWnSXd.txt

SHA256: 14a652bb6b064bd0a337e1b260ca7d1d2ce7db7d183cb93b6d22089ac903f035

Creator reported exit zero, complete regression, static analysis,
and synchronized isolated candidate.

## H.3.3c.3 protected logical accounting candidate

Ordinary AND and OR expressions with a potentially protected left
operand require both operands to be total BOOLEAN atoms. Admission
inspects the entire expression before evaluation. Unsupported shapes
are rejected with C1-R021 regardless of the protected truth value.

For admitted operations the skipped right operand is charged using
the existing expression charge and its source span, without executing
the operand. The selected evaluation remains the existing evaluator.
Public-left short circuit retains its existing evaluated-node accounting.

The prior direct AST fixture permitting a protected decision to skip
a missing binding is intentionally replaced with a total BOOLEAN
operand; paired rejection tests retain the unsafe shape as evidence.

Candidate tests cover both logical operators, both operand values,
budgets zero through five, subsequent redacted communication, and
unsupported operands. Native and independent qualification pending.

This is a bounded logical accounting contract, not a proof of general
expression totality. Protected arithmetic magnitude and TEXT length
resource consequences, admission traversal accounting, observation
and cancellation interactions, and historical grammar remain open.
No public or protected payload is used to decide the admission policy.

## H.3.3c.4 bounded computational proof candidate

Creator approved retaining AND, OR and NOT. Their existing logical
meanings remain unchanged. EITHER ... OR (exclusive disjunction)
and NEITHER ... NOR are candidate linguistic constructions only;
their grammar, evaluation order, precedence, composition, Runic
representation and Distillation mappings require separate design
ratification. No AND/OR synonym is introduced.

The bounded expression proof uses full domain ceilings for every
reference, never its current payload, magnitude, length, or physical
representation. Manuscript literals supply narrower public bounds.
Supported unary and binary operations propagate conservative bounds
and reject unproven totality, including possibly zero denominators,
overflowing integer magnitude, and overflowing text length.

Fixed-cost structural accounting is widened separately from proof
of totality. Protected conditional admission now admits compatible
computed mutations and BOOLEAN conditions when both totality and
equal alternative cost are established. The ordinary evaluator
and existing publication machinery are reused. No unselected
alternative is executed and no destination promotion is introduced.

Proof nesting is limited to 64 levels. Reference classification
assumes valid typed immutable representations and stable lexical
bindings. All references use full-domain bounds even when public,
so mutations within a passage cannot invalidate a narrower
payload-derived bound.

This is an additive capability increment, not enforcement of all
ordinary expression resource consequences. Existing ordinary
arithmetic is preserved pending a sound range and consequence
contract; magnitude-dependent ordinary failures remain open.
Protected logical accounting from the predecessor and this proof
candidate require consolidated native and independent qualification.

## H.3.3c consolidated native evidence

Candidate: 794ac5f3c01bfa8be68d5b47c0b6c7da06b66c89
Tree: 7ab63c1216c321dbac9c8b984d77e82f3497b131
Evidence: SIC-H33C-CONSOLIDATED.MpnQSw.txt
SHA256: 82332663d7bf290ec9970e17e2d91b8af8ce578f8b9aa2bab0052bad046bfb00

Creator reported exit zero on Go 1.26.4 android/arm64.
Both new computational campaigns and integrated governance
passed twenty repetitions. Full regression and vet passed.
Two test files require formatting normalization before adoption.
Ordinary protected arithmetic resource failures remain open.

## H.3.3d.1 potential effect-set candidate

Protected conditional admission now constructs a source-ordered
union of potential mutation destinations keyed by storage identity
and binding name. All existing type, authority, totality and equal
cost checks precede publication. The entire union is revalidated
before protection promotion, and the existing storage primitive
publishes unchanged retained payloads with protection metadata.

Promotion occurs before condition evaluation and is independent
of selection. Untaken alternatives are not executed. Public
response-eligible bindings and public bindings with active
temporary predecessor ledgers are excluded pending reconciliation.
Existing protected temporary bindings retain previous behavior.

The prior public-destination rejection fixture is intentionally
narrowed to response-eligible destinations. New fixtures exercise
promotion of both alternative destinations, exact untaken payload
identity, lexical shadowing, deduplication, rejection before
promotion, stale-plan rejection and canonical source execution.

The plan assumes the existing single computational writer.
Promotion is not a cross-environment transaction; concurrent
observation, cancellation atomicity, restoration and external
effects require further governance. No comprehensive
noninterference or ordinary expression resource closure is claimed.
Native qualification of this candidate is pending.

## H.3.3d.2 lifetime-aware effect promotion candidate

Existing public temporary destinations may participate in admitted
protected mutation passages. Promotion does not alter the predecessor
ledger. Restoration reinstates the exact earlier payload and metadata;
surviving derived values retain ordinary explicit-flow protection.

Nested scopes restore their independent predecessors. Existing
protected predecessors remain protected. Temporary creation inside
protected alternatives remains unsupported, as do lifetime entry/exit,
recovery, invocation and external effects. Public response-eligible
destinations remain excluded.

The contract assumes correctly classified predecessors, stable lexical
ownership, and lifetime boundaries independent of protected data.
This is not general declassification, rollback or a concurrent
observation transaction. Native qualification remains pending.

Repository continuity: preserve Monday's branch and contributions.
A contributor-neutral authoritative development branch is proposed
for explicit adoption, not created or authorized by this increment.

## H.3.3e.1 historical control admission candidate

Historical IF and WHILE share evalBoolExpr. After existing token
normalization, potential protected identifier references are rejected
before evaluation using coherent common binding snapshots. A second
check rejects a tainted evaluated result. This initial token scan is
conservative, including identifiers in invocation syntax; string
literals are not binding references. It does not inspect payloads.

The legacy eager logical evaluation and public coercion rules are
unchanged. Historical protected control is rejected rather than
given the canonical effect-plan subset prematurely. Invocation
effects, transitive dependencies, expression resource failures,
and other historical publication boundaries remain outstanding.

Candidate tests cover bare, SIGIL and dollar references, arithmetic,
HANDS, IF, WHILE and public conditions. Native qualification pending.
Creator directs coherent grammatical and semantic convergence;
see DECISION_REGISTER.md.

## H.3.3e.2 historical return disposition candidate

The common execution outcome now records redacted publication
provenance independently of its textual representation. Historical
SEND BACK (retained and general expressions) and THUS WE ANSWER
construct the same redacted outcome; the latter retains its textual
adapter. No original protected payload is transferred by these
outcomes. Typed consumption cannot admit a redacted publication.

Historical direct initializer and expression consumers retain
their existing public redaction-text compatibility, including
composition. Provenance is not yet propagated beyond these textual
or storage adapters. Canonical BESTOW retains its existing protected
delivery rejection; no new protected-return authority is introduced.

Tests distinguish literal redaction text from actual redacted
publication, exercise both return forms and invocation outcomes,
and preserve historical initializer behavior. Native qualification
pending. Transitive invocation effects and ordinary resource
consequences remain separate outstanding obligations.

## H.3.4a/b qualification and N1 corrective candidate

Native H.3.4a: 9dd1d7f6fddd2d9bc99a38370ba385582bd00638,
tree 3844be599d0796e60d63d9d8dc33707706baa87c.
SIC-H34A-INTEGRATED.BF6vZm.txt SHA256
937701f066467bb25c6b58f938e2a28a1aef267529848564aa0ab646b9e7c1a0.
Creator reports exit zero, full regression and vet passed.

Independent H34 qualification: Claude reports build, vet, full
regression and race pass on Linux Go 1.24.7 with a reverted local
go.mod adjustment. Fourteen previous probes remain closed;
historical control findings closed; budget, promotion and lifetime
differential probes passed. Host-timed cancellation was reviewed
by inspection, not independently executed. Adoption recommended
with N1 correction. N2 magnitude and TEXT ceiling channels reproduced,
N3 conservative subset and N4 eager/short-circuit divergence remain
documented development obligations.

N1 corrective candidate applies common historical dependency
inspection before expression evaluation under both legacy policies.
It conservatively rejects division/remainder in token ranges that
contain a protected binding reference, including protected numerators.
This intentionally does not claim precise divisor analysis, transitive
invocation analysis, or closure of other resource consequences.
Public arithmetic and protected addition remain supported.
Native qualification and adoption pending.
