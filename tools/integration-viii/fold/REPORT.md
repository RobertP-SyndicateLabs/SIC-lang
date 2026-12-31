# Integration VIII — physical Android ARM64 correctness qualification

Disposition: PASS for the exact FRESH.7 preview candidate and dependent APP.4
application. Interop.2 and FV.1i separately reproduced against maintained
main; neither is included in the integration candidate.

## Identities

- Maintained parent: 540cd017fc7090c27f6e1944537b5027230982f7
- Maintained tree: 706d4c36c212d0002a614fd42e2e71036c7d95f9
- Research publication: 661f69044af23adbce6ae0a46e6d290f61efbc86
- Local deterministic candidate commit: 229fe5355a949979c978a0a75f1ca82d2d4b6184
- Candidate tree: 603e2c2d16d5d411e0c0fc5240f478191e3bf5af
- Candidate patch SHA-256: 9655bb85b8f970712695c9ffd392c68aa7c34b521954269914ba4a678ea652f1
- Exact changed paths: 22; no additional research adoption.
- Physical device: Galaxy Fold, Android ARM64; Go 1.26.4, CGO=1, Python 3.13.13.

The maintainer ran both pinned scripts from the publication on 2026-12-30.
The original private evidence archive (45,421 bytes, 28 manifest-listed files)
was supplied by the maintainer. Its SHA-256
eb8f6a0ed34b9e3c40cf0237af56fcfd04f297433246ef768762069323348008
matches the device transcript. Each internal checksum was independently
verified in the review environment. This public report omits device paths,
individual real memory values, timestamps of observations and private archive
contents. Public deterministic source and evidence are available at the
pinned research publication. The report is a reconciliation, not an
attestation of independently operating the physical device.

## FRESH.7

Exact candidate commit and tree reconstructed; focused tests, H7/H68 (race=0),
five-package ordinary regression, vet and CLI build passed. Independent
oracle: 98 budget cutoffs, 75 paired cases, 19 pre-input refusals, five mixed
events, two action lifetime/cancellation controls, 32 concurrent invocations,
three live waits. Supplemental tests: 294 paired opposite-branch budget
prefixes, 1,024 seeded changed-sample pairs, and 1,301 generations with only
one recorded event. The 1,024 historical-event bound is not a renewal cap.
Three six-second waits yielded four generations, eight accepted historical
events and 97 logical steps. Full-domain signed 65,536-bit division and
totality, contextual words and explicit route refusals passed.
AIC: 118 exact CLI comparisons (40 accepted, 78 canonical refusals), 57
malformed/stale/unsupported controls; all 165 historical normalized rows
unchanged; process stream byte-identical to Linux.
Android did not run race or evaluator mutants; jsonschema was unavailable.
The published Linux packet separately supplies schema and mutation results,
ordinary H7/H68 and full five-package race qualification.

## APP.4

Same candidate tree. Seven fixture cases, 91 observations, 180 historical
records; 98 budget cutoffs, four real execution profiles and one live
cancellation case. Real profiles: 3 six-second cycles (4 observations,
8 events, 97 charges); 3 one-second cycles (4, 8, 97); zero cycles (1, 2, 19);
70 cycles (71, 142, 1,839). Cancellation status 130 preserved three
previously accepted historical events without completion. In total, 82
real observations and 163 accepted historical records were independently
checked. Twelve oracle mutants caught; five admission refusals passed.
The independent APP.4 oracle was rerun on the private fixture and real
normalized observations. No actual external job was started.

## FV.1i (research only)

Two manuscripts, eight WORK instances, 464 physical numeric records,
4,176 rejected field mutations, 83,043 governed comparisons:
41,833 budget refusals, 670 host cancellations, 40,491 source cancellations,
28 successes, one numerical ceiling refusal, 20 zero-divisor refusals.
Fourteen CLI comparisons; five decoded artifacts matched published hashes.
Lean and race replay were not performed on Android.

## Interop.2 (research only)

35 manuscripts, 1,580 records; 74,798 native/source-oracle outcomes and
74,798 per generated Python and Go target, 149,596 foreign comparisons.
1,414 ordered trace rows, 36,748 events, 770 malformed wire requests,
320 static artifact mutations, 22,930 malformed/stale certificate refusals.
Published artifact source and deterministic streams exactly reproduced;
qualifying logs and five artifact fingerprints independently compared.
The baseline five-package tests, vet and build passed, 105 CLI observations
matched. Android race not run.

## Preservation and scope

All eleven deterministic evidence fingerprints (AIC, five FV.1i and five
Interop.2) reconciled exactly with published evidence. The FRESH.7 and APP.4
independent oracles were also rerun on the supplied transcript/fixture
evidence. Both final physical pass sentinels were present.

FRESH.7 remains an explicit bounded renewal-preview candidate.
Canonical default and both explicit Runic routes are preserved. Renewal
manuscripts are refused by the ordinary execution routes; no automatic
dispatch or external action is authorized. The recorded outputs are
historical simulated recommendations, not current action authority.
No performance claims, live AI calls, production activation or merge
authorization follow from this physical correctness report.
