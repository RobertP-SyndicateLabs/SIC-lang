# R.3c.0a: Isolate fact supplier allocation and representation

Research-only continuation of R.3c.0 at 3ecade0,
tree 1a90307ad15847d84dd0003b4ba7be63ca0885a1; parent
2126f6c5acfdb59ac977d2e05368ef9a7f154c32,
tree 0b79ab1bf52f67a31d69516315dc5b337fa9d594.
Existing setup authenticates preferred R.3b.1a. Checker, evaluator,
actual admitted compact stream, and maintained sources unchanged.

## Separate candidates

1. **Plain optimized supplier**: use two per-invocation scratch transfer
   states and a fixed two-edge array; clone a destination only on first
   discovery, then update its uniquely owned vectors in place. A fixed
   bounded FIFO ring stores scheduled PCs. Existing range arithmetic,
   condition refinement, threshold widening and convergence bound are
   retained. Scratch is not retained or pooled across invocations. Exact
   output equality including processed-PC count is required against the
   original supplier; all candidates pass the existing independent checker.
2. **Shared representation**: after full convergence, separately intern
   adjacent equal slot and stack vectors by exact element equality.
   No sharing occurs during mutation or worklist processing. Every PC
   still has its original full fact record. Sharing is research-only;
   these vectors are mutable Go data and cannot authorize execution.
   Incorrect aliasing or mutations must pass the same independent checker
   again, not a cached verdict. This is not an immutable certificate API.

Selective omission of per-PC records was considered and not introduced:
the unchanged independent checker demands explicit entry and outgoing-edge
invariants for every submitted state, and omissions at reachable successors
must reject. Vector sharing alone preserves these obligations. Likewise,
the existing nonrelational interval domain does not prove an accumulator
recurrence merely from a bounded counter. We retain unknown ranges and
test an unjustified finite recurrence claim rather than silently weaken
the checker. No new proof language, range assumption, verifier, evaluator,
governance check or specialization.

Unconditional facts assume ordinary INTEGER inputs with unknown ranges;
hypothetical bounded facts assume a in [-10,10000], b in [0,10000].
No runtime input contract was added. The wide actual 1024-bit first
argument is outside the hypothetical bounded domain; a distinct
wide-shaped small-input sample is used for conditional dynamic counts.

Reproduce on Linux AMD64 Go 1.26.4 with Bash, Python and Git:
`bash tools/benchmarks/runic/r3c0a/reproduce.sh /tmp/new-empty-run /tmp/new-results CPU1 CPU2`.
Run sequentially on isolated CPU capacity. Reproduction runs the historical
trace and race suite, prior adversarial/concrete controls under plain and
shared candidate modes, clean maintained suite and vet, timing binary smoke,
then two timing sessions. Research Runic has no public CLI entry; fixtures
use the real checked canonical invocation adapter.

Timing lane 0 prior supplier, lane 1 plain, lane 2 shared, lane 3 unchanged
checker in component phase 0. Complete-route phase 1 includes complete
preferred source admission plus supplier & checker (lane 3 admission alone).
Phase 2 noise repeats prior supplier in all lanes. No execution timing
claim. Metadata counts logical capacity and unique vector backing capacity
by address, excludes allocator overhead and previously admitted plan.
It is not measured live heap or process RSS. Dynamic weighting counts
arithmetic visits at each checked PC in separate concrete mathematical
executions, then verifies the result against real Runic invocation.
Not a general workload distribution or dynamic speedup.

Split raw output concatenates lexically per session; hashes in host.txt.
