# COV.3a physical Galaxy Fold correctness reproduction

Disposition: PASS for the exact isolated candidate on physical Android ARM64.
Owner-operated Termux replay, Go 1.26.4 android/arm64, CGO_ENABLED=1.
No Android race detector run, performance measurement, main change, or
production-adoption claim.

- Maintained base: `4d7748b59a3b36973155a69b9e769979c104ae1c`.
- Maintained tree: `081c3091acdfac0df599c51605bf41e133902e7b`.
- Research pin: `f287e0be16c9abe8cfc96cf9cf46a7c2f25a16ae`.
- Candidate tree: `af6974531132ebf69d360a2ae5f1893f6043f4da`.
- Procedure: the published COV.3a reproduce.sh, unchanged, reconstructed the
  exact tree, verified artifact manifest, ran focused/full regression and vet,
  built CLI, exercised actual trace overlay and four isolated faulty evaluators,
  and verified the frozen deterministic rows.

| Gate | Result |
|---|---:|
| Oracle outcomes | 1,576 (1,464 successes, 112 zero-divisor refusals) |
| Budget/cancellation prefixes | 32,276 |
| Intermediate ceiling cross-prefixes | 204 |
| Malformed admissions refused | 64 |
| Concurrent invocations | 64 |
| Synchronized real cancellations | 40 |
| Ordered trace comparisons | 1,568 |
| Trace events | 46,006 |
| Captures | 528 |
| CLI process witnesses | 10 |
| Deliberate actual evaluator defects detected | 4 |

Prefix classification independently recounted: 16,282 budget refusals,
15,344 source-bound cancellations, 554 initial host cancellations, 64
successful outcomes and 32 zero-divisor refusals. All complete fingerprints
are equal to archived canonical counterparts.

The three physical Fold deterministic streams are **byte-identical** to the
published Linux decoded evidence, independently compared byte-for-byte after
the run. Their hashes are already public in the pinned COV.3a packet and
listed here for reproducibility. All ten CLI observations exactly match the
published Linux evidence, including signed quotient/remainder combinations,
zero-divisor refusal with empty stdout, and old single-WORK INVOKE refusal.
The four negative control logs contain actual failing tests, and the
restored evaluator passed. Full ordinary suite, vet, build and
COV3A_RESEARCH_QUALIFICATION_PASS observed. Android race not run;
Linux race separately qualified.

Private owner archive authenticated (all nine manifest-listed files and ZIP
integrity). The raw archive, local paths, binary fingerprint and timing
observations are intentionally not published. No duplicate deterministic
streams needed: the existing pinned research files are identical.

This qualifies correctness for the stated bounded candidate, not all SIC
programs or performance. Any maintained integration requires an exact
controlled PR, green CI and separate review and Creator authorization.
