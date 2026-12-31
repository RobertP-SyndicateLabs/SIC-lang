# SYMBOLIC.2 — lossless Runic metadata condensation

**Isolated research.** No new SIC grammar, public CLI, executable authority, or maintained source change. Base 5e346d7125f367e3ea2890ce1bf01167160fb0c1 / tree 18ce6cdb4f91b079b4c7078ee3719b30ebcfeced. Original SYMBOLIC.1 publication d35ee7cb86715ae376353e56d6a098c57542407c. This uses the maintained private v2 single named INTEGER WORK stream and exact source-bound `r3bAdmit`; original canonical source and file identity are mandatory. Not source-free admission, native code or broader execution support.

## Representations

The existing packed numeric lane is bit-identical to SYMBOLIC.1 for all 64 manuscripts, including complete record, constant, source binding and coordinate snapshots. New lanes retain all exact information; never allow unverified transport to execute:
- **delta**: every original six-coordinate span represented as independent signed zigzag varint changes relative to the previous span (initial zeros). Strict unsigned minimal varints, checked signed reconstruction in [0, MaxInt], no coordinate elision.
- **dictionary**: canonical first-use span dictionary. Tag zero defines a new span with all six absolute coordinates; positive one-based index refers to an already-defined span. Decoder rejects forward refs, duplicate definitions and nonminimal varints; dictionary bounded by record count. Original span index remains per-PC (as in packed) and exact six fields reconstructed.
- Both replace decimal literal bytes with canonical signed magnitude: one minimal unsigned varint encodes twice the magnitude byte length plus sign bit, followed by unsigned big-endian magnitude without leading zeros. Zero has exactly tag zero, negative zero refused, 8,192-byte ceiling. Existing integer constructor independently checks full INTEGER bound. Note gains combine both metadata and literal changes; this experiment does not separately isolate contributions.

All fields required by existing source validation (version/slots/parameters, source SHA256, WORK name, op identities and operands, record count, spans, constants) preserved; same 4,096 record/512 slot and gross 96 MiB bounds. Exact maintained decoder guards representability, and `r3bAdmit` regenerates/compares against checked source before any run.

## Correctness

64 real manuscripts, including full-width 65,536-bit positive and 1,024-digit negative. 192 exact roundtrips, 6,336 full canonical-vs-Runic execution fingerprints (value, diagnostic, position, budget/poll/cancellation/output), 3,072 malformed/stale controls, 576 lossy encodes denied, nine transport header controls and 13 direct metadata controls including negative delta, negative zero, leading-zero magnitude, nonminimal tag, excess length, forward dictionary index, duplicate definition. Independent Python decoder verified 18,234 original record snapshots and both coordinates against actual source, digest bd73241c168cf267f0d2f4aaa8f2e6f2ef08ab8206811832276d464424f68660. Prior packed evidence independently compared across all 64 rows; all prior field snapshots and packed bytes exact. No new runtime semantics.

## Size

| Lane | Wire bytes | Operation bytes | Metadata/literal bytes | With mandatory source and file |
|---|---:|---:|---:|---:|
| source only, including selector | — | — | — | 51,244 |
| packed | 81,300 | 8,219 | 73,081 | 132,096 |
| delta | 57,554 | 8,219 | 49,335 | 108,350 |
| dictionary | 46,110 | 8,219 | 37,891 | 96,906 |

Dictionary shrinks transport 43.3% vs previous packed and source-bound payload 26.6%. Delta shrinks wire 29.2%. Dictionary full wire is now smaller than original source text alone (49,196 bytes), but source-bound transfer is still 1.89x source-only. Do not claim otherwise. Decoded owned size estimate unchanged (504,184 bytes) across all lanes. Original source remains necessary and baseline source-only always has lower payload. Same 6,078 instructions.

## Measurements

Two seeded randomized five-block sessions, five workloads, four lanes (source, prior packed, delta, dictionary), four phases, 100 fixed invocations per row with three warmups and GC before timed region. 400 rows each, 800 total, same declared workload and exact outputs. 175 supplemental encode/full-roundtrip rows plus 24 post-GC heap batch observations (256 objects each). Co-tenancy and scheduling noise mean exploratory Linux results; no physical timing or general speed claim. Source decode-only CHECK versus numeric decoder differs in output stage; compare only transport decode across numeric lanes. Admission and fresh pre-produced paths still perform maintained source-bound validation. Prepared invocation same execution representation. Ratios are median of within-workload/block pairs, not ratios of cross-workload medians. Greater than one means faster.

| Phase vs packed | Delta session 1 / 2 | Dictionary session 1 / 2 |
|---|---|---|
| decode | 1.366 / 1.365 | 1.171 / 1.063 |
| admission | 1.016 / 1.043 | 1.120 / 1.138 |
| fresh | 1.136 / 1.053 | 1.117 / 0.996 |

Source-relative fresh ratios packed 1.293 / 1.435, delta 1.345 / 1.403, dictionary 1.413 / 1.430. Dictionary admission improves relative to packed consistently in this sample, but dictionary fresh gains did not replicate. Median allocated bytes per admission packed 70,433, delta ~62,160, dictionary ~62,495; allocator counts 218, 218, 226 respectively. Prepared noise does not establish speedup. For cold producer+consumer (with all existing boundaries), ratios versus direct source were packed 0.542, delta 0.593, dictionary 0.523; all slower and dictionary worse than packed (~0.919 paired). Encode-only relative to packed delta 1.117, dictionary 0.965. Nested admitted post-GC heap median source 19,351 B, packed 19,358 B, delta and dictionary 19,366 B. Wire reduction did not translate to retained execution heap; allocations during import are a distinct measure. Raw samples and independent calculation included.

**Recommendation:** keep dictionary as compact transport comparator and delta as fast decode comparator; no automatic production selection or activation. Investigate source-bound lossless provenance compression further, with separate validated authentication/trust architecture needed for source-free execution. Preserve the existing exact admission boundary. No AI token counts, external AI preference trial, or native/general superiority claim.

## Qualification and reproduction

Go 1.26.4 Linux AMD64 CGO=1, Python 3.12.16. Maintained ordinary H7/H68 all five packages PASS exact pinned base, focused overlay race PASS, vet/build and both existing Runic CLI routes returned 4 for quotient 12/3. All 596 tracked paths unchanged. Maintained full race not newly run because source unchanged. Wrapper syntax checked; constituent correctness, benchmark and qualification commands executed locally, complete wrapper not run end-to-end. Run `bash reproduce.sh /path/to/repo /new/workspace` with original base and SYMBOLIC.1 publication reachable. It verifies checksums, reconstructs a clean maintained checkout, injects only test overlay, regenerates wire corpus exactly, compares independent oracle and previous packed and record fields, exercises existing CLI, verifies H7/H68 and (Linux) focused race. Android correctly skips focused race. Timing opt-in only (`SIC_SYMBOLIC_MEASURE=1`), no physical performance qualification; timing naturally varies. The default is correctness.
