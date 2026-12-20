# Native Android ARM64 qualification, 2026-12-20

This is a transcription from the project owner's Fold, not raw timings or a
rerun on Linux. Research wrapper revision:
`c13e01b887a53706740548e286a325a10effd6b1`. Go 1.26.4, Android ARM64.
The owner used the pinned reproduction runner and substituted a focused
ordinary test for its Linux race test, leaving the remaining checks intact.

The generated, **enabled** overlay verified 20/20 file fingerprints and
retained all 53 diagnostic identities. It passed 36 exact comparisons against
the prior overlay, the full Go suite, vet, eight differential cases with
deliberate drift detected, and SIGINT/rebind. No Android race result is claimed.

Paired policy confirmation (23 blocks; positive means slower):

| Resident workload | Previous overlay | Hardened overlay | Paired change (95% interval) |
|---|---:|---:|---:|
| Validate and execute | 3.241 ms | 3.234 ms | +0.06% [-4.68%, +1.62%] |
| Reuse checked tree | 3.084 ms | 3.102 ms | +0.27% [-3.44%, +5.19%] |

Allocation counts were identical. The 19-block screen reported checksum
+0.26% [+0.08%, +2.60%]; checksum was not in the confirmation run. The timing
label "default" was a build layout, not the unset feature configuration.

Using the same test binary afterward, the owner confirmed the ownership test
failed its initial checked-plan assertion with all three switches unset and
passed with all three explicitly set. This was a fixture precondition, not an
observed default runtime mismatch. Neither run qualifies this directory's
maintained-source candidate on Android. No repeat of the research run is needed.
