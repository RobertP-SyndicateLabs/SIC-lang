# Three renewal research tracks: physical Android ARM64 correctness

## Exact scope

The three independent research packets at `95d221c0c5bcdc03c213d1047d2f446486e5e667` (tree `999b5a8c43e2f1d3368fcfd880a82dfa65d41062`) were reproduced on the maintainer's physical Galaxy Fold on December 31, 2026, with Go 1.26.4 Android/ARM64, CGO enabled, and Python 3.13.13. Each packet reconstructs its own candidate from maintained Integration VIII `00141f30c62c8296606b12af1a67ad30ace3f3a6` (tree `74dce856804b7e7d916855a3ef7adc803350f65b`). The maintained documentation-only successor is `5e346d7125f367e3ea2890ce1bf01167160fb0c1`, tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`; no research candidate was merged or activated.

| Packet | Reconstructed candidate commit | Tree |
|---|---|---|
| FRESH.8 | `e08ede2312c6e9ec75f4db4a9df275a645a984fc` | `66c2987d1c2524598acb230fc1810d02aaeeef14` |
| LIVE.1 | `57301bd9256d2c019fc23d198fdd5b75cb82648b` | `0c15954c2ac8778e2d3e67f73c6cf8f872f62256` |
| Renewal journal | `4a03573c46d61c3bf45b69179fdf6c59f908d1cb` | `57f126aded7949cddbd8b47cc55035adad10f0f1` |

H68 and H7 automated qualification passed on all three exact revisions (`race=0`). Each packet's terminal reproduction marker passed. All 140 publication manifest checksums were previously verified against the published tree. The private device archive was received intact (70,629 bytes; SHA-256 `4c62ceaa8ac6bc172a55ce6aafcd2b5995c458385b41c45f821d91a5591044e4`), and all 12 internal manifest checksums verified. The raw archive, device paths, memory values and acceptance timestamps are intentionally not published.

## Device results and independent evidence replay

| Track | Correctness witnesses |
|---|---|
| FRESH.8 | 792 exact budget cases; 975 paired cases and 2,048 generated pairs; 54 full-domain cutoffs, 24 lifetime and 12 capacity cases. Both all-false and all-true variants exhaust the same 1,024 logical slots at 13,321 charges. |
| LIVE.1 | 98 budget cutoffs; 75 retired-reading pairs; 32 readers claim 142 unique sequences. First telemetry frame before completion with actual memory; signal cancellation; blocked/partial writer counterexamples reproduced. APP.4 historical route replay: 82 measured observations across five cases. |
| Renewal journal | 32,768 accepted records in 256 chunks, 16,384 generations, 425,977 cumulative charges, bounded 128-record pending buffer; 75 budget and 13 slot cutoffs. Actual CLI 2,500 cycles, 5,002 events, 65,019 charges; six archive-oracle controls; signal, ownership, and prior cap checks. |

Root-side replay of the private FRESH.8 witness streams with the published Python oracle matched 792 balanced and 792 one-sided rows, including 99 cutoff diagnostics. The LIVE.1 normalized CLI result matched the published reference byte for byte; the APP.4 oracle independently validated all 82 measured observations, decisions, generation/deadline ordering and completed logical counts from the supplied device records. Journal CLI summary arithmetic (five cases) was recalculated and terminal oracle/negative-control markers verified from the supplied logs, not re-execution of the raw journal chunks; those chunks were not included in the private archive. All three AIC process streams (175 rows each) were byte-identical to their published Linux counterparts.

| Packet | AIC process stream SHA-256 | Device binary SHA-256 (not a cross-platform equivalence claim) |
|---|---|---|
| FRESH.8 | `b5c7e27242474f9c07ffc7511714bee3f6ba78a3db731e537209aa46b89bb79d` | `ad588550becc770e34cf10a6f7ba34565f26145bc33a1add92a8b069d05d86f3` |
| LIVE.1 | `9bde720df5ca646b4d223b9b55056e68a9b6412e8db099446055b0904787ff14` | `ab15c64f634afda370fde0d9686bd29c159486532d78ca72e4b93b3c3d6e9757` |
| Renewal journal | `fea89644cf7ccc5e125b67be0caaece55ec2adb12e449f5a5aa6547c1ecea91b` | `789e14668832ea405170e09c40c8f0ad0d8ab7e8946e31fe8b627b7dcb53cd17` |

## Limits

Android race, Linux-only source mutants and journal-specific Linux kernel/file/receipt fault controls were not rerun on Android. Python JSON Schema validator was unavailable on Android; the separate Linux schema and race evidence remains in each packet. This is correctness reproduction on three independent bounded candidates, not performance, a combined candidate, production activation, arbitrary durable exactly-once publication, or externally received fresh action authority. The LIVE.1 owned claim boundary is not the arbitrary sink delivery boundary. FRESH.8 silent slots must reserve equivalent logical charges and capacity; combining with live or journal outputs requires independent qualification of logical retirement, transfer scheduling, failure and lifetime boundaries. No external actions are authorized.
