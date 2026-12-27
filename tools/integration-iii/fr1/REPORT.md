# FR.1 maintained integration candidate — Integration II base

**Disposition:** separately prepared correctness candidate; not merged, not
activated, not combined with COV.1. Review and physical reproduction remain
separate gates. The original FR.1 isolated candidate was physically qualified
on Android ARM64, but these results are for the new Integration II base and
do not imply that the rebased tree has itself run on Android.

## Exact identities and bounded change

| Item | Commit / tree |
| --- | --- |
| New maintained base | `30230221b2756b8c6f06f5acd48bf062596802d5` |
| Base tree | `2f9f266fabee4aeafc204e3889376724c6423269` |
| Local candidate identity | `3976de4b211b28e3e9b34e25bf2b4ac74aa2e94d` |
| Complete candidate tree | `1fa68decff73cd8cb98781de52943d3103348fb7` |
| Historical public FR.1 overlay | `ccbd3c1444903e63e2e4714975e95bd0de376fdf` |
| Exact historical patch SHA-256 | `52f83d7a4d8fc6cecd40e1fbb848483eb6cb57ffb6bdff3ab3131c771461cfc2` |

`FR1-INTEGRATION.patch` is byte-for-byte the historical approved FR.1 patch,
not a rewritten implementation, and applies without conflict to Integration
II. The seven changed paths and exact new hashes are listed. All six PR #3
paths (CI, generated differential, selection/diagnostics, documentation) are
byte-identical to the new maintained base. No other paths differ. All 53
diagnostic codes are retained. The public candidate tree identity is fixed;
the local reconstruction commit can differ.

This allows explicit `TEXT(FRACTION)` to realize normalized exact ASCII
`n/d`, including `0/1`, `3/1` and `-3/4`. Ordinary TEXT transports as
JSON strings; this does not add an implicit or native JSON FRACTION domain,
approximate decimal coercion, inverse conversion, public grammar, canonical
default change, Runic dispatch or novel protected-domain authority. Retained
fraction values are normalized and bounded by canonical constructors.
Existing source diagnostic and runtime resource, ownership and cancellation
paths are preserved. No general timing/noninterference or arbitrary raw-pair
import claim. Private deliberate guard-omission controls from the original
FR.1 research are not copied or rerun in this public procedure.

## Exact CLI comparator adaptation

The historical FR.1 process corpus has 134 comparisons. The new main already
contains the qualified PR #3 missing-WORK correction. Only four expected
rows (host-selected names Missing, compute, empty, and line break) have been
updated in BOTH baseline and candidate lanes to their previously qualified
exact diagnostic. No new exemption or wildcard. All other historical expected
rows are unchanged, including the source-CHECK precedence case. The same
134 comparisons continue to require 132 identical and exactly two
intentional `TEXT(FRACTION)` admissions relative to new main.

The first attempt passed every parsed status/stdout/stderr value and stopped
at a strict byte comparison because the four adjusted fixture dictionaries
were serialized in a different JSON key order. The exact row values were
independently checked identical; only serialization order was corrected in
the derived expectation generator. No runtime or candidate files changed.
The final runner requires a byte-identical match to the newly derived
expected rows. Original archive bytes and derivation are retained.

## Qualification (Linux AMD64)

The final complete public procedure passed on native Linux AMD64, Go 1.26.4
(CGO enabled), Python 3.12.16. The actual reconstructed local commit
`06c4d87d37a753214cd5e29e342a9a70526c89d2` has the exact candidate tree and
exact Integration II parent.

| Gate | Outcome |
| --- | --- |
| Exact source and patch | original patch bytes identical; exact tree reconstructed; seven changed paths, all six PR #3 paths unchanged |
| Diagnostic identities | exact same 53 codes; retained inventory and registry check passed |
| Independent exact FRACTION oracle | 1,308 cases / 1,117 inline / 191 expanded; 2 maximum 39,460-byte cases |
| Exact transport/refusal witness | 18 subcases passed |
| Charges/cancellation | 4 budget cutoffs; 6 mutation polls; 7 cancellation prefixes |
| Protected preservation, ownership/provenance | existing synthetic refusal and ownership gates passed; no broader confidentiality claim |
| Concurrent ownership | 32 independent executions and 64 CHOIR captures |
| CLI process parity | all 134 exact records byte-identical to derived expected; 132 unchanged, 2 intentional admissions |
| New-main selection diagnostics | both exact compiler/API and actual CLI gate passed |
| Generated differential | 4,352 distinct seeds, 60,928 comparisons; 193 expected INTEGER ceiling refusals; full seed inventory independently verified |
| Live Runic | budget refusal and actual SIGINT cancellation passed |
| H71/H7/H6 | all eight H71 paired checks and its negative, live signal/rebind, 14 named checks on CPU1/CPU4, 21 named contracts and decoys passed |
| Maintained Go qualification | full ordinary suite, vet and build passed; H66 12 process cases passed; entire Linux race suite passed |
| Runner exclusions | non-Android Fold invocation, wrong pin, and output inside source checkout each refused |

No hidden failed gate was converted to a pass: the only initial runner stop
was fixture JSON serialization order (see procedure-reconciliation.txt).
The full exact replay followed the corrected expectation generator and
completed `FR1_INTEGRATION_REPRODUCTION_PASS platform=linux/amd64 race=1`.
Generated test logs are retained losslessly compressed; other deterministic
outcome records are exact copies, while temporary executable source paths in
the live-run and aggregate report are redacted. The timings are test
durations, not performance measurements. No publication or merging has
taken place from this preparation workspace.

## Reproduce independently

Requires Git, Bash, Go 1.26.4, Python 3 and local build tools; use a complete
authenticated public checkout containing the maintained base commit and
the exact research publication pin. The packet does not require executing
on the maintained checkout. Supply a new output path outside the checkout.
The Linux runner reconstructs the candidate from the pinned base via local
Git fetch, validates the full tree and all changed/unchanged path hashes,
rebuilds binaries, runs both deterministic CLI lanes and all named gates.
The procedure performs no remote writes, installation or source changes to
the supplied checkout.

Once a research publication carrying this packet is pinned to an exact
commit, a physical Fold reproduction can use:

```bash
PIN=REPLACE_WITH_EXACT_REVIEW_PUBLICATION_COMMIT
test "$(git rev-parse HEAD)" = "$PIN"
W="$(mktemp -d "$HOME/sic-fr1-integration-fold.XXXXXXXX")"
bash tools/integration-iii/fr1/fold.sh "$PWD" "$PIN" "$W/results"
echo "REPORT: $W/results/report.txt"
```

The packet path above is the proposed publication path; if the packet is
mounted outside the checkout, use its actual fold.sh path instead. The wrapper
rejects Linux, non-native Android or the wrong Go version; source pin must
match, and existing destinations are refused. Android race is excluded.
The final terminal marker is
`FR1_INTEGRATION_ANDROID_ARM64_CORRECTNESS_PASS (race not run; no performance qualification)`.
No Android performance trial or merge is authorized by this marker.

Retain local full evidence and report only its reviewed public-safe
contents; exact raw incidental host paths are private. The published runner
records a complete local report, exact outcome logs and binary hashes.
