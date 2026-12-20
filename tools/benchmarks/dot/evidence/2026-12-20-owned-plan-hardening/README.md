# Checked-plan ownership and diagnostic source contract

Review candidate for the Fold-tested research stack, not a merge.
The earlier runtime relied on callers not to mutate checked trees and
handed out a guard plan's backing slice. The candidate now trusts plan
metadata only when the source execution entry point parsed and checked
its own manuscript without exposing the tree. An executor constructed
without that ownership marker uses every original check, including when
its input happens to carry stale planning data. The guard's accessor
returns an opaque view (count and string by index), not a mutable slice.
The benchmark-only reused path explicitly owns its checked fixture; no
public prepared-execution API is added. Executors created at other entry
points take the conservative path unless a new ownership proof is added.

This keeps the prepared guard, private row reads and syntax routes.
It drops the unselected fused and on-the-fly compound variants from
admission dispatch. The dormant fused branch contained a second source
literal for C1-R021. The source inventory is regenerated with the
existing generator only after independently comparing all 53 diagnostic
codes, families, per-file reference/constant counts and established
semantic records. Only source coordinates and source fingerprints are
updated. The expected original line moves are recorded and no diagnostic,
test or coverage gate is disabled. The refreshed contract is generated in
the review checkout, not committed into the maintained branch here.

A regression test mutates a checked-but-unowned expression from addition
to division. The executor ignores its stale routing bit and emits the
normal protected-divisor refusal. Existing tests cover real protected
refusals, prepared guard dependency checks, row scope and concurrency.
The prior and hardened binaries emit equal exact diagnostics, output
and cancellation polls for six allowance fixtures at six cutoffs.

Reproduce using Go 1.26.4, Git, Bash and Python 3:
`taskset -c 4 bash tools/benchmarks/dot/evidence/2026-12-20-owned-plan-hardening/reproduce.sh`.
The candidate is built and tested in scratch checkouts of the exact parent.
The physical Fold numbers belong to the earlier prototype, not this changed
source. Rerun on the Fold and independently review the new candidate before
proposing integration.

## Linux result

The complete repository test suite, including both static diagnostic
registry/contract tests, passed on the hardened scratch candidate:
no expected-fail exemption. Vet, focused race, H71 differential and H7
interrupt/rebind also passed. The H71 drift-detection line is its
intentional negative control. Candidate file fingerprints identify the
exact generated source and metadata under review.

The initial 19-block performance screen was noisy, with a possible warm
slowdown. A separate 23-block pass against the same Fold-tested prototype
with both feature stacks enabled produced these paired medians:

| Workload | Prior prototype median | Hardened median | Paired delta (95% interval) |
|---|---:|---:|---:|
| 512 rows, validate and run | 7.723 ms | 7.673 ms | -1.65% [-4.20%, +3.83%] |
| 512 rows, reused manuscript | 7.177 ms | 7.267 ms | +2.41% [-1.83%, +7.27%] |

Neither timing comparison established a gain or a regression; the warm
interval still admits a modest cost. The host is Linux x86-64, not the
Fold. The result supports a new review and native timing pass, not a
claim that the earlier performance numbers automatically transfer.
