# Integration IX and SYMBOLIC.2 — physical Android ARM64 correctness

Publication `8bdb2049ae6ec65f75f7583733763ce3400c2c35`, tree `e1d83f9a23265fa59a0e6501a5cf411adfcbefe0`. Maintained base `5e346d7125f367e3ea2890ce1bf01167160fb0c1`, tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`.

Physical Galaxy Fold, Go 1.26.4 android/arm64, CGO_ENABLED=1, Python 3.13.13. Both pinned reproduction wrappers completed end to end, H68/H7 race=0. Android race, Linux-only source mutant and process fault tests, optional JSON Schema validation, and performance measurements were not run on this device. Linux qualification is separately documented in the research reports.

| Campaign | Commit | Tree |
|---|---|---|
| Integration IX | `a920d27421c109dbca5c9207af1ec9745ef27f18` | `6bb65da851e4101eb687f0329e5c894696f5fa95` |
| SYMBOLIC.2 test-only overlay | `5e346d7125f367e3ea2890ce1bf01167160fb0c1` | `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced` |

Private uploaded archive: 124,319 bytes, SHA-256 `51a07237c6bae2fdc8837567ef6ae88686c81e52a416635bdc1a97a65446ee54`. All 23 manifest-listed files verified, with exact manifest coverage. Raw logs, physical readings, timestamps, and device paths are not reproduced.

| Evidence | SHA-256 |
|---|---|
| IX device binary | `bd4d489f768abd5988d8b150f1235e7a151d34f217f9b81925d8f7dac7ecf839` |
| SYMBOLIC.2 device binary | `bc1d00138579bd939babdc413a6798ce3740c7ef42a11504b3a101734c90ff04` |
| IX AIC process rows | `1973dd4a2397c232f3d2f43c110218f3e10f6da9c42105d8da17d5f98c0685bb` |
| SYS.1 deterministic rows | `ceb90424d4343bd86b12232e87358665297866e24c3ef11a77a9f832beb9adc7` |
| SYMBOLIC.2 wire evidence | `ee760a32f2b9df1e92c3044c0cba2429c93af875ddf68b2c038c69c3d77acec3` |
| SYMBOLIC.2 oracle log | `c2e44d4aba577da45c7af7a15d39980fe396238223a83d1176ca1e8e8d6b0462` |

Device binary fingerprints are device-reported, not independently rebuilt from uploaded binaries. Both publication manifests independently checked using fresh remote archive. IX 180 AIC process rows, APP.5 full deterministic oracle log, SYS.1 deterministic rows, SYMBOLIC.2 compressed wire evidence and oracle log matched published Linux bytes. Independently replayed all four prior AIC comparisons (700 repeated historical rows exact after three identity fields normalized; five prototype source changes retain outcome identifiers). Independently inspected 148 adapter records: 138 reference comparisons matched and ten independent oracle cases without direct frozen comparison, zero recorded mismatch. The adapter operates only on generated test fixtures, not the runtime.

IX reported 1,512 inherited and 213 additional contextual comparisons, 49 expression pairs and 886 budget/cancellation prefixes; 40 protected refusals, one stale refusal, 30 malformed/alias refusals and all 39 previously valid compact spelling controls rejected. Existing JSON forms and prior CLI oracles passed. Raw journal chunks not supplied for independent replay.

SYMBOLIC.2 reported 64 actual manuscripts, 192 roundtrips, 6,336 full fingerprints, 3,072 malformed/stale controls, 576 lossy encoder refusals and 22 header/metadata refusals. Independent Python decoder replay on device evidence confirms 18,234 records, digest `bd73241c168cf267f0d2f4aaa8f2e6f2ef08ab8206811832276d464424f68660`. Compared all 64 packed wires and source/record field snapshots to prior SYMBOLIC.1 exactly.

This report authenticates supplied physical evidence, not a new production activation. Independent review, controlled PR and separate merge authorization remain required. No external I/O authority, source-free admission, automatic route selection, broad language superiority or physical performance claim follows.
