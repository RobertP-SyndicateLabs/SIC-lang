# COMBINED.9 and SYMBOLIC.1 — physical Android ARM64 correctness

Publication: `c57120c9c5b59e10d9263ff07fd4a3747aaa78bb`, tree `33f74b785416223568376951ad2e3af3be1f268d`.
Maintained base: `5e346d7125f367e3ea2890ce1bf01167160fb0c1`, tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`.

Physical Galaxy Fold: Go 1.26.4 android/arm64, CGO_ENABLED=1, Python 3.13.13. Both pinned reproduction scripts completed, including exact candidate reconstruction and H68/H7 race=0. Android race, Linux source mutant and process-fault tests, optional JSON Schema validation, and performance measurements were not run on this device. Separate Linux qualification is documented in the original reports.

| Campaign | Qualified commit | Tree |
|---|---|---|
| COMBINED.9 | `1219ab135e218d38c89d2ed1af4ebe0a98c3bf57` | `b64d9d16487605540f2cf6ecbf97bcee15797261` |
| SYMBOLIC.1 (test-only overlay) | `5e346d7125f367e3ea2890ce1bf01167160fb0c1` | `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced` |

Private uploaded archive: 272,079 bytes, SHA-256 `bdcacf98b2ff21b4b641d009e35c4cfa22d4c9ca21dd166d96b7082edc5e21b6`; all 19 manifest-listed files verified with exact coverage. Private device paths, raw physical values and timestamps not reproduced.

| Evidence | SHA-256 |
|---|---|
| COMBINED.9 device binary | `ccac808eb47d5eaf5d6a756c097733e24ff03df596b48a8343ea3b182fe2bdcb` |
| SYMBOLIC.1 device binary | `524448b54120729a6e999fb1506f7f71db0f6d40999ba72b3e66b8984c8f3d16` |
| Combined AIC rows | `4c7d89afe9187daf76c1304dc91bcf5cce4d82f54535a6394f7a1adad77f2c76` |
| SYS.1 deterministic CLI rows | `ceb90424d4343bd86b12232e87358665297866e24c3ef11a77a9f832beb9adc7` |
| SYMBOLIC.1 compressed wire evidence | `e3e83ef322214e9a6975efc7f806626c6605e75509fd4a7f1959f814ac7082e7` |
| SYMBOLIC.1 oracle log | `9764e2c5b6fcf16dc444f931648b23ea4228a2c060d3da400c234f851a5d2de0` |

Device binary fingerprints are reported by the device, not independently rebuilt from uploaded binaries. Both publication manifests were rechecked from fresh remote archive. Combined AIC output (180 rows), APP.5 complete oracle log, SYS.1 deterministic rows, SYMBOLIC.1 compressed wire evidence and oracle log compared byte-for-byte to published Linux evidence. All 705 rows from the four separate prior packets independently normalize exactly to the combined output after removing only three intentionally rebound identity fields.

SYMBOLIC.1 reran 64 actual manuscripts, 256 exact roundtrips, 8,448 matching complete fingerprints, 4,096 malformed/stale controls, 768 lossy encodes refused and 22 additional malformed controls. Independent Python wire decoder rerun on supplied physical evidence verified 24,312 records and digest `6e301afe9b56a12580ed737c703579fb1ee3c7fffd1b967c1063c098d8bfef15`.

The supplied COMBINED.9 physical logs passed all four focused and CLI oracles, cross-family and cross-route controls, and the 1,512 contextual cases on both maintained base and candidate. Raw journal chunks are not provided for separate replay. No production activation, public grammar adoption, source-free admission, real external actions, broad superiority, or device performance result is implied. SYMBOLIC.1 is research only and uses unchanged source-bound admission.
