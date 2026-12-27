# COV.2a — independently checked named WORK call descriptors (research only)

**Disposition: bounded representation and canonical witness qualified; NO Runic
call execution authorized or implemented.** The only added Go files are test
files installed in a disposable scratch copy of maintained Integration II main:
`30230221b2756b8c6f06f5acd48bf062596802d5`,
tree `2f9f266fabee4aeafc204e3889376724c6423269`. All 544 tracked baseline
files were authenticated individually by Git blob SHA-1; exactly two test-only
files were added. No maintained source changes, public grammar changes,
production API, branch/release modifications, COV.1 combination, timings, or
native Android qualification.

## Scope and actual source semantics

The actual `canonical.Check` accepts named typed WORKs, collects signatures
before checking bodies, and checks every source WORK even if not selected.
Existing invocation grammar accepts a literal or an explicit SIGIL reference
as an argument, NOT arbitrary expressions within the argument clause. This
narrows the earlier design suggestion. Arguments evaluate left-to-right inside
the caller, and capture is a fresh lexical declaration. Capturing and
discarding a mandatory INTEGER result both obey the existing invocation
and return obligations. COV.2a admits only ordinary unprotected INTEGER
parameters/results, public INTEGER stored locals, arithmetic +,-,*, negation,
integer comparisons, ordinary establishment, mutation, return, conditional,
iteration and named invocation in an acyclic transitive closure. All source
instructions, including those after early BESTOW and untaken branches, are
visited for admission. A canonical-valid unselected unsupported WORK does
not expand the selected closure. Div/rem are excluded: COV.1 remains separate.

The source-checked semantic schedule is the pinned maintained
`canonical_bridge.go` invocation at `instruction(Invocation)` and
`invokeWithContext`, with `canonical_accounting.go`, `canonical_consequence_admission.go`,
`observation_scope.go`, `observation_publication.go`, `canonical_invocation_frame.go`,
`computed_mutation.go` and lifetime helpers. These establish:
1. charge instruction (cancellation before budget); then duplicate-capture
   precheck, then independently rooted arguments in actual order;
2. charge callee entry at call site before checking active depth (128),
   new frame, explicit parameter binding and mandatory return check;
3. complete owned WORK with restoration, decrement active depth even on abort;
4. uncharged lifetime check at caller call site then optional result capture;
   failure cannot reach capture or the later caller continuation.
The ordinary callee frame has no caller parent; retained immutable integer
values can be copied into independent binding storage. A successful
`BESTOW` checks historical publication on instruction span, evaluates the root
and checks value publication; host return has a final lifetime check.
Mutation has a separate lifetime check before storing the result.
No claims about contextual authority, protection, EPHEMERAL, effects, external
observation or stronger confidentiality are made.

## Descriptor and independent verification

`overlay/cov2_representation_test.go.in` contains a TEST-ONLY private Go
value representation, not serialized RuneCode or an executable numeric stream.
The supplier does a checked-source closure queue; each per-WORK preorder
record retains exact declaration-ordinal identity, source location, typed
expression kind/operator/literal, lexical reference/binding declaration
path and instruction/branch path. The call site table independently
enumerates each original call record index, actual caller and target work
ordinal/name/span, source call span, exact signature arity, ordered argument
root indices in the table, optional fresh capture/binding identity and
explicit obligation phase sequence. A declaration path is scoped by its WORK's
source ordinal within source SHA-256; repeated dynamic activations have
distinct runtime storage under canonical semantics, not shared descriptor slots.
The descriptor index is NOT an executable PC.

Independent admission calls canonical.Check independently, then checks the
submitted header and representation bounds BEFORE copying arrays; caller
arrays are detached (strings are immutable Go values). It does not call
the supplier or rely on its projection. An independent linear matcher
consumes actual submitted records and sites against every syntactic AST
node, resolves lexical binding stacks (distinct from supplier environment
copies), checks domains, parameter identities, exact call target/arity/capture,
ordered arguments, phases, complete source spans and excess/omitted records.
The admitted graph repeats the exact reachable-set proof using only
source-matched edges, rejects missing or unreferenced members, and independently
eliminates indegrees to reject any cycle. The verifier does not authorize
arbitrary unchecked source or externally mutated caller memory. Identity
includes source bytes, file and selected case-sensitive WORK name. All control
branches, including dead source, are matched, not just dynamically visited ones.

Bounded research subset caps: 1 MiB submitted source AFTER whole-source CHECK
(the canonical checker has its own parser/source bounds), 128 WORKs, 4,096
aggregate structural descriptors, 512 binding declarations per WORK, 20,000
bytes in each descriptor text field and 2 MiB aggregate text. These are not
new language limits. Existing qualified per-work executable stream limits
(4,096 numeric records, 512 slots) remain unchanged. This is not a general
untrusted-wire decoder: allocated submitted Go objects remain caller-owned
until checked. Concurrent immutable input/read qualification is bounded; no
unsafe concurrent mutation or secrecy/timing guarantee. The validated test
value is not handed to a maintained executor.

## Qualification results (actual, Go 1.26.4 Linux AMD64)

| Gate | Result |
|---|---:|
| Generated distinct source graphs (seed 0..511) | 512 |
| Exact reached WORK declarations / static call sites | 1,528 / 1,276 |
| Source-matched preorder descriptors, generated group | 19,864 |
| Independent big.Int graph oracle vs actual canonical result | 512 / 512 |
| Altered actual argument-root indices rejected | 512 |
| Direct submitted record and header/site mutations rejected | 170 |
| Stale source + file, ownership detachment | PASS |
| Source/graph exclusions | 8 |
| Separate same-signature target, extra member, swapped argument order | PASS |
| Canonical-valid protected/temporary/sealed/fraction/contextual-alter exclusions | 5 |
| Handwritten call shapes (zero/two args, discard, repeated/branch captures, early return, wide) | 7 |
| Concurrent shared checked source/descriptor, separate caller invocations | 32 |
| Parent whole-call success path exact charge/poll count | 18 / 31 |
| Whole-call success-path cross-budget/cancellation prefixes | 660 |
| Actual caller-frame invocation cross-prefixes | 198 |
| Caller capture committed / never published | 4 / 194 |
| Callee numerical refusal cross-prefixes | 252 |
| Separate two-argument cross-prefixes | 312 |
| Total explicit oracle-vs-canonical prefix fingerprints | 1,422 |
| Real context cancellation handshakes | 8 |
| Runtime duplicate-capture precedence cases | 5 |
| Deliberately incorrect oracle schedules detected | 4 |
| WORK/slot/descriptor boundaries | 127/128/129, 511/512/513, 4095/4096/4097 PASS |
| Dynamic canonical depth charge, depth/budget/cancellation precedence, restore count | PASS |

The generator is explicit seeded DAG source construction and an independent
`math/big` mathematical recurrence from pre-source node definitions, NOT a
new Runic interpreter. The 512 SHA-256 source identities are distinct. Every
result came from actual canonical execution on a freshly checked named WORK.
Records contain exact source and descriptor digests, oracle and actual
fingerprints. Seed algorithm was fixed in test source before first execution;
this is not an externally timestamped preregistration. Raw generated rows:
`evidence/generated.jsonl.gz`.

The explicit trace oracle is a finite expected schedule of charge and
lifetime events at actual checked source coordinates, not arbitrary source
evaluation. It independently predicts all budget/cancellation outcomes,
status, diagnostic code/cause, exact failure span, steps/polls, active-call
restoration and returned value. The overflow witness uses 2^65536-3 as parent
input: initial +2 is in range and later callee *3 is not. A direct caller-frame
test invokes the actual maintained canonical instruction, checking the retained
caller local and capture binding on each prefix; it does not instrument a
separate executor or claim inaccessible callee-state snapshots. Parent(5)
gives local=7, Child(local)=21, result=28; caller local remains 7.
No failed prefix publishes capture. Real-context handshakes use a separate
goroutine to cancel a genuine context synchronously on a chosen Err poll;
these are not scheduler timing estimates. Four deliberately incorrect expected
schedules (omitted invocation charge, reordered arguments, omitted post-call
poll, incorrect entry span) are distinguished by observed canonical prefixes.
These are MODEL sensitivity controls, not deliberate new evaluator defects.
Raw rows: `evidence/prefixes.jsonl.gz`, `argument-prefixes.jsonl.gz`.

All historical ordinary Go tests and vet passed. Focused Linux race was
separately executed; see `evidence/race.txt`. Real public CLI canonical witness
prints 28; unchanged explicitly selected Runic preview refuses named calls
with nonzero exit and empty stdout, as expected. Prior intermediate log
records an exclusion fixture whose proposed sealed syntax and FRACTION
capture were invalid canonical source; these were corrected to canonical-valid
synthetic exclusions and requalified. All intermediate logs are preserved.
No timing or physical Android result is inferred.

## Disposition and next gate

Do not activate calls based on this artifact. It establishes source-checked
call descriptor identities and qualified canonical semantics, not independently
checked actual executable call records or a paired Runic execution trace.
Next separate Creator gate must design per-WORK numeric streams and
binding/fidelity/cycle/pending-call-state audit; verify actual instruction
indices, no jumps into/out of argument staging or past capture checks, exact
continuation, owned frame, argument, return, budget/cancellation and restoration
events; verify aggregate actual executable PC/storage limits. Only after that
may a disposable evaluator experiment use a verified graph through the existing
canonical wrapper rather than an unauthenticated dynamic target or implicit
fallback. Requalify full differential/ordered execution and mutation state
prefixes, actual malformed streams, sabotage controls, concurrency/race, H7 and
physical device. Recursive SCC/runtime depth, COV.1 combination, protected and
temporary bindings remain separately gated.
