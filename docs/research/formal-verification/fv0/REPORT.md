# FV.0 — Comparative formal verification architecture and SIC design study

**Disposition: design study complete. No mechanized SIC theorem, new
checker, runtime integration, native backend, grammar change or adoption.**
The approved canonical semantics retain authority. Runic represents SIC's
computational meaning, and neither a proof language nor a target language
replaces SIC's linguistic identity.

Reviewed 2026-12-27 UTC. Maintained SIC
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`; research
`53ad8c6da465849d6908f65bc61ec2f9c1a097a0`. Official Anthropic Rattle
initial release `3237c1496bb7566637d2bacf51c67d8c984d4e56`.
This is a source/literature study. No external build, theorem replay,
hardware qualification or benchmark was performed. The document was
reconstructed after the build workspace was replaced, using the preserved
review findings and source pins. It does not claim byte identity with
the first draft.

## Executive conclusion

Rattle is genuinely relevant, but its formal MIR-to-executable refinement
story and SIC's implementation-level source admission and governed
execution assurance are not interchangeable or comparable overall
rankings. Rattle's verified backend does not make its source frontend or
shipped compiler executable verified. SIC's same-code regeneration,
separate fidelity and structure checking, checked range facts and
adversarial campaigns do not by themselves constitute a machine-checked
compiler correctness theorem.

Prioritize an independent small source semantics and sound certificate
checker theorem, then prove Runic transformation/actual execution
correspondence. Preserve logical charge, cancellation, refusal, commit,
ownership, source identity and diagnostic semantics through every layer.
Only then carry that relation through arithmetic specialization and a
native target. Intent and real-world requirement correctness remain
separate human/domain validation questions.

## FV.0a — Rattle and AnTT, actual release and trusted computing base

The official [initial release commit](https://github.com/anthropics/rattle/commit/3237c1496bb7566637d2bacf51c67d8c984d4e56)
and [commit API](https://api.github.com/repos/anthropics/rattle/commits/3237c1496bb7566637d2bacf51c67d8c984d4e56)
established that repository HEAD/main at review matched the above root
commit, authored and committed December 17, 2026 at 18:59:25 UTC, titled
Initial release, with no parents. No separate Anthropic newsroom
announcement was located; the official repository is the verified source
for release date, not development history or priority. The [README](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/README.md)
and [license](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/LICENSE)
identify an Apache 2.0 research preview (third-party exceptions noted),
unmaintained and unaudited, not suitable for production or hostile-code
verification. The authors report an expression compiler, verified
decompression and ray tracing, translated mathematics, and executable
processor models; no result reproduced here. Preliminary speed results
and aspirational compilation goals are not head-to-head SIC measurements.

### Architectural layers

1. Rust-like source functions have mathematical pre/postconditions in
   AnTT. They lower to formal MIR; contracts become proof obligations
   over that MIR. The proof generator and borrow checker propose results
   that undergo checking. Unsafe constructs can be verified against
   applicable obligations. The source-to-MIR frontend and interpretation
   of source contracts remain trusted. The frontend's own memory-safety
   proof (apart from calls to AnTT) does not prove translation correctness.
   Upstream explicitly documents silent frontend miscompilations.
2. The backend theorem `IsCompiledFrom` relates no-fault MIR to
   executable code under the x86-64/Linux semantics, preserving
   corresponding fair runs, program system-call order and termination/
   safety subject to exceptions and modeled environment. This is a
   mechanized refinement result, not testing of some selected programs.
   Verify the actual theorem statement and hypotheses before claiming
   guarantees.
3. The actual compiler executable remains another trust boundary:
   staged bootstrap starts via AnTT and Rust tooling, and successive O3
   outputs match bytes. That is valuable reproduction evidence, not
   proof of the distributed binary. The binary links AnTT and musl and
   bootstrap builds it without proof checking. Some programs' proofs can
   be rechecked with AnTT and the simpler bootstrap backend.
4. Processor and OS semantics themselves are models. Formal x86 models
   in Lean and AnTT have tested, not formally established, agreement
   with real hardware; equivalence between model implementations is
   assumed. The model is one-sided and acknowledges rare missed
   behaviors/unmodeled assumptions; target deployment is x86-64 Linux,
   not verified Android ARM64. Processor feature, OS, scheduling,
   resources, immutable executable, no debugger, signal, device-file
   and other premises are not automatically checked at runtime.

Sources: [language](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/README.md);
[backend theorem](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/compiler/backend/refinement/README.md);
[bootstrap](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/bootstrap/README.md);
[processor model](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/x86-model/README.md);
[x86 claim](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/x86-model/x86/docs/CLAIM.md);
[Linux process claim](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/x86-model/x86-user/docs/CLAIM.md).

| Boundary | Stated Rattle scope | Required SIC investigation |
|---|---|---|
| Source meaning | Frontend and source-contract interpretation trusted | Establish exact byte-to-AST/WORK source relation; distinguish AST versus source proof |
| Proof | Kernel-checkable MIR contract terms | Independently reviewed statement, actual records, exact identity and artifact correspondence |
| Backend | No-foreign-code, no-fault MIR, modeled fair target runs | Preserve ordered logical charges, polls, failures, commitments and exact fallback |
| Foreign code | Contract axioms, no linked executable theorem in such case | Start without FFI/effects; later prove or explicitly assume linked contracts and binding |
| Resources | Stack failure may abort at calls; other memory/thread limits allowed | Specific SIC logical limits, not arbitrary refusal; physical limits separate |
| Environment | Modeled signals, system calls, scheduling, resource assumptions | Cancellation event model and host capture, no invented wall-clock guarantee |
| TCB | Models/statements, contracts, frontend, proof checker, driver, build, bootstrap, caches and compiler executable | Explicit trust ledger, immutable reviewed claims, independent checker/implementation and target correspondence |

An immediate resource abort can satisfy the backend theorem where that
theorem permits exhaustion; this does not prove that SIC reports the
specified budget refusal at the specified checkpoint. Rattle's [threat model](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/docs/THREAT_MODEL.md)
and [details](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/docs/THREAT_MODEL_DETAILS.md)
declare stale-cache bugs, custom axiom/elaboration ambiguity, file edits
during verification, misleading contracts, unlinked libraries,
unverified/foreign code and known frontend bugs. Proofs are only as
relevant as the precise statement and artifact; checking a stale or
different program is not a proof of what the human reviewed. Model
refinement says nothing about side-channel timing, wall-clock
performance or actual physical file/network consequences beyond the
modeled events.

### AnTT

AnTT implements predicative Cartesian cubical dependent type theory,
indexed/higher inductive types and computational univalence. It aims to
scale agent-produced proofs through predictable elaboration, controlled
unfolding and parallel cached checking. Ordinary `antt check` trusts
the fast kernel, term serialization, cache, enabled native extensions,
dependencies, Rust tooling and source-statement elaboration. A fresh
cache and slower `antt-core` rechecker can inspect the exact elaborated
type and transitive dependencies. The reported slow-kernel correctness
result via Charon/Aeneas and Lean covers an axiom-free, complete accepted
model of the translated rules under specified assumptions, not all
theory rules, outer process, live sessions, fast kernel or executable
checker stack. The proof itself was not published, so not independently
replayable here. It is a useful research comparison, not an established
production trust anchor. Sources: [AnTT README](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/README.md),
[overview](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/docs/overview.md),
[precise slow-kernel theorem/limits](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/antt/docs/kernel/proved.md).

## FV.0b — SIC and Runic, bounded current assurance

The [maintained preview](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/docs/RUNIC_PREVIEW.md)
and [Integration I disposition](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/tools/integration-i/FINAL_DISPOSITION.md)
define the actual public experimental subset. Canonical execution remains
default. Named unsealed, non-contextual INTEGER WORKs of a whole checked
canonical manuscript can be explicitly invoked with plain signed decimal
INTEGER inputs; ordinary bindings/mutation, exact add/subtract/multiply/
negation, six comparisons, branches, REPEAT WHILE, BESTOW. Limits are 512
slots, 4096 records, existing step/depth limits and 65,536-bit absolute
magnitude. Unsupported division, remainder, effects, contextual/protected/
ephemeral bindings, nested invocation, parallelism and external
interactions are rejected before effects. It is not arbitrary SIC execution.

The broad [design contract](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/docs/language-design/SEMANTIC_CONTRACT.md)
is preliminary, and [C1 validation](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/canonical/SEMANTIC_CONTRACT.md)
distinguishes CHECK and mutable AST from execution authority. Neither
candidate grammatical refinements nor proposed semantics may silently
replace approved actual behavior. Resolve competing claims through
independent review.

Maintained private admission lower/encode/checks actual submitted stream,
copies it, decodes independently of encoder tables, separately checks
exact regenerated source, source AST correspondence and structural/cycle
properties. It retains 16-byte records and spans/constants. The opaque
invocation API uses the admitted private actual records, fresh invocation
state and existing canonical helpers. [Entry point](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview.go),
[lower/regen](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview_lowering.go),
[codec](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview_codec.go),
[fidelity](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview_fidelity.go),
[structure](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview_structural.go),
[evaluator](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/runic_preview_evaluator.go).

Exact regeneration repeats the same underlying CHECK/lowering
implementation; it can detect stale or altered plans but not correlated
mistakes. Separate fidelity/structural checking reduces that risk; neither
their soundness nor evaluator correctness relative to independently defined
source semantics is yet mechanically proved. Go checker, helpers,
ownership/race premises, compiler/runtime and host still trusted. The
internal submitted-slice snapshot excludes concurrent caller mutation
during snapshot; proof must distinguish ownership premise versus verified
invariant.

Research [R.4c.4](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/5f8ac0350dc000e0e49c982abc4118a8469951d2/tools/benchmarks/runic/r4c4/REPORT.md)
checked explicit operand slots and conditional facts against actual
tagged streams, with a once-per-invocation exact guard and out-of-domain
fallback. [R.4c.5](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/a9d299cd33fa050d9916a9ea5e04ec93299c4175/tools/benchmarks/runic/r4c5/REPORT.md)
changed admission production, [R.4c.6](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/50216e56a589b23ef85a651471781a3d512737cf/tools/benchmarks/runic/r4c6/REPORT.md)
introduced shared immutable 8-byte stream with exact fallback and
specialized interpretations. They are separate research candidates;
neither tested correctness nor runtime fact checker amounts to universal
kernel-checked soundness. Physical ARM64 execution replication is valuable,
not an ISA proof or Android race proof. No comparable overall performance
or maturity ranking with Rattle follows.

| Feature | Rattle | SIC/Runic current |
|---|---|---|
| Source design | Rust-like plus explicit formal contracts | Deliberate readable grammar and governance; comparative human accessibility untested |
| Source fidelity | Source-to-MIR trusted | Independent actual-record checks and exact source regeneration; implementation-level not formal theorem |
| Mathematics | General-purpose proof logic over MIR | Selected range facts and conditional specialization checker |
| Target correctness | Formal executable refinement under modeled premises | Go-hosted bounded evaluator empirical trace/diagnostic qualification |
| Numerical model | Typed MIR and contracts | Exact bounded adaptive INTEGER, fixed width only under verified premises |
| Resource semantics | Contract and modeled environmental/abort premises | Ordered logical charge, lifetime/refusal, mutation and capture preserved in supported subset |
| Target | x86-64 Linux | Linux AMD64 and physical Android ARM64 experimental Go execution |
| Status | Unmaintained unaudited research | Maintained canonical plus opt-in bounded developer preview and isolated experiments |

**Intent is distinct from arithmetic correctness.** Actual
[FirstLight](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/conformance/canonical/valid/FirstLight.sic)
calculates capacity less demand in Calibrate, then MAIN evaluates a
10-unit reserve. Direct named invocation Calibrate(120,115) yields 5;
the analogous MAIN reserve policy would refuse. Public preview explicitly
does not execute MAIN or inherit its authority. A proof of subtraction
cannot authorize the external demand. Even proving the stated reserve
policy cannot establish that ten is physically adequate; validate that
requirement separately. Linguistic readability and human correctness
need separate comprehension research.

## FV.0c — Formalize independent source meaning

Define an internal mathematical semantics for the currently accepted bounded
subset, not new public grammar or a changed interpreter. Start from
checked typed AST, with later explicit parse/byte-level proof. Distinguish
claims relative to trusted AST, parser-checker correspondence, complete
manuscript CHECK, and verified serialized source.

State should include:

- Source unit spans/byte offsets/lines/columns, exact WORK identity and
  declared types; lexical declaration identity plus live incarnation;
  fresh scope and temporary ownership distinct from physical slots.
- Parameters and exact mathematical Int values
  (Z_{cap} = \{z : |z| < 2^{65536}\}). Signed int64 versus owned immutable
  wide integer is a representation choice. Every arithmetic operation
  checks its **result** against the ceiling; optimization cannot hide an
  oversized intermediate even if a later value would fit. Exact parsing,
  promotions/demotions and error classes retain meaning. See
  [INTEGER](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/integer.go).
- Control position, logical resource charges consumed and remaining,
  invocation depth, externally supplied lifetime/cancellation observation
  sequence, committed state, publication restrictions, diagnostic
  code/cause/span, terminal outcome and caller restoration.
- Trace: admission outcome, invocation entry/restoration, attempted and
  successful logical charge at provenance, lifetime observation/cancel
  refusal, expression evaluation, binding/read-before/commit/scope clear,
  mutation begin/authorized commit, result publication/return and final
  capture. Distinguish internal stutters from semantic events, rather than
  confuse physical instructions or elapsed time with logical charges.
  Actual [accounting](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/canonical_accounting.go)
  checks lifetime before remaining budget. Existing mutations evaluate
  expression and check lifetime before assigning; prior committed state
  stays on refusal before commit, while later cancellation doesn't imply
  a rollback. A return's eventual host capture is separate from WORK
  return. See [lifetime](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/execution_lifetime.go)
  and [canonical invocation](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/e8c118f2e8ffba2c1f664214bd94b00d08883cb2/compiler/canonical_bridge.go).
- Cancellation modeled as monotone external responses keyed to logical
  checkpoint occurrences, including loop iterations. Prove equivalence
  at matched observation schedules, not equality of physical wall clock
  for two implementations with different execution speed. Live async
  host testing remains separate; no elapsed-time responsiveness theorem.
- Finite budget plus progressing primitive operations and charged
  loops. Explicitly rule out uncharged silent infinite target stutter;
  false terminating loop guard and entry charge remain required. Target
  cannot arbitrarily abort/refuse and still claim fidelity; physical
  failures outside language contract remain explicitly modeled premises.
- Deterministic semantic execution given fixed inputs/observation sequence.
  Later environmental nondeterminism, external actions and parallelism
  need separate allowed-trace relations and no invented ordering/rollback
  assumptions. Unsupported forms cannot acquire proof authorization.

The fixed source model and theorem statement are reviewed by semantic
authority independently of implementation and proof generation. Resolve
contradictions through review, not by choosing whatever definition the
optimized interpreter happens to satisfy.

## FV.0d — Proposed checkable transformation proofs

The following are statement designs, **not implemented proofs**. Let S be
formal source/checked-AST execution; N ordinary admitted Runic semantics;
E specialized/shared-slot semantics. The observation relation includes
ordered logical obligations, exact result/last committed state,
cancellation/resource/failure codes and source span identity.

1. Parse/admission soundness:
   `ParseCheckOK(source,file,ast) -> ParsedMeaning(source,file,ast) ∧ WellTyped(ast)`.
   Claims before proving this step must be labeled checked-AST relative.
   Bind whole manuscript admission and selected WORK, not just useful
   subexpression.
2. Independent actual-record validation:
   `Admit(source,file,work,ownedActualRecords,cert)=accept ->
   SourceRelation(ast,ownedActualRecords) ∧ StructuralSafety(records)`.
   Independently specified acceptance function with checker-soundness
   theorem. Exact regeneration may remain a check; the theorem must apply
   to the actual immutable stream consumed, not a detached originating
   plan, normalized view that hides altered metadata, or proof supplied
   about some different stream.
3. Trace-preserving simulation: from related initialized states and
   identical logical cancellation schedule, each required observable source
   transition corresponds to matching target events and related successor
   states, possibly with silent physical steps; finish/return/refusal and
   final committed state match. Prove all induction cases, binding-lifetime
   joins and cycles, and well-founded stutter/progress obligation.
   `Admit ∧ HostPremises -> observations(N)=observations(S)`.
   Later concurrent/nondeterministic effects may require one-sided
   refinement of allowed traces with explicit progress/no-extra-refusal.
4. Conditional facts:
   `CheckedFacts(actual,Φ,domain)->ValidInvariants(Φ,domain)`.
   Prove interval premises at entry and every actual original edge,
   branch join, loop backedge, mutation and fresh declaration incarnation.
   For every specialized arithmetic tag both operands and mathematical
   result fit signed int64. Prove tag-to-original operation and precise
   operands/destination, not just source expression identity. When guard
   on typed immutable invocation args passes, specialized execution
   matches N. When false/unknown, exact fallback matches N unrestricted
   within SIC's numerical ceiling. Guard has no semantic effects.
   **Both lemmas required.** Neither predicted economic benefit nor
   initial parameter width independently authorizes an eliminated
   arithmetic check.
5. Immutable ownership and reuse: prove all accepted records and proof
   premises are inseparable from the invocation authority; private
   storage, no caller-writable wide values, fresh invocation state,
   generation/invalidation and exact source/WORK/domain identity;
   invalidated or stale certificates cannot confer execution authority.
   Preserve committed state/scope restoration as actually specified, not
   arbitrary external rollback.

Candidate internal certificate schema: semantics and checker version;
exact source and file identity (if hash used, explicit authenticated bytes
and collision-resistance premise), original WORK/signature, actual
private record encoding and constants, scope/operand/edge/PC identities,
provenance and logical obligations, admissible bound and guard identity,
proof statement digest and transitive axiom inventory, target/ABI/model
identity and actual executable bytes for later native work. This is a
design, not a new stable code serialization.

**Model-to-implementation gap:** proving a checker or evaluator in a
separately written mathematical model does not prove the Go
implementation computes that function. Require independent soundness
of the actual implementation or a verified executable checker with a
formal interface to actual admitted bytes. During early model work,
differential conformance is an empirical link only. A source theorem,
proof of an abstract interpreter, verified emitted instruction sequence,
and actual loaded artifact theorem are distinct claims. Do not turn
testing or a theorem about a different model into proof of current Go
binaries.

Proof search/checking may fail, refuse or time out. Sound incomplete
validation is appropriate; arbitrary program equivalence is not a
decidable general oracle. Never treat proof failure as authority to use
fast storage/width or relax a required poll. R.4d economic selection
and prediction remains a separate untrusted advisory lane. No input
restriction or silent post-effect fallback may be introduced.

## FV.0e — Evaluate proof systems and prior art

| System | Relevant strength | Boundary for SIC |
|---|---|---|
| Lean 4.37.0 | Kernel-checked terms, mature mathematical Int/inductive semantics, independently inspectable statements and external checkers | Tactics/meta-code can mislead; inspect exact definitions, transitive axioms/imports. Native evaluation enlarges trust; doesn't automatically prove Go or actual artifacts |
| AnTT | Predictable dependent proof language, checking and cache design, comparative Rattle integration | New unaudited/unmaintained research preview, known cache/axiom issues, unpublished slow-kernel proof, x86-Linux tested toolchain; avoid first mandatory dependency |
| CompCert 3.18 | Composed semantic-preserving pass simulations, defined source and target relation | Proof from specified CompCert C AST to Asm AST, verified parser but remaining preprocessing/elaboration and assembler/linker boundaries; distinct C overflow/undefined behavior semantics |
| CakeML/HOL4 | Functional source semantics, verified parser/type inference, proof-producing synthesis and compiler bootstrap | Need independent SIC translation and preservation of exact governed observations; FFI/host assumptions remain |
| Alive2/ARM-TV | Independent translation validation, counterexamples and explicit LLVM/AArch64 ABI assumptions | Bounded IR validation can miss errors beyond explored loops, SMT/model encoding trusted; doesn't establish SIC source/effect/actual artifact obligations |

Primary literature: [Lean 4.37.0 validating proofs](https://lean-lang.org/doc/reference/4.37.0/ValidatingProofs/),
[external kernels](https://lean-lang.org/doc/reference/4.37.0/External-Kernels/),
[release notes](https://lean-lang.org/doc/reference/latest/releases/v4.37.0/);
[CompCert manual chapter 1](https://compcert.org/man/manual001.html),
[compiler theorem](https://compcert.org/doc/html/compcert.driver.Compiler.html);
[CakeML project](https://cakeml.org/index.html);
[Alive2 authors' PLDI 2021 paper](https://web.ist.utl.pt/nuno.lopes/pubs/alive2-pldi21.pdf);
[ARM-TV authors' 2025 publication](https://web.ist.utl.pt/nuno.lopes/pubs.php?id=armtv-oopsla25).
See source ledger for reviewed versions and refs. These are established
architectural methods; no claim SIC invented them.

**Recommendation:** evaluate Lean 4.37.0 in a disposable bounded
formalization experiment. Pin and audit dependencies; keep proof syntax
outside SIC grammar. Proof statements and evidence checked separately.
Review transitive axioms, prohibit holes, `sorryAx`, unreviewed arbitrary
axioms/unsafe checking and native-trusted proof shortcuts. Versioned Lean
manual identifies `decide +native` and native-evaluation-backed tactics
as extra trust; use kernel-checkable mathematics where possible.
Fresh independent proof check and external kernel/comparator where
supported; no blind trust in AI-generated proof text. Isolate untrusted
metaprograms from trusted repos/credentials; restrict resources and
dependencies; recheck exported terms in a separate fresh environment.
Kernel validity still does not determine that theorem statement means the
intended obligation. Record TCB/assumptions and exact artifact identity.
Mobile SIC execution need not carry research proof tooling; no dependency
introduced by FV.0.

## FV.0f — Verified native lowering design

Begin with formal abstract machine/bitvector witness, then one independent
target and minimal direct operation. Investigate two routes separately:
verified small emitter or untrusted emitter plus proof-producing/
independently sound validator. Prove actual emitted instruction decoding,
original logical PC/event mapping, branch targets, sign/width behavior,
register/stack storage and aliases, calling convention and relocation.
An IR proof or source code proof of an otherwise unverified emitter is
not proof of executable bytes. Validate actual final code and dependencies
as loaded, ownership/immutability and runtime dispatch. Include guard,
fallback operations and exact helper semantics in the target relation;
required poll, charge, mutation and capture checkpoints may not disappear.
A helper or foreign runtime without a theorem remains in TCB.

Rattle's own [expression compiler](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/rattle/examples/exprc/README.md)
relates an interpreter specification to output of generated bytes under
a model via contracts, including separately written AnTT twins and
proofs connecting them. Its [Lean x86 demo](https://github.com/anthropics/rattle/blob/3237c1496bb7566637d2bacf51c67d8c984d4e56/x86-model/x86-demo/README.md)
assumes valid launch and successful writes; trusted CLI parser and
Lean compilation are separate. Word arithmetic is not SIC exact adaptive
INTEGER. A SIC-to-Rattle MIR, CompCert C or CakeML route inherits no
guarantee without an independently established source-to-target
relationship satisfying all theorem hypotheses. LLVM IR wrapping/poison
or C undefined overflow cannot replace SIC semantics.

A small x86-64 Linux exploration could learn from Rattle's available
models; AArch64 needs separate ISA/ABI/OS semantics. ARM-TV demonstrates
established AArch64 backend validation research, not a qualified SIC
native target. Actual hardware tests useful to investigate model
conformance but not replace proof/model premises. Host allocation and
hardware failures, scheduler assumptions, live cancellation and system
effects remain explicit trust boundaries. Do not claim wall-clock,
memory-space, side-channel or real-world physical guarantees beyond
proved statements.

## FV.0g — Proposed independently authorized roadmap

| Stage | Witness | Acceptance and rejection |
|---|---|---|
| FV.1a | Existing Calibrate typed AST, literal/ref, exact neg/add/sub/mul, return, logical trace | Independently reviewed rule definitions and prefix outcomes; formally defined AST scope only; no grammar/implementation change at design gate |
| FV.1b | Checked-AST relation to exact source bytes, grammar/spans, signature; whole CHECK extension | Review exact statement and invalid/unsupported refusal; prove actual parser/checker correspondence or explicit trusted boundary |
| FV.2 | Sound abstract ordinary numeric and explicit-slot validator/evaluator for tiny witness | Kernel-checked source relation, actual record field/identity checks, structural soundness and trace simulation; distinguish model versus Go implementation correspondence |
| FV.3 | Proof-authorized conditional exact word arithmetic, then mutations/loops | Entry/backedge invariant, guard, both specialized and generic fallback, exact overflow and resource/cancel traces. Reject missing guard, stale identity and wrong mapping |
| FV.4 | Actual small native artifact on one target | Decode actual bytes/ABI/load identity, preserve trace/committed state, independent formal recheck and physical tests under explicit model premises |
| FV.5 | Extend source coverage, effects, context, authority, concurrency, targets | Separate formal relations and proof/host assumptions, no change to grammar, fidelity or existing runtime behavior; independent adoption gate |

**First witness:** use actual source FirstLight Calibrate, whose body
returns capacity minus demand. It accepts two typed Zcap values in the
named WORK. On a noncancelled admitted run the result is exact subtraction
if in Zcap, otherwise the source arithmetic ceiling refusal. The formal
trace includes invocation charge, instruction and expression charges,
history/publication and root lifetime polls, exact arithmetic and return,
with final host capture; reconcile exact wrapper events with canonical
source rather than inventing shortened trace. Formally prove that if both
immutable typed inputs lie in [-1000,1000], their difference is
[-2000,2000] and safe signed machine arithmetic yields the exact
mathematical result. Outside this premise the original exact path remains
valid. Domain not public grammar or restriction on previously valid inputs.
Use checked AST first and separate exact original source proof; do not
represent named WORK result as MAIN's reserve authorization.

Adversarial / failure obligations:

| Witness | Desired proof or qualification effect |
|---|---|
| Edit source same WORK/file, wrong span/operand/PC, stale certificate/cache | Independently reject before effects; no same-name stale authorization |
| Missing/extra charge or poll, simultaneous exhausted budget and cancellation | Preserve exact diagnostic and prefix events, canonical lifetime precedence |
| Cancel between evaluated expression and mutation commit; cancel after commit | No unauthorized assignment before commit; do not retroactively erase committed state after commit |
| INT64_MAX - (-1), NEG(INT64_MIN), multiply signed endpoints | Exact promotion, no signed wrapping or undefined behavior |
| Omit guard or map tag to wrong exact fallback | Detect negative; outside guard returns generic exact outcome |
| (2^65536 - 1) + 1, wide intermediate overflow before later demotion | Ceiling refusal at original arithmetic event; no fusion to hide error |
| Scope reuse and aliased/stale live temporary | Preserve lexical identities, invalidate at lifetime boundary; private value ownership |
| Invalid decimal, unsupported signature/main/FFI, valid unproved domain | Correct invalid/unsupported refusal at admission; valid uncertain domain uses original exact path |
| Forged axiom, unresolved hole, incorrect theorem/guard/actual bytes, timeout | Fail proof qualification, no faster route by default |
| Arbitrary target refusal or infinite uncharged loop | Not a faithful implementation; proof of progress or reject |
| Direct Calibrate returns 5; proposed external demand violates reserve in MAIN | Return correctness is not authorization; human policy validation separate |

Extend progressively to branch/loop with false-guard charge, fresh
local identity, nested scopes and mutation checkpoint after minimal
witness proof. Differential canonical/ref tests, negative controls,
concurrency/lifetime qualification, actual artifact and source hashes,
reproducible freshness and independently machine-checked theorem +
axiom/statement audit are complementary. No amount of test/benchmark
success replaces the theorem; no theorem proves implementation facts
outside its scope, and no model proves it adequately represents the
real world. Automatic economics must abstain independently of
mathematical authorization.

The long-term chain is human policy validation -> SIC source meaning
-> independently verified representation -> justified transformations
-> actual native artifact and environment -> governed consequence.
Each relation's trust and unresolved obligations stay visible.
SIC's intent-native grammar need not resemble Rust-like Rattle or any
proof language to gain those formal guarantees.

## Next research decision

Accept FV.0 as design and comparative source review. Recommend FV.1a
small independent typed AST semantics and FV.1b source-byte correspondence
investigation before mechanizing further Runic passes, with Lean 4.37.0
as first research candidate only. Preserve Rattle's achievements and
limits, current SIC qualification and language-first authority.
No new proof-system installation, implementation, native generation,
external outreach, adoption or main change occurred.
