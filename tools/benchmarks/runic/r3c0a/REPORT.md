# R.3c.0a: efficient fact supplier result

**Decision: retain plain allocation-optimized supplier as preferred
fact-research implementation.** Adjacent equal-vector sharing is a
separate qualified storage experiment, with considerable logical metadata
savings but no reproducible timing gain over plain. It is not an immutable
certificate API. No runtime adoption, fact-consuming evaluator, new domain
contract or specialization is authorized or implemented.

## Qualification

The original numeric stream admission, exact generic regeneration,
independent checker and preferred R.3b.1a evaluator are unchanged.
Both candidates matched **268 exact prior certificates** (134 distinct
source/domain combinations, two candidates each) including every fact,
condition, range, liveness, origin, and worklist visit count. Each was
accepted by the unchanged independent checker. This includes fourteen
matrix domains plus 120 domains for the existing sixty additional fixtures.
The prior 51 adversarial controls and 491 mathematical oracle executions
(115,377 observed PCs) passed under plain and shared modes, including
focused race runs. The historical 33,197 numeric/PC comparisons qualify
the unchanged base, not a fact-consuming route.

36 additional controls reject reachable state omissions, incompatible
vector sharing, mutation of truly shared vectors and an unjustified
finite accumulator recurrence claim. Sixty-four concurrent proof builds
on separate research certificate state passed under race testing;
post-check mutation was isolated per invocation. Sample timing binary
was built before adding this last test helper; the supplier, checker
and timing source did not change. Clean maintained suite, vet, and
timing-binary smoke passed. Initial concrete nested-512 run exceeded
the prior 100,000-observation horizon; the test-only limit was extended
to 500,000, no supply, checking or execution change.

## Proof coverage and deliberate limits

The supplier changes representation/allocation only; convergence visits
remain exact, coverage unchanged. Across seven shapes:
- Unknown parameter domain: 1 of 19 static arithmetic PCs proved.
- Hypothetical domain a in [-10,10000], b in [0,10000]: 11 of 19.
- 415 submitted PC states and 418 possible successor obligations per
  domain remain explicit and independently checked.

Concrete dynamic-frequency weighting on six terminating shapes at
n=10 and 512, twelve samples per domain: 201,284 observed PCs and
11,484 arithmetic visits per domain. Each mathematical trace validates
actual PC facts, and its final result agrees with the unchanged actual
Runic invocation.

| Domain | Proven arithmetic visits | Fraction |
|---|---:|---:|
| Unknown | 1,566 / 11,484 | 13.64% |
| Hypothetical bounded | 7,308 / 11,484 | 63.64% |

The unknown-domain proofs occur in the nested constant inner-loop
arithmetic. These are concrete frequency weights, not speedups, not
universal coverage and not authority for specialized execution.
Empty-refusal has no arithmetic PCs and is excluded from this terminating
sample. The hypothetical wide-shaped sample uses a small first input;
the actual 1024-bit wide input is counted only under the unknown domain.
No bounded input contract is enforced by production. The unproved
accumulator recurrence remains unknown; a guessed finite interval that
looks plausible on these samples is rejected by the original checker.
We do not omit per-PC states or alter independent verification to
increase coverage. A future relational proof requires a separately
specified and independently checked fact language.

## Performance

2,304 paired timing observations and 84 metadata rows. Go 1.26.4 Linux
AMD64, two sequential CPUs on one host, 15 ms intervals, eight
position-balanced blocks/session after warmup. No execution or OS process
creation included. Nominal intervals not adjusted for multiple comparisons.

| Comparison with prior fact supplier/route | Plain | Shared |
|---|---:|---:|
| Supplier median time reduction | 86.24% (7.27x) | 86.10% (7.19x) |
| Supplier favorable intervals | 14/14 | 14/14 |
| Complete admission+proof+checker time reduction | 47.30% (1.90x) | 46.39% (1.87x) |
| Complete favorable intervals | 13/14 | 14/14 |

All fourteen component and complete-route medians favored both
candidates in both sessions. The identical-code noise controls have
one favorable and one adverse nominal interval among 12 comparisons.
The full-route comparison is with the **previous proof-bearing route**,
not admission alone and not existing evaluator throughput.

| Bounded example, supplier | Prior us / bytes / allocs | Plain optimized us / bytes / allocs |
|---|---:|---:|
| Counter | 116.03 / 75,168 / 982 | 14.58 / 9,800 / 92 |
| Accumulation | 162.43 / 116,376 / 1,365 | 22.76 / 15,256 / 127 |
| Fresh local | 259.72 / 190,640 / 2,035 | 34.26 / 23,016 / 173 |
| Nested | 913.82 / 759,488 / 6,290 | 107.34 / 47,352 / 292 |

Counter complete prior/plain/shared 208.76 / 104.73 / 106.86 us;
admission alone 82.76 us. Nested complete 1199.09 / 401.59 / 403.08 us;
admission alone 226.43 us. Counter full-route allocations 169,897 to
104,525 B and 1403 to 513; nested 1,049,766 to 337,594 B and 7532 to
1534. Checker-only bounded counter 7.36 us, nested 34.97 us
(unchanged code). Separate component medians need not sum to complete
route. The previous large supplier overhead is substantially reduced,
not eliminated. No evaluator change or cross-language comparison.

## Separate sharing experiment

Plain retains the same per-PC logical metadata capacity. Adjacent
equal-vector sharing reduces distinct object/slice backing-capacity bytes:
median reduction 43.37% across measured domains, range 27.44–53.39%.
Examples: bounded counter 8,008 to 5,256 B (34 to 6 distinct slot
arrays; 9 to 7 stack arrays); nested 43,752 to 21,064 B (120 to 20
slot arrays; 37 to 28 stack arrays). The estimate excludes allocator
rounding, GC effects, prior admitted plan and RSS; not a measured live heap.

Direct paired sharing/plain median time ratios 1.0144 supplier and
0.9831 complete route. Supplier 0 favorable / 2 adverse intervals;
complete 0 favorable / 1 adverse interval. No established timing
advantage over plain. Keep separate: storage saving does not justify
introducing mutable shared facts into any execution authority.

All raw observations, qualification logs and failure note are retained,
split at line boundaries. SHA256 of original concatenated streams is in
host.txt and qualification-hashes.txt. A second host/Fold reproduction
and any future explicit domain contract or relational proof remain open.
