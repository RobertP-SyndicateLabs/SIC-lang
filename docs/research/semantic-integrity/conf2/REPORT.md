# CONF.2 — independent protected INTEGER arithmetic eligibility prototype

**Proof-only research. No production activation, enforcement, grammar change
or execution policy change.** Maintained base
4d7748b59a3b36973155a69b9e769979c104ae1c (tree
081c3091acdfac0df599c51605bf41e133902e7b), following CONF.1 at research
0dfe2e4123dc6247e22204cd8a3d0d1ace7d7674. This packet copies one test-only
Go overlay into a fresh source archive. Existing maintained files untouched.

## Contract

The certificate interface takes source bytes, file identity, selected WORK
name and a supplied public generation identity only. It does not receive a
runtime frame, executor, value, provider, private payload, observation, or
payload-dependent range. The canonical CHECK adapter reparses the complete
source independently on each producer/checker call and accepts one selected
unsealed WORK with one BESTOW returning INTEGER and immutable INTEGER
parameters. Unselected WORKs are statically checked but not certified;
no caller or general call graph is admitted. References use the entire
signed 65,536-bit INTEGER magnitude domain (including public references);
there is no narrower unproved parameter assumption. The prototype supports
literal, parameter reference, negation, add, subtract, multiply, quotient
and remainder only when the denominator node is a nonzero INTEGER literal.
Syntactically unary negative expressions are not treated as literal nodes.
Both operands and all intermediate operations must be safe even if the final
mathematical result would be small or zero. Depth, record, source, parameter
and identity length limits are explicit, but this is not a hardened parser.

The producer emits ordered postorder records with kind, operator, textual
atom, lexical span, parameter ordinal, conservative bit bound. Exact source
SHA-256, file, selected WORK, and public generation are bound in the certificate.
Addition/subtraction use maximum input bit bound plus one except known
zero; multiplication uses sum of input bit bounds except known zero; quotient
does not exceed numerator and remainder does not exceed either operand.
Conservative refusals are intentional, including full-domain addition by one
and variable divisors. No dynamic payload checks authorize a retry.

The checker traverses the freshly checked source in the opposite order
(root, right, left), consuming the actual certificate records backward.
It checks complete consumption, lexical identity, span, parameter ordinal,
source hash and generation. It independently recomputes sufficient
mathematical magnitude bounds with arbitrary-precision integers: for a
claimed b-bit bound radius is 2^b-1; add/subtract require the sum of input
radii, multiply their product, quotient requires the numerator radius divided
by absolute literal divisor, remainder requires min(numerator radius,
absolute literal divisor minus one). Negation preserves magnitude. Literal
parsing uses independent Go big.Int decimal conversion, not SIC integer
helpers. The checker intentionally accepts a different safe upper bound if
all proof obligations remain sufficient and within the ceiling; not every
byte edit is necessarily unsafe. It fails closed on tested corrupt/stale,
underbound, truncated and surplus records. Both share canonical CHECK as
source-typing authority; its correctness is not proved. Generation identity
is caller-supplied research metadata, not cryptographically authenticated or
wired to a real binding lifetime; deployment requires that separate gate.

## Qualification

Go 1.26.4 Linux AMD64. All 534 generated/hand boundary manuscripts passed
canonical CHECK: 232 proof admissions, 302 conservative refusals.
3,712 synthetic operand pairs over accepted expressions independently
evaluated every intermediate with math/big and compared exact final result,
taint dependence and bound to maintained canonical direct evaluation using
synthetic protected parameter bindings. Operand pairs include zero, signed
64-bit boundaries, and both signed 65,536-bit magnitude endpoints; wide
source literals are included. These are directed pairs, not exhaustive
full-domain execution. Each repeated certificate creation is identical.
6,660 stale/corruption/underbound controls rejected (source bytes/file,
generation, record kind/atom/operator/span/binding, out-of-range bits,
truncation, extra record and insufficient bound). Wrong parameter type,
effectful selected WORK and known unsafe intermediate shapes separately
refused. Constant-only output is correctly untainted; reference-dependent
output taint retained. Independent checker shares no runtime numeric helpers
or producer traversal. This is bounded empirical confidence plus explicit
mathematical obligation checking, not a machine-checked theorem.

Full regression, vet, focused Linux race are separate recorded gates.
The reproduction wrapper verifies manifest, base tree, exact deterministic
test summary and runs the full gates in disposable archive; no writes to the
supplied repository. See evidence for actual local runs.

## Limits / next gate

No whole-run confidentiality, noninterference, or timing/cache/allocator
claim; proof creation and checking have costs, and source parsing remains
trusted. Static expression eligibility does not authorize publication,
effects, budget changes, cancellation precedence or any invocation.
No runtime pre-payload ordering enforcement, observable error equivalence,
production validator hook, real generation authority, physical Android
qualification or performance result. Before activation, separately qualify
the canonical integration boundary, independent checker review, exact
accounting, pre-payload proof consumption, uniform refusal, protected binding
metadata authority and stale-proof rejection, all existing negative controls
and physical platform correctness. No automatic adoption.

Local execution passed complete regression, vet, focused race
and clean-archive focused reproduction. The fresh and race summary lines
match the frozen focused summary byte-for-byte. The full wrapper is
provided and shell-syntax checked; its individual constituent gates were
executed (the wrapper itself was not executed as one end-to-end invocation).
