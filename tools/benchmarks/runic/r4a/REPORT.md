# R.4a — Direct and native Runic execution feasibility

**Status: design only.** Research baseline
2126f6c5acfdb59ac977d2e05368ef9a7f154c32, tree
0b79ab1bf52f67a31d69516315dc5b337fa9d594. No new evaluator, executable emitter,
persistent format, public ABI, syntax, or production adoption. Manuscript
and Semantic Authority define meaning; Runic is normalized typed IR;
RuneCode is a separate future encoding. Preserve the original Runic and
semantic laws, source correspondence and distillation fidelity.

"Register" here means a logical typed location, not a target hardware
register. The first implementation slice, if subsequently approved, is
exactly the currently admitted ordinary INTEGER WORK subset, not expansion
to division, protected values, services or multiple WORKs.

## Evidence and architectural motivation

R.3a prescribes an immutable admitted representation checked against
independently source-derived semantics; exact regeneration is not a
substitute for independent fidelity. R.3c.0 checks inductive facts at 415
actual PCs/domain with 418 successor obligations but establishes only 1/19
unconditional int64 arithmetic PCs; hypothetical bounds raise this to
11/19 and do not grant executable authority. Measured proof supply/check
made full admission 1.30–5.11x baseline across reported rows, no
fact-consuming execution.

R.3b.2c nested full exact admission 249.649 us; combined verification
191.118 us, CHECK+regeneration 91.082 us, structural/cycle audit 61.094 us,
count+fill 8.930 us (overlap; no summation). Fresh and prepared gaps are
different. CLQ.2c 6,157 witness cases match all JS/C/C++ variants; C and
C++ share a source. At 10k direct-PC beats direct Python 1.61–2.72x;
optimized Go 6.64–7.51x, Node 7.01–38.72x and C 21.18–113.39x ahead of PC.
These are prepared shape-specific comparators with numbered poll
injection, not arbitrary SIC lowering or live asynchronous cancellation,
and not full-language rankings. Native fresh scratch does not remove
the sustained gap.

The research direction is to remove recurring physical costs through
explicit data dependencies and checked computational facts, rather than
weakening any semantic responsibilities.

## Proposed alternatives (separate qualification)

| Alternative | Potential advantage | Cost and risk |
|---|---|---|
| A. Direct stack-block lane | Reduce dispatch boundaries with existing stack and physical operations | Longer block dispatch risks skipping required ordered governance checkpoints |
| B. Explicit-slot typed block lane | Reduce recurring push/pop and dynamic operand lookup | Wider records, additional frame storage and inaccurate liveness/join data can erase performance benefit or change meaning |
| C. Native AOT disposable witness (later) | Reduce generic execution instruction overhead | Target code, exact arithmetic, ownership, diagnostics, cancellation and translation validation must be qualified independently |
| D. Generic direct-PC control | Already qualified experimental representation, exact obligations | Generic dispatch, stack traffic, exact arithmetic cost remain |

Recommendation: use an ephemeral typed block IR with explicit block inputs
and value/obligation correspondence. Keep direct-PC stack as authority and
comparator, then experiment with direct block or register execution before
native. First test block batching with the same stack/physical operations
to isolate dispatch; independently test explicit operand/result slots
within the same verified CFG to isolate stack traffic. Avoid combining
arithmetic specialization, scratch ownership and dispatch changes
initially. Wider register records and larger invocation frames may erase
gains; prove liveness/join/bounds and measure footprint.

Conceptual direct lane:

    SIC source -> canonical checked meaning -> verified Runic PC plan
        -> provisional typed block/slot representation
        -> independent source, value and obligation correspondence check
        -> disposable execution candidate -> observed value/refusal/state

The block is not permission to combine, reorder or omit its logical
operations. An executable candidate must preserve semantic effects at
each original boundary. Bound facts and actual checked input domains
remain distinct. A future native witness may use explicit native
operations where independently justified, while sharing existing exact
arithmetic and governance helpers for the rest.

Native feasibility is a later AOT disposable translation witness, never
production/JIT or permanent RuneCode. Blocks exchange typed state; exact
arithmetic stays in shared checked helpers initially; ordered governance
checkpoints remain explicit. Translation validation must cover the
emitted artifact or pin a trusted target toolchain with clearly labeled
residual trust; an LLVM-IR proof does not validate target bytes.

## Established techniques consulted

- [Lua authors' implementation paper](https://www.lua.org/doc/jucs05.pdf):
  register-oriented VM reducing stack instructions, not a SIC prediction.
- [MLIR Language Reference](https://mlir.llvm.org/docs/LangRef/): typed SSA
  block arguments and control-flow graphs.
- [LLVM Language Reference](https://llvm.org/docs/LangRef.html): poison
  and undefined behavior require explicit target semantics rather than
  assuming source overflow behavior.
- [Alive2 authors' paper](https://web.ist.utl.pt/nuno.lopes/pubs/alive2-pldi21.pdf):
  bounded translation validation can miss cases beyond unroll/analysis
  bounds. Unknown or timeout means unqualified, not pass.

The particular realization in SIC must be separately evaluated; these are
well-established compiler techniques, not claims of newly invented concepts
or direct performance evidence.

## Semantic and governance contract

Each immutable instruction/block maps to exact authorized source operations,
spans, scopes, path order and obligation IDs. Verify type, definition
dominance, initializedness, edge arity, scope inventory, liveness, effect
ordering, exact CFG/loops and all reachable exits; apparent structural
validity cannot override wrong source meaning.

For provisional direct execution maintain a single committed logical state:
compute only into uniquely-owned unpublished scratch; verify exact bounded
result; execute established charge/poll checks at their original ordered
boundaries; only then transfer/publish. Never deduce int64 from operand
width alone: MaxInt64+1 before demotion and -MinInt64 are mandatory tests;
any native specialization must independently prove input and result ranges
from all relevant paths or validate the input domain before execution, with
exact fallback. If eventually admitted, division requires explicit zero and
min/-1 semantics; no unchecked target trap, wrap, poison or UB.

Prove no alias of immutable input, current committed destination, retained
value, or concurrent invocation working state; scratch capacity reuse must
not reuse logical values. Preserve logical charges including terminal false
guard, exact acquire/poll order, source diagnostic identity/cause/span,
local birth/expiry/restoration, first refusal under competing conditions,
and actual last committed state. Source offsets must preserve full canonical
spans in project tests, not just CLQ projections. Counted polls are not a
substitute for a separate live cancellation experiment.

Unsupported/stale/invalid proof or unqualified target must take the
established generic route or refuse per existing contract, before any
program effects. After admission do not restart or duplicate execution
after partial changes; deoptimization after effects is out of scope absent
separately proved exact continuation-state transfer. Masked span fetch can
save work but must remain exact on every obligation and refusal.

## Counterexamples and failure modes

- Branch redirection may produce the same stack depth and binding shape
  but skip a required lifetime check. Structural validity is insufficient.
- Two logically independent values may share physical backing storage on
  a small sample; overwriting one must not change the previously published
  other value or the immutable literal/argument.
- Proven bounded input operands do not imply a bounded intermediate result.
  Exact ceiling refusal and untaken overflowing branches remain observable.
- A correct final result with one missing terminating false-guard charge
  fails governance fidelity.
- If both cancellation and budget exhaustion are possible, ordering
  determines the first refusal. Compiler reordering or speculative mutation
  cannot change the observed refusal or last committed binding.
- A proof that only covers the initial loop state may fail on a back edge.
  Omitted predecessors, unsupported dynamic authority and stale fact
  certificates cannot acquire runtime authority.
- Native code verified at an intermediate layer may compile to target
  semantics not covered by that verification; qualify the actual translation
  or state the residual trusted toolchain. Never publish a partially
  executed candidate as a new generic retry.

## Open research sequence

See [qualification protocol](QUALIFICATION.md). No evaluator work is
authorized by this design document. The architecture should proceed only
after independent review of the explicit subset, provenance, proof and
governance obligations.
