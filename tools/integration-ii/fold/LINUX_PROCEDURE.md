# Integration II reproduction procedure validation

**PASS, Linux AMD64 only.** The procedure was executed in its explicit
`linux` mode against reviewed candidate
`ebbba06b334db4eb73450c41c98d80c839313693` and exact parent
`e8c118f2e8ffba2c1f664214bd94b00d08883cb2`. Both immutable Git trees
and single-parent relationship authenticated. Go 1.26.4, Linux AMD64,
CGO enabled, Python 3.12.16. Nothing was pushed or merged, no tracked
source was modified, and no timing measurements were taken.

| Gate | Observed result |
|---|---|
| H7 and H6 | PASS, exact candidate, race=0 |
| H71 differential process pairs | 8 PASS; negative output control detected |
| H7 SIGINT, ALTAR shutdown/rebind | PASS |
| H7 named integrated checks | 14 each at CPU=1 and CPU=4 |
| H68 named domain/cost/effects checks | 21 PASS; decoy substitutions rejected |
| Full ordinary regression, vet and build | PASS |
| H66 process cases | 12 PASS |
| Generated replay seeds 0–255 | 256 distinct, 8 ceiling refusals, 3,584 comparisons |
| Generated replay seeds 256–4351 | 4,096 distinct, 185 ceiling refusals, 57,344 comparisons |
| Generated total (disjoint seed ranges) | 4,352 seeds, 193 ceiling refusals, 60,928 comparisons |
| Historical H62 baseline/candidate process comparisons | 96 exact |
| Supplemental canonical/Runic process pairs | 7 exact and four expected changed missing-WORK diagnostics |
| All paired process comparisons | 103 exact, 4 intended changes, no unexpected divergence |
| Actual Runic live budget refusal | PASS |
| Actual Runic live SIGINT | PASS, exit 130, C1-R018, zero output |
| Final source tree, clean checkout and executable hashes | PASS |

Terminal result:

```text
SIC_INTEGRATION_II_LINUX_PROCEDURE_PASS e8c118f2e8ffba2c1f664214bd94b00d08883cb2 ebbba06b334db4eb73450c41c98d80c839313693 (not physical Fold evidence; race not run)
exit_status=0
mode=linux
```

This is an actual Linux execution of the three runnable procedure files
(`fold.sh`, `verify_generated.py`, `process_parity.py`); their bytes
remain unchanged from the successful execution. The final README,
summary and final public manifest were completed afterward and their
manifest verification separately checked. Raw logs and raw evidence
checksums are retained privately for review; no machine-local paths,
process diagnostics or incidental host identifiers are published here.

Counts are bounded deterministic evidence, not universal program
equivalence. This replay deliberately did not duplicate the prior
GitHub Actions Linux race run. Android execution and Android race
detection have not been performed by this procedure-validation run.
No physical-device or performance result is claimed.
