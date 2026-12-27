# R.4c.4a — Physical Android ARM64 replication and evidence preservation

Disposition: **physical correctness and scoped execution performance replicated**
on the Creator's Galaxy Fold, based on authenticated owner-supplied evidence.
Preserve R.4c.4 as a qualified experimental candidate. Short fresh execution,
preparation cost and dual-stream storage remain open; no adoption, automatic
selection or production integration is authorized.

## Identity and provenance

- Exact experimental checkpoint: `5f8ac0350dc000e0e49c982abc4118a8469951d2`.
- Maintained Integration I: `e8c118f2e8ffba2c1f664214bd94b00d08883cb2`.
- Actual reported host: Android ARM64, Linux 6.12.58-android16, Go 1.26.4
  android/arm64; CPU affinities 0 and 1; PGO off.
- Owner supplied the original private archive,
  152,491 bytes, SHA-256
  `df328173a03007d57003490964f4796210addd59dca16d09de33d3e33751c318`.
  It matched the checksum printed on the device. All 36 original manifest entries
  were independently checked. The original ZIP and original manifest remain
  private. The public `owner-evidence/` is the approved minimally redacted
  research copy, with a newly computed manifest. See REDACTION.md; all raw
  timing, memory, correctness, and mathematical observations are preserved.
- Qualified benchmark SHA-256 as checked on the device:
  `25bdaf6ef242c09d53e0299a44890082545e0f15c48cd805a8abb13c890a0ad0`.
  The owner reported checks before and after recovery/measurement and verified
  the guarded source restoration. The benchmark executable itself is not in
  the evidence archive; its checksum has not been independently recomputed
  from the executable by the off-device reviewer.

The original pinned `summarize.py` independently reproduced **all nine
CSV files byte-for-byte** from the submitted text observations. See
`verify.py` and `independent-recalculation.txt` for an additional
raw-row calculation. 8,900 timing/guard records (7,624 after warmups) and
48 memory records are archived. Block 0 is warmup; paired timing ratios
use the same workload, session and block. Cell-weighted aggregate medians
are not ratios of aggregate absolute times.

## Correctness and tooling recovery

The owner logs show 28,945 historical prefix/API comparisons, 4,096 numerical
boundary comparisons, 230,952 concrete positions (14,631 arithmetic; 9,933
specialized), 152 adversarial rejections, 128 shared invocations and 32
independent preparations, 12/12 live sourced cancellation inside and outside
the eligible input domain, the full Go regression and vet suite, 53 unchanged
diagnostic identities/families, and correct detection of the deliberate
missing-guard defect. The latter **expected** negative exhibits the wrong
-9223372036854775797 versus required -27670116110564327413. Guarded source
restoration and the benchmark checksum were checked on the phone.

The original `go tool nm -size` invocation failed after the positive
qualification and benchmark build. The raw failure, partial symbol output, exact recovery inspector and
resulting ELF output remain in the public evidence; incidental local paths
and kernel build details are redacted, not the errors or symbol measurements. Four positive ELF function sizes were recovered via Go's
standard `debug/elf`; the existing guarded benchmark was not replaced.
The separately instrumented disposable trace copy completed 28,945 ordered
execution traces and 6,157 pinned CLQ witnesses per route (24,628 route
comparisons). Android race detection was not performed; Linux race evidence
is preserved in the original R.4c.4 checkpoint.

| Evaluator | Linux AMD64 bytes (R.4c.4) | Fold ARM64 bytes |
|---|---:|---:|
| A, generic | 5,061 | 3,904 |
| B, conditional stack | 5,904 | 4,432 |
| C, explicit slots | 4,453 | 3,440 |
| D, conditional explicit slots | 5,125 | 4,096 |

This is compiled function body size, not application size. No processor-level
causality is established by these results.

## Primary and longer campaigns

D is the combined candidate; values above 1 favor D. Focus medians across
cells, including the noneligible wide-out control:

| Phase | A/D | B/D | C/D | C-noise/D |
|---|---:|---:|---:|---:|
| Prepare | 0.6623 | 0.9703 | 0.6752 | 0.6751 |
| Prepared | 1.2035 | 1.0597 | 1.0641 | 1.0625 |
| Fresh | 1.0375 | 1.0336 | 0.9641 | 0.9657 |
| Actual batches | 1.1736 | 1.0508 | 1.0367 | 1.0371 |

Focused eligible sustained prepared execution:

| Workload | A/D | B/D | C/D | C-noise/D | C wins for D |
|---|---:|---:|---:|---:|---:|
| Counter 512 | 1.195 | 1.060 | 1.048 | 1.051 | 12/12 |
| Counter 10000 | 1.195 | 1.060 | 1.052 | 1.050 | 12/12 |
| Dense 512 | 1.211 | 1.054 | 1.079 | 1.080 | 12/12 |
| Dense 10000 | 1.214 | 1.055 | 1.078 | 1.080 | 12/12 |
| Nested 512 | 1.216 | 1.060 | 1.076 | 1.074 | 12/12 |
| Nested 10000 | 1.218 | 1.061 | 1.077 | 1.077 | 12/12 |

Independent paired recalculation finds D fastest among all four real routes
in **72/72** focused eligible prepared pairs, also beating C-noise in 72/72.
For eligible fresh 10k, D beat C in **36/36** and the control in 35/36;
it was fastest among A/B/C/D in 36/36. In the corresponding fresh 512
cells D lost to C in all 36 pairs. The four focus preparation cells lost
48/48 to C. Primary aggregate prepared C/D 1.0065 and fresh 0.8869;
record the unfavorable cells rather than infer broad improvement.

Focused actual fresh 10k C/D: counter 1.017, dense 1.024, nested 1.067.
Repeated batches include one complete admission plus N executions of a
512-iteration WORK. Counter C/D at N=1/4/16/64: 0.884/0.962/1.035/1.044;
dense: 0.856/0.971/1.059/1.077; nested: 0.919/1.039/1.066/1.071.
At 16 and 64, combined wins 71/72 vs C and 71/72 vs C-noise. These are
observed crossover intervals, not an automatic selection policy.

Focused invocation eligibility classification: inside 5.8085 ns,
identical control 5.8090 ns, outside 4.1485 ns, wide 3.8805 ns, each
zero allocations. Unknown or outside-domain invocations retain the exact
generic path.

## Memory

All 48 memory observations, three trials per shape/route, are preserved.
Median D exceeds A by exactly 272 observed retained bytes in all four
shapes. C/D medians: counter 6,117.938/6,677.938 B; dense
17,701.938/18,997.938 B; nested 18,373.938/19,669.938 B; wide
8,549.938/9,269.938 B. This is measured retained plan heap, not process peak.
The no-GC holding measurement is also included and is not peak live heap.
The 272-byte observation is limited to these shapes; causal decomposition
and storage changes belong to a separately authorized research experiment.

## Reproduction after Termux inspection failure

The original manifests, scripts, implementation and measurements at the
pinned R.4c.4 checkpoint are unchanged. This directory adds a portable,
fail-closed ELF inspector and a wrapper that verifies both manifests,
extracts an isolated copy of the pinned R.4c.4 campaign, and replaces only
the nonsemantic symbol-inspection command in that copy. The owner used
the earlier equivalent inspector in the submitted recovery; this stricter
wrapper has not itself been run on the physical Fold. See README.

## Limits

Owner-run device measurements, not an independently witnessed physical
run or device attestation. Cross-architecture replication is established
for the tested subset and eligible sustained workloads, not general
language superiority, universal speedup, arbitrary program support or
native Android race qualification. No changes to maintained or experimental
runtime source, no new optimization candidate and no authorization to
begin R.4c.5, R.4c.6 or R.4d.0.
