# APP.2 - physical Android ARM64 correctness reproduction

**Disposition: PASS for the exact bounded native JSONL streaming candidate.**
This report records the Creator's physical device run on 2026-12-29 and
subsequent reconciliation of its private evidence archive. It is correctness
qualification, not a performance measurement or merge authorization.

## Identities

- Published research checkpoint: `5b47f796f49c5df316ea0609b894fb451d7baee4`
- Publication tree: `2f535cc57aa7d938ae25827fd52c3b1b7325558a`
- Maintained baseline: `b7e080f0e00a842ed3f044d5045fb80a47498fb8`
- Baseline tree: `bacfb164c2b359230796e18a3aff9630d65ecaa2`
- Reconstructed candidate tree: `061be9dad4c4bc05a8d6c5d84186b3197f8ff57e`
- Toolchain: Go 1.26.4, Android ARM64 (physical Galaxy Fold, Termux).
- Candidate patch SHA-256: `e94ead0111e4d5e2a65f9157d74f3f83b734d65ea912b02cf91dad63f462940f`
- Built candidate binary SHA-256: `9cd8aeac9017f485a6d1bc56c464a1d2fa46b79af56a62a6726ab5fbdb811d8b`
- Decoded input SHA-256: `2ab1a9eb518a6da1706f53ee38b5a8840600629347adb94020aa631beeb13af8`

The pinned reproduction wrapper verified all 18 research manifest entries,
reconstructed and checked the exact candidate and baseline tree identities,
built the candidate, passed the full ordinary Go regression (four packages),
vet and focused stream qualification. The wrapper completed with
`APP2_REPRODUCTION_PASS` and `NON_LINUX_RACE_NOT_RUN`. The outer device
procedure checked the candidate tree again and completed with
`SIC_APP2_FOLD_CORRECTNESS_PASS`. Android race detection was not run;
Linux race evidence remains separate.

## Actual execution and controls

| Qualification | Result |
|---|---:|
| Native file and stdin audit | 32,276 records each |
| Decoded bytes | 18,109,432 |
| Independent exact case groups | 24 |
| Logical charges (direct API) | 19,651,541 |
| Ordinary successful CLI processes | 4 |
| Refusal CLI processes with empty stdout | 26 |
| Live SIGINT/SIGTERM cancellations, status 130, empty stdout | 4 |
| Strict malformed/boundary negatives | 38 |
| Positive strict boundaries | 3 |
| Pre-input admission refusals | 10 |
| Independent concurrent stream invocations | 32 |
| Budget/resource/domain subtests | 10 |
| Deliberate manuscript defects caught | 2 |

The exact audit summary was reproduced by each native input route:

```
EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32
```

The two planted defects were omitted exact row shape and omitted outcome
agreement. Both were detected. One real cancellation supplied the entire
valid input while withholding EOF and emitted no result. The generic
summation example produced `9007199254740986` exactly.

## Private archive reconciliation

The supplied raw archive was inspected privately: seven manifest-listed
regular files and the manifest were present; all seven checksums passed.
The archived identity, full regression and focused records, CLI results,
API count, mutation results, completion markers and the original terminal
return were consistent. All three raw deterministic streams were compared
byte-for-byte against the published Linux counterparts:

| Stream | SHA-256 (same on Android and Linux) |
|---|---|
| `cli.jsonl` | `5b31454768d83e3421e295e2c690818e617674e78f45860d47e040f8e319ad4c` |
| `api.txt` | `a1f16627c3d23b6dc160ede1a85238129c5dc2a3f9abc40fc98774af83ba3cab` |
| `negative.txt` | `a35a396730c90bf9cf633069d5ae9f0cdb5086b3ca353ab2503fca7b90d30e3b` |

Private device paths, archive identity and raw device logs are not published.
The archive contains a recorded binary digest, not the binary itself; this
is evidence reconciliation, not independent attestation of physical hardware.
No speed, universal security, or unbounded I/O claim follows. The explicit
stream profile and its finite budgets, effect exclusions and cooperative I/O
limitations are unchanged. Canonical `sic run` and both opt-in Runic routes
remain unchanged. Only the exact eight-path candidate is proposed for
Integration VI; unrelated research remains isolated.
