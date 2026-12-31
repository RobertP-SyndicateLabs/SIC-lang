# Four capability research packets — physical Android ARM64 correctness

Publication: `99a3d38c6e5e40ee9eb039e602c1561c0e539acb` (tree `f53c4e353680f6ce2d9a48129acc05381894a6ca`).
Maintained base: `5e346d7125f367e3ea2890ce1bf01167160fb0c1` (tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`).

Physical Galaxy Fold, Go 1.26.4 android/arm64, CGO_ENABLED=1, Python 3.13.13. The supplied transcript records four successful pinned reproductions. No performance qualification, Android race run, source mutant replay, or Linux-only process-fault replay is claimed. The optional JSON Schema validator was unavailable on Android. The prior Linux qualification is separate.

| Campaign | Candidate commit | Candidate tree |
|---|---|---|
| CONVERGENCE.1 | `63670bc90efc6d84542aeeae9004a2a551b99bc1` | `308197f0a6b6805dd849dcc7abce99bfcc4ef0b6` |
| APP.5 | `1266b471247fdc0390bb869e43eb02a79ed31f8e` | `5234dd32d93d63fd0febd184fe36a746dcfea4b6` |
| COV.4 | `2eaefab9e28bcbe50ccc5c13dc95c0fc262736c6` | `84ad7987e6445482b8b048c407fa1b44b7e7d8b3` |
| SYS.1 | `35ca5729393a4b06e3e2736ad50ef6b78b91116f` | `4ec44da1fb9ea26f61828c9d3e9c228678dae9d9` |

All H68 and H7 automated gates report PASS at their pinned candidate identities (race=0, review pending).

## Evidence authentication

Private uploaded evidence: 68,003 bytes, SHA-256 `809ffdbb5d7ebabd8082e5e92771dec69c50beda5aa7c9592794d294869aa1b5`. All 22 manifest-listed files verified, with exact manifest coverage. Private logs, physical values, device-local paths and raw timing records are not reproduced here.

| Campaign | Device-built executable SHA-256 | AIC process-row SHA-256 |
|---|---|---|
| CONVERGENCE.1 | `1070b6ed943abb0acc1df2d4910fb762b8b2f9e54aea8dcbcc3d40098640930c` | `ef25f44ba8525477771307dbec8bb2028280d4def86da745a298bbc1842122d8` |
| APP.5 | `676f666b7777ae21b75b881d1f2446de9e0f2c167bc98ca931189a2775404296` | `0f10c3190550d16dcec6e223dfb2913d506f639c2aa8f158d048177806784df3` |
| COV.4 | `82d1d57dccba179f50268690cdc7f998b4440bc0dc607b748f8ca6c806432b2c` | `6cb5da85dcba70363ff1c155f5a738da1c9b4f2a7aa72a998f2e6f44b7f520f7` |
| SYS.1 | `a52b0c9d122375a54068ecec72d050c7183ab6cb99bd56ffffd74aee0910dec0` | `94531f43f32754b433123c7fef2782605dc1b4c727ee30c69eddae091319b5db` |

All 705 archived process rows compared byte-for-byte to their published Linux evidence (175, 180, 175, 175 respectively). Replayed all four historical AIC comparison scripts against the supplied rows: 175 preserved per candidate, plus five APP.5 rows. Executable fingerprints are device-reported, not independently rebuilt from supplied binaries.

## Observed qualification scope

- CONVERGENCE.1: 792 truth/budget cutoffs, 384 logical schedule pairs, 72 source-level paired runs and 12 optional-transfer pairs. Equal logical slots and charges despite different visible histories: 1,202 slots / 15,619 charges; long run 5,002 slots / 65,019 charges. Actual waits, early claim, SIGINT prefix and old route refusal passed. Independent schedule oracle replay: equal rule zero divergences; visible-only reserve 192 and visible-only retire 272 divergences out of 384 pairs. Raw journal chunks not supplied for independent replay.
- APP.5: 519 decimal cases, 17 refusals; 256 collection pairs; 96 invoice datasets, 2,375 rows; 18 malformed data refusals with no partial stdout; 72 legacy-identifier CLI comparisons, 349 exact stream budget cutoffs. Device CLI oracle log byte-identical to published Linux log.
- COV.4: 18 source cases / 29,488 budget and cancellation prefixes; 128 generated manuscripts / 1,152 independent truth-model comparisons; 681 malformed records, 658 flow substitutions refused; 50 CLI matches, seven strict host negatives, ten capability exclusions.
- SYS.1: 3,584 numeric conversions, 1,024 full-octet observations, 1,280 collections, 56 width/range refusals, 14 invalid/resource cases, 24 contextual parity cases. Archived deterministic CLI rows byte-identical to published Linux rows. Exact structural budget and cancellation/ownership/provenance checks passed.

These are independently qualified isolated research candidates. Neither coexistence in one candidate nor production integration, public grammar adoption, general language superiority, real external actions, or automatic dispatch is established. Maintained main was not changed by this evidence collection.
