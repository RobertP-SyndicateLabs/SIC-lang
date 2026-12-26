# R.3c.0: Independently checked inductive interval facts

Research overlay only on exact preferred R.3b.1a
3fab5584f4cf554949fe0a6bb6cc66700261d123, tree
74dca5e14a51df328dcc18d534c30e4faefe0c29. Parent
8d7df0ee2cc78abe49f4e9bd56e363f1429c01ab, tree
d90357ce79cc00dc673d6999584fb00bbac4b63e. No R.3b.1b or
R.3b.2b dependency, no evaluator changes, no public AST or program format,
no production admission or specialization.

## Representation and trust boundary

The source-only preparation is the existing r3bFull route: CHECK, generic
lowering, numeric encode/snapshot, independent decode, exact regeneration
from independently rechecked source, independent source fidelity and
CFG/cycle verification. The fact routines consume that internal private
admitted object; they are not public APIs and do not authorize arbitrary
caller-supplied streams. A changed external stream must pass the existing
snapshot and source admission first. Fact storage is not used by execution.

The certificate is a pre-instruction state for each actual numeric PC
and the possible fallthrough terminal. Each entry includes a vector of
binding ranges and liveness bits, the stack ranges and direct-load origins,
and any retained comparison condition. A missing entry claims unreachable.
Finite endpoints are exact signed mathematical integers; +/- infinity is
unknown, not a SIC value or an execution resource policy. Literal values
outside int64 and computations whose interval endpoints leave int64
are conservatively unknown. No certificate claims all valid computation
fits int64 merely because an observed result did.

The supplier uses interval hulls and bounded threshold widening on
back edges; its arithmetic uses explicit overflow checks. Comparisons
can narrow live direct-load binding origins. Writes/invalidation erase
stale origin relationships. Joins preserve only compatible facts.
The worklist stops at 100,000 processed PCs if it cannot converge.

The checker does not run the supplier, its worklist, widening or integer
arithmetic logic. It independently constructs an entry from a separately
specified parameter domain, reconstructs successor states for each
nonempty submitted fact using exact big.Int arithmetic and independent
branch rules, and checks inclusion at every actual outgoing edge,
including backward edges. A conditional predicate must itself be justified
by its predecessor; origin tags require a live binding and may be dropped
but cannot be invented at a join. The argument is an inductive
overapproximation of every reachable successful computational step:
entry containment plus preservation across every edge. Governed failure
and cancellation can terminate a path sooner but cannot create an
unmodeled successful numerical step. Existing execution contracts and
all checks remain authoritative. This is an engineering checker with
bounded qualification, not a machine-checked formal proof of the Go
implementation, nor proof of physical noninterference or new domains.

No parameter bounds are inferred from benchmark values. The unconditional
campaign uses unknown intervals for both parameters. The conditional
campaign assumes (a in [-10,10000], b in [0,10000]); there is NO new runtime
contract enforcement or specialized invocation. Those facts apply only
to an externally enforced domain, not ordinary unguarded execution.
In particular the wide fixture with a genuine 1024-bit first argument is
outside the hypothetical small-input domain. The conditional wide-shaped
report is not a claim about execution of its wide benchmark input.

## Reproduction

Linux AMD64 Go 1.26.4, Bash, Git, Python:
`bash tools/benchmarks/runic/r3c0/reproduce.sh /tmp/new-empty-run /tmp/new-results CPU1 CPU2`
Use two available CPU IDs and isolated timing. Trace and race qualification
use the original execution hooks. The clean maintained base runs its own
full suite and vet with no research overlays. Runic itself has no public CLI
entry; checks exercise the real canonical checked invocation adapter.

Timing lanes: 0 = complete preferred admission; 1 = supplier only using a
prior admitted plan; 2 = independent checker only using that prior plan
and proof; 3 = complete admission + supplier + check. All are admission
component costs; no evaluator throughput claim. Noise repeats lane 0
under all four labels. Metadata is a logical Go object/slice backing-capacity
byte estimate, not live heap or process RSS. Raw split logs concatenate
lexically and summarize.py accepts either split or unsplit sessions.

The existing narrow Runic eligibility is also an assumption: ordinary
INTEGER parameters, no protected or observation-bearing input, exact
verified supported WORK signature. The proof neither broadens that
eligibility nor waives any invocation, publication, ownership, lifetime
or resource check. Certificate At is mutable private research data;
no execution authority is delegated to it even after a successful check.
