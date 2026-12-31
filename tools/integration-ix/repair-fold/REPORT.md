# Integration IX repair — physical Android ARM64 correctness

**Status: PASS (physical Fold correctness only).** This record accompanies the [corrected Linux qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/dff826d3035ef6c886dfb8e802963724bb9be4d9/tools/integration-ix/repair/REPORT.md).

| Identity | SHA |
|---|---|
| Research publication | `dff826d3035ef6c886dfb8e802963724bb9be4d9` |
| Maintained base | `5e346d7125f367e3ea2890ce1bf01167160fb0c1` |
| Previous reviewed PR head | `61604021d47bc99456a26266ece0d9d804ffe488` |
| Corrected reconstructed commit | `31fa423ec61a14fc4fa3ab87e972457bd947fc22` |
| Corrected exact tree | `0ba90bf28df4f0129e211b371dc56841a6611012` |

Executed on a physical Samsung Galaxy Fold in Termux, Go 1.26.4 android/arm64, CGO=1, Python 3.13.13. The pinned reproduction rebuilt the base, original review head and corrected candidate, verified 123 repair packet checksums plus prior packet manifests, and passed the exact-tree checks. The corrected candidate binary hash was `947c882fcff5589776ed29b6da298a6747eb35f76eca3d4485c5035420eddb06`.

## Reproduction results

- H7/H68 all-package ordinary correctness PASS on corrected commit, race=0.
- Contextual compatibility: 576/576 maintained, 288/576 original review head, 576/576 corrected.
- Actual terminal telemetry: last alert and DONE both visible in 0/40 original, 40/40 corrected runs. Writer failure and blocked-reader witness PASS; real waits, SIGINT prefix and existing route/admission controls pass.
- Sacred grammar 49 pairs/886 prefixes; 39 formerly accepted compact aliases refused. All focused compiler tests passed.
- 148 adapter rows, 138 successful reference matches, zero mismatches. APP5 CLI oracle byte-identical to published reference. SYS1 109 exact process rows byte-identical to published reference: SHA-256 `ceb90424d4343bd86b12232e87358665297866e24c3ef11a77a9f832beb9adc7`. SYS1 numeric oracle 3584 conversions, 56 width/range refusals; 1280 collection comparisons.
- AIC 123 exact CLI comparisons, 57 negative controls, 31 static identities, 35 source fingerprints. All 180 corrected AIC rows byte-identical to Linux (`ba19b926e87a69291d33c3ddc692d0e3019223f94f2358d2610a2800fb1a3b3d`). Independent replay of prior IX: 180 exact after identity normalization. Four prior packets: 700 historical comparisons exact, five intentional prototype source changes retain outcome identities.
- Final reproduction markers: INTEGRATION9_REPAIR_REPRODUCTION_PASS, IX_REPAIR_FOLD_CORRECTNESS_PASS, SIC_IX_REPAIR_FOLD_CORRECTNESS_PASS.

## Evidence validation and limitations

The maintainer supplied a 40,307-byte private archive (SHA-256 `5c31ece52853a4a0e04e2e854e6c3df56d3666f72921a65d3ce1d450152ecd09`). All 26 manifest-listed files and manifest coverage were verified, exact AIC and SYS1 fingerprints matched, compatibility/terminal results and APP5 oracle were compared byte-for-byte to Linux, historical AIC and adapter counts independently replayed from the archived rows. Raw logs, device paths and measurements remain private. Public evidence is this normalized summary only.

The physical run explicitly omitted Linux race, mutation and process-fault checks; schema validator was unavailable on Android. Linux evidence separately qualifies those checks. This is correctness evidence, not a performance claim or general guarantee of output delivery. No production activation or merge is authorized by this report.
