# Integration VIII corrected physical Fold qualification

Maintainer-supplied physical Android ARM64 replay, 2026-12-31.
Corrected PR #14 head 6e270c615eb866539f1cf55f7fddee55d2783f43,
tree 74dce856804b7e7d916855a3ef7adc803350f65b, 23 paths against main
540cd017fc7090c27f6e1944537b5027230982f7. Research packet
8d9d7059f1fb2e394d1134b2501da21f46738e40.
Go 1.26.4 Android ARM64, CGO=1, Python 3.13.13.

Disposition: PASS. The complete pinned harness returned
SIC_VIII_CONTEXTUAL_FOLD_CORRECTNESS_PASS and wrapper returned
SIC_VIII_CONTEXT_FOLD_EVIDENCE_READY. Original main and PR are preserved;
this report supersedes the original Fold result only for the corrected
tree.

## Private evidence reconciliation

Original uploaded archive: 35,909 bytes, SHA-256 calculated on receipt
071b5a2a675758f99460e7aff1bea24b87e9979b7261982dcee8bbe539b5d89e.
All 11 internal manifest-listed checksums verified. Exact candidate,
research publication and platform markers agree with the supplied console
transcript. Both executable hashes agree with the transcript. No claim
of independently operating the device. Device paths, real memory readings,
timestamps and original private logs are not published.

- 144 maintained-main cases passed; all 144 original PR cases failed
  with expected OBSERVATIONS after RENEWING; 144 corrected cases passed.
  All 144 actual CLI/AIC comparisons passed; invalid same-line clause
  continued to refuse. Existing multiline renewal and four malformed
  controls passed.
- FRESH.7 oracle independently rerun on supplied focused log:
  98 budget cutoffs, 75 pairs, 19 admission refusals, five mixed events,
  two action-lifetime/cancel controls, 32 concurrent invocations,
  three actual waits. Supplemental 294 paired cutoffs, 1,024
  changed-sample pairs, and 1,301 generations with one recorded event
  passed. Full ordinary H7/H68 regression on exact candidate; race=0
  on Android. Vet/build passed.
- Corrected AIC process stream byte-for-byte identical to Linux:
  SHA-256 7d59794a50fe864915400a819a8ab9d826e253db238251f6f017a6b30e86995e.
  118 comparisons, 57 malformed/stale/unsupported controls, 165/165
  historical normalized rows. Optional jsonschema unavailable on Android.
- APP.4 independent Python oracle rerun on private fixtures and real
  normalized outputs: seven deterministic cases/91 observations and
  five real cases/82 observations. 98 exact budget cutoffs,
  12 oracle mutation controls, five refusals, 70-renewal case with 1,839
  steps and 142 records; cancellation 130 retained three historical
  events without completion. APP4_FOLD_CORRECTNESS_PASS.
  No actual external job executed. Android race not run.

Linux required GitHub run 52987759997 tested merge
eb3fbb7de86e5d2f2e958f023d19d0d0f3bca800 with the identical tree;
actual H7/H68 logs record race=1 across five packages. Corrected local
Linux qualification, schemas and 11 planted faults are in the correction
packet. The original Interop.2 and FV.1i baseline results remain
independent; no change or new claim is made for them.

No merge authorization follows from qualification. Canonical remains
default and Runic explicit. The new preview remains bounded, with
historical simulated recommendations rather than live action authority.
