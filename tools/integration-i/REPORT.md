# Integration Qualification I — canonical consolidation and Runic preview

**Status: isolated review candidate, not a merge or release.** Main remains
258b2ece72dbdc6ca756b3f6dc3ae6adbf56ab9e; research remains 1226de72ac4e476bb70347d746a0c4420374cc4b.
Preserve separate source commits:
- [I-A](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/dfb99ecd3c046931f5083b6b81a838176f290dc0) canonical consolidation, exact tree 042c67b335d4dc34191307c89abf3ef74e55f604.
- [I-B](https://github.com/RobertP-SyndicateLabs/SIC-lang/tree/87d5f3552e0fe3b43e60c30fdefe9b42a0d1eecd) opt-in named-WORK preview, exact tree a961b886dc2d92a2423ec2953eeb43634daeb371, direct child of I-A.

Local tested trees match the remote trees byte for byte. Review-only
documentation and evidence are added after these source checkpoints.
See SOURCE_MAP.md and the complete changed-file inventory.
Both pass Linux AMD64 Go 1.26.4 correctness, vet and race gates. Physical
Android ARM64 reproduction and Creator approval remain mandatory; scope
excludes all unadopted candidates and production default changes.

## Canonical integration qualification

44 source/contract files selected from ef70e8d; 22 implementation files,
20 Go tests, H60/H61 contracts. All other paths equal Gate H main.
No benchmark overlays, PGO or optional Runic changes in I-A. Exact donor
source had prior owner-reported physical Fold qualification; this new
main-based candidate has been rerun on Linux, not the physical Fold.

- Full baseline and candidate Go suites passed, vet passed, full candidate race passed.
- 53 diagnostic identities/families and per-code references unchanged.
- 56 exact default CLI fingerprints including 42 successes, 14 refusals and
  one retained authorized prior output; six independent rational-oracle
  policy limits matched.
- H.71 eight paired contracts and intended negative control; H.7 real SIGINT
  and service rebind passed.

### Canonical performance screen

Same-host fresh CLI and unchanged standard Go benchmark workloads, PGO
off, GOMAXPROCS=1, balanced AB/BA order, 2 sequential CPU-pinned sessions,
8 retained pairs per cell per session after block zero. 720 raw rows,
640 retained including two noise-control cells. A 5% noninferiority
screen compares block-wise candidate/base latency; upper exploratory
95% stratified bootstrap bound <=1.05 means noninferior, lower >1.05
means material regression, else inconclusive. No false precision implied.

| Workload (fresh CLI) | Median paired change vs main |
|---|---:|
| Branch/WORK 25k | -32.50% |
| Checksum 25k | -40.60% |
| Exact fractions 12k | -59.11% |
| Governed spill | -22.45% |
| Governed 12k | -33.48% |
| JSON 8k | -18.13% |
| Policy 512 | -36.97% |
| Wide 128 | -53.90% |
| Wide 1024 | -57.75% |
| Wide 4096 | -58.41% |
| Launch + print | +2.23%, inconclusive |

12/18 main cells noninferior, six inconclusive, zero confirmed material
regressions in the primary screen. All ten substantive CLI workloads
cleared the gate; startup and five short Go cases did not. FirstLight
+8.66%, CHECK +5.61%, lex +5.69% pooled point estimates require focus;
identical-code FirstLight +3.74% point estimate, wide interval. Preserve
these adverse/uncertain findings rather than claiming universal improvement.

One separate focus replication selected the three adverse inconclusive
point estimates above 1.05. At 250ms benchmark targets, 216 raw rows
including matched identical-code controls: lex 0.908x candidate/base
[0.843,1.008] clears; CHECK 1.033x [0.945,1.164] and FirstLight 0.994x
[0.914,1.100] remain inconclusive (both intervals cross the 5% margin).
The identical CHECK control itself produces +6.32% with uncertain bounds.
Thus 13/18 cells have supported noninferiority in a distinct screen,
five unresolved, and no stable material slowdown established.

## Integrated Runic qualification

All tests below execute maintained code or explicit test-only checks,
not the historical private adapter. Existing canonical route remains
unchanged. Direct WORK selection is not MAIN, and does not circumvent
the obligations of a user's separate workflow. Read docs/RUNIC_PREVIEW.md.

- Pinned 60 checked manuscript shapes: 30,852 malformed record rejections;
  12,237 semantic-alteration rejections (independent fidelity rejects all;
  structural-only accepts 1,494). 60 stale-source controls. A separate test-only copy of the exact I-B
  code repeats 2,410 malformed controls plus two equivalent-meaning
  cross-source stale controls; 45,561 total corruption/stale controls
  across the two qualification sets. Layout 16 bytes, offsets 0/2/4/8/12.
- 10 slot boundary shapes, three operation count edges, original-width
  index controls and maximum-width exact literal admission. Submitted
  mutation isolation and 256 concurrent private decodes/admissions.
- 23,106 deterministic budget/cancellation prefix comparisons across 60
  fixtures; 278 additional wide prefixes. Each also exercised the actual
  preview API against direct canonical execution using a separately
  checked source. Exact value/refusal, code, source/span/cause type,
  cancellation, logical charge count, poll count, call depth restoration
  and no output matched. All 23 operation kinds represented in the
  admitted fixtures. The pinned research trace corpus remains separate.
- Seven valid canonical but explicitly excluded features, malformed host
  argument counts/types, zero handle, pre-cancel and MAIN exclusions.
  256 concurrent public API calls. Independent wide-integer oracle.
- Actual CLI smoke: normal FirstLight prints 'The core is stable.' and 35;
  explicit Calibrate 120 85 prints only 35; MAIN refused before output.
  Separately, a real nonterminating CLI WORK reaches logical resource
  refusal C1-R001, then a wide WORK under live SIGINT returns 130 with
  C1-R018 and no stdout. The initial live-test command omitted the WORK
  name and correctly refused; the repaired command exercised both cases.
- Exact I-B final tree full Go suite, vet, race; H.71 and H.7; 56 default
  CLI results and six independent policy limits match I-A.
- Diagnostic identities remain 53. One new C1-R018 source reference at
  the preserved mutation-commit lifetime checkpoint is explicitly
  reviewed; identity/cause/span semantic mapping unchanged.

### Integrated named-WORK API performance

Four selected workload shapes, 0/512/10,000 iterations, prepared and
fresh direct canonical vs actual public Runic invocation, third
identical canonical control. Two sessions on CPUs 4 and 5, three retained
balanced blocks per cell after block zero, 20ms benchmark target. 576
raw rows, 432 retained. Each measured call checks the independent
mathematical result. Both lanes parse explicit decimal parameters and
perform existing invocation/lifetime/host capture; fresh canonical
CHECKs source and finds named WORK; fresh Runic includes complete
CHECK, lower, encode, copy/decode, exact regeneration, independent
source fidelity and structural/cycle verification. No process launch.

| Shape | Prepared 512 | Fresh 512 | Prepared 10,000 | Fresh 10,000 |
|---|---:|---:|---:|---:|
| Counter | 3.865x | 2.210x | 3.689x | 3.585x |
| Nested | 6.153x | 4.350x | 6.714x | 6.256x |
| Conditional | 6.235x | 2.928x | 6.115x | 5.186x |
| Wide INTEGER | 2.615x | 1.952x | 2.499x | 2.393x |

All 48 paired sustained comparisons per route (prepared/fresh) favored
Runic. Every zero-iteration fresh cell favors canonical by paired median.
Nested 10k fresh individual medians 105.75ms -> 17.70ms; paired median
6.256x, session medians 6.223x/6.289x; prepared 103.54ms -> 15.30ms,
330,012 allocations to 9, allocated bytes 35,201,408 -> 952.
Allocation traffic is not retained or peak memory. These are integrated
API measurements, not a whole-language speedup, not a CLI startup claim,
not a comparison to external native compilers, and not the same protocol
as historical R.3b.1a timings. All raw paired and identical-code controls
are preserved.

### Default execution effect of adding opt-in Runic

Separate same-host I-A vs I-B screen (same ordinary CLI/Go benchmarks,
identical fixture oracles, same balanced order and threshold as I-A;
720 raw rows). 7/18 main cells noninferior, 11 inconclusive, zero
confirmed material regressions in the primary screen. Policy512 +5.88%
and exact12k +5.99% adverse pooled points; their intervals cross the
threshold and parity, so they require separate focus. Identical-code
FirstLight is also inconclusive. Do not claim zero default overhead or
universal noninferiority.

A separate 144-row focus replication of exact12k and policy512 (two
primary adverse inconclusive point estimates >1.05; matching identical
code controls) yields candidate/base 0.971x [0.833,1.041] and 0.990x
[0.919,1.045], respectively, both clearing the 5% screening threshold.
Their placebo controls remain inconclusive. Nine of 18 default-path
cells have supported noninferiority across distinct screens; nine remain
unresolved, zero confirmed material regressions. No claims of identical
performance are supported.

## Disposition and rollback

Hold both isolated source checkpoints for the physical Fold runner,
independent exact-diff review and final Creator authorization.
Clear substantive-workload gains support canonical consolidation;
the numeric named-WORK preview is supported by direct qualification and
sustained results, while noisy default performance must be evaluated
without forcing adoption. No main merge, release, default Runic dispatch
or further optimization was performed.

If I-B requires further work, I-A is separately reviewable and can be
proposed on its own with appropriately updated documentation. If either
fails the final gate, leave main at 258b2ec and preserve the reviewed
checkpoint/branch; close or supersede the candidate, do not reset main.
After a separately authorized eventual merge, use a reviewed revert
commit/PR to restore the pinned pre-integration tree if required, not
a force push. Keep the immutable research references and evidence.

## Reproduction and evidence limitations

The final source-tree qualification ran on Linux AMD64, with sequential
measurement campaigns and preserved source/recorded binary hashes. The
reproduction runner combines the already exercised stage commands using
exact remote pins; its full native execution remains pending. The scripts
were syntax checked; the exact source, focused tests, timings, live signal
and all reported observations were run on Linux. Do not represent Linux
evidence as a Fold pass. Review the measured uncertainties and any native
regressions before authorizing either candidate.
