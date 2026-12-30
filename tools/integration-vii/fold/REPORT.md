# Integration VII — Physical Android ARM64 correctness qualification

## Disposition

**PASS — exact physical Samsung Galaxy Fold / Android ARM64 correctness reproduction.**
This publication is evidence for a controlled integration candidate. It is not a
merge, deployment, benchmark, race qualification on Android, or general release.

- Research publication: `d3e0f189a1024f0bd3477c704fbc11c114c96cf1`
- Maintained base: `f9963d434850457e7fa5917676a0bee28cb27471`
- Base tree: `061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`
- Exact combined candidate tree: `754e0a54c82943287dc7c3504373f48e0d8f220a`
- Device-local reproduction commit: `a6cd92c4239e01074b4a5179e5ffdfb7d80500b1` (not a public branch)
- Combined patch SHA-256: `82f603dec1942beb90a9b6642cd667d59a519f4b8972576b89527d3b9d814d19`
- Go 1.26.4 android/arm64, CGO enabled; Python 3.13.13.
- Native non-PGO qualification CLI SHA-256:
  `a14d4e54612d5d9df4394143e2760fc54522584982ea3b1adff4bdfe56ec5827`

The device procedure authenticated the prior published input packet,
individually reconstructed APP.3, COV.3b and AIC.1c, verified their
structured common-parent union and exact 32-path inventory, and independently
rebound the static capability descriptor. The tree was checked both before
and after qualification, including an unchanged working tree.

## Results

| Witness | Reproduced |
|---|---|
| Actual public catalog stream | 178 records, 9,454 bytes, 32,835 logical charges |
| Catalog magnitude bands | 145 / 31 / 2; maximum 7.500 |
| Catalog depth bands | 140 / 29 / 9; sum 10,187,887 m |
| Earlier Integration VI evidence audit | 32,276 records, 18,109,432 bytes, exact native file and stdin output |
| Collection oracle | 160 generated immutable union/key/value comparisons |
| Collection ownership and gates | 64 concurrent, 15 protected-payload-independent refusals, 4 wrong-domain cases, exact/excess limits and prefix polls |
| Compound guards | 1,152 generated cases; 1,190 oracle cases (1,183 success, 7 zero-divisor) |
| Budget/cancellation cross-prefix | 78,530 comparisons (41,788 budget, 1,816 initial host cancellation, 34,690 source cancellation, 228 success, 8 zero-divisor) |
| Wide INTEGER | 250 prefix controls, 65,536-bit boundaries |
| Nested admission/ownership | 220 rejected controls, 64 concurrent invocations, 15 live cancellations |
| Ordered traces | 2,891 comparisons, 109,011 events and 1,392 captures |
| Static CHECK comparison | 4,163 cases: 295 accepted, 3,868 refused |
| AIC actual process witnesses | 109 CLI parity cases (35 accepted, 74 canonical refusals), 56 malformed/stale/unsupported requests |
| Historical AIC parity | 153/153 and 132/132 prior observations preserved |
| AIC authority | 112 exact authority files, 31 static identities, 53 registry identities, 30 diagnostic source fingerprints |
| Coexistence | Nine exact same-source witnesses; five prior-route observations retained |
| Defect sensitivity | 14 detected/restored faults: five APP, five COV, four AIC |
| H7/H68 | All five packages, 21 named contracts, 12 H66 processes, both CPU schedules, signal/rebind and corpus controls |

Prior audit output:
`EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32`.
The source/manifest binding and full static-only AIC process rows retained
exact previously published Linux bytes. Direct schema validation did not run
on Android, as the script explicitly allowed when jsonschema was not
installed; the exact rows had already passed direct Linux schema validation.
Race was **not** run on Android; the separate combined Linux run passed H7/H68
with race enabled. No performance measurement or improvement is claimed.

## Independent byte reconciliation

The private evidence archive was independently received and verified against
its reported SHA-256 and all 26 internal file entries. All 18 deterministic
fingerprints matched the original Linux publication: 12 attached payloads
hashed directly; six larger raw files were verified by the pinned procedure
on the device and reconciled here using their reported exact digests, not
transferred again. Eight further compact outputs (reconciliation, AIC rebind,
COV recount and fault summary, AIC prior/historical/process/manifest) matched
the Linux publication byte-for-byte. The exact H7 result and all required
completion markers were checked. The original private device archive remains
private; archive location, device-specific paths and raw terminal packaging
details are not published.

The [combined Linux report](../combined/REPORT.md) and
[exact Fold procedure](../combined/fold.sh) remain unmodified. The
`deterministic.sha256` file records the verified fingerprints of the original
named output streams; some large files are retained on the device and in
prior published research, so it is not a checksum manifest of this folder.
`SHA256SUMS` covers this public report packet itself.

## Integration boundary

Only the exact common-parent 32-path tree is proposed for the controlled PR:
ordinary immutable Canonical/stream COUNT, KEYS, and shallow right-wins MERGE;
nested transient Boolean guards in the admitted acyclic INTEGER WORK profile;
and explicit offline local machine-readable capability discovery/static CHECK.
Canonical execution stays default; single and nested Runic, stream and AIC
remain explicit selections. No automatic dispatch, external AI invocation,
skill distribution, general translation/native code generation, formal
research activation or unrelated cleanup. Maintained main remains separate
until required GitHub Actions qualification and independent review succeed
and the Creator expressly authorizes the merge.
