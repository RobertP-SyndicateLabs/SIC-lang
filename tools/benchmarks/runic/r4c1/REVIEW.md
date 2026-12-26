# Mechanical record-to-executor correspondence

The frozen R.4c.0 source is copied byte-for-byte. Its two independent
passes verify the submitted snapshot against the already privately admitted
source and traverse the actual explicit successors. The only experimental
execution admission is `r4c1Prepare` -> `r4cPrepare` -> exact source and
projection admission. That route does not accept externally supplied
records. After success, a shallow copy of the privately admitted source
plan points at the verified copied projection; generic Code is nil in
this copy only. The original stream is never modified. Its privately
owned AST, constants, spans and binding metadata survive; those values
are not re-encoded, pooled or replaced. Both new fields are private.
The common invocation runner selects the explicit evaluator once per
invocation, after existing parameter binding and context realization.
No fallback occurs after attempted execution.

| Kind | Explicit operation and fields | Ordinary reference obligation |
|---|---|---|
| 1 | charge(1, original span) | identical |
| 2 | checkLifetime(original span) | identical |
| 3 | checkObservationPublication(original span) | identical |
| 4 | temp Z := Constants[pc] | push same immutable exact literal |
| 5 | temp Z := slots[X].read() | push same live binding |
| 6 | slots[X].bind(temp Y) | consume correct value and establish binding |
| 7 | slots[X].read() | validate mutation target before expression |
| 8 | next := temp Y; lifetime.err + same C1-R018 failure; slots[X].replace(next) | commit only after same checkpoint |
| 9 | pc := X-1 | same back-edge, original PC increment |
| 10 | slots[X:Y].invalidate() in increasing order | same lexical lifetime |
| 11 | if !condition, pc := X-1 | same conditional transfer, dedicated BOOL |
| 12 | pc := X-1 | same forward edge |
| 13 | valueFromInteger(temp X), same publication and typed return | same return boundary |
| 14 | temp X.neg(), integerResult, temp Z := normalized result | same arithmetic/result ceiling and diagnostic |
| 15 | temp X.add(temp Y), integerResult, temp Z := normalized result | same ordered exact operands |
| 16 | temp X.sub(temp Y), integerResult, temp Z := normalized result | same ordered exact operands |
| 17 | temp X.mul(temp Y), integerResult, temp Z := normalized result | same ordered exact operands |
| 18–23 | temp X.cmp(temp Y), exact predicate into dedicated BOOL | same six ordered comparisons |

Each verified record produces exactly one physical and logical PC visit;
no block fusion, no arithmetic specialization, no native code generation.
Scratch indexes are 1-based, always converted to array index minus one.
Bindings remain independent 0-based lexical declaration slots. Both
binary inputs are read before destination overwrite. Shared wide INTEGER
payloads remain immutable: the same generic methods allocate a normalized
result as necessary. No in-place arithmetic storage reuse. The verifier
establishes that a consumed scratch slot cannot be read until reinitialized;
the physical backing can retain stale wide-value references until overwritten
or invocation ends, as generic stack backing can. No physical dead-slot
zeroing, prompt reclamation or peak heap claim. A local 16-element backing
array matches the generic stack's initial backing size; the exact verified
length selects only the required slots and a deeper expression allocates
a sized scratch slice once. The 32-temp case exercises this path.

The candidate uses original governance helpers and unchanged bridge
entry/call restoration/return capture semantics. The source's exact logical
charge and cancellation sequence is embodied by preserved PC order and
explicit checkpoints. Actual prefix comparisons and separately instrumented
PC/slot trace/archived CLQ checks validate execution rather than assuming
representation correctness suffices. Instrumentation never appears in
the timing binary. This is finite evidence for the admitted subset,
not a proof of an arbitrary new compiler or general-language backend.
