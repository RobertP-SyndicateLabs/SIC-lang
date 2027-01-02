# SYMBOLIC.3 — source-bound exact provenance transport

**Isolated research, no maintained runtime changes, no new CLI or execution authority.** Base `614f54126fe32f0f36cdc6933395a2702ff63637`, exact tree `0ba90bf28df4f0129e211b371dc56841a6611012`, Integration IX. Prior SYMBOLIC.2 publication `0145cd2b51998a02c0de7dbb247372ea48f64e91`. This campaign retains the same bounded private v2 single ordinary INTEGER WORK transport corpus. The maintained nested and typed v4 routes are unchanged, with CLI smoke tests, not new transport coverage. No source-free admission, native backend, automatic dispatch or AI trial.

## Exact source-bound representation

Two new lanes use the existing minimal unsigned varint operation/operand format, header, v2 identity, source SHA-256, selected WORK and signed-magnitude exact literal encoding from SYMBOLIC.2. The existing packed, delta and dictionary lanes are preserved byte-for-byte.

- **offsets** (magic `S3O\0`): each record includes the absolute start byte offset and unsigned extent (end minus start).
- **offset-dictionary** (magic `S3T\0`): canonical first-use dictionary of these exact offset pairs. Zero introduces a pair using start/extent; positive index refers to a preceding definition. Forward references, duplicate definitions and nonminimal encodings are refused.
- Line and column are redundant *given the exact source*. Both lanes reconstruct all six original span fields from a bounded sparse requested-endpoint index and one monotone source scan. UTF-8 scalars increment columns once, tabs increment once and CRLF increments line once. Interior UTF-8 and CRLF positions cannot resolve; reversed or out-of-range offsets and bare CR/invalid UTF-8 refuse.
- Encoder verifies source digest and checks all six supplied coordinates equal the independently source-derived positions before encoding; it refuses inconsistent line/column fields rather than silently erasing them. Decoder requires matching source digest before allocation/reconstruction. Exact original source remains mandatory. The maintained source-bound `r3bAdmit` then snapshots and independently verifies regenerated source records, source/fidelity and structural obligations; neither codec can execute wire directly. Codec coordinate reconstruction does not substitute for canonical lexical or semantic CHECK.

Version, slots, parameter count, source identity, WORK, numeric op identities, operand values, literal signs/magnitudes, exact span indices/coordinates, and reserved/unused fields remain lossless. Existing bound of 4,096 records/512 slots, 8,192-byte exact integer magnitude and 96 MiB gross wire retained; new source reconstruction explicitly bounds source length to maintained 4 MiB parser limit and requested endpoints to twice record count. Allocation and verification cost includes the source scan and all retained metadata. This is source-bound serialization, not a new semantic authority, hidden omission or guarantee of source-free trust.

## Correctness

64 unchanged real manuscripts, 6,078 exact maintained physical records, 320 canonical byte roundtrips across five lanes, 10,560 full canonical/Runic fingerprints (result, diagnostic, source position, budget, poll/cancellation and effects), 5,184 malformed/stale controls, 1,216 encoder refusal controls (including deliberate source digest or inconsistent source-coordinate loss). Well-formed alternate legitimate offset spans remain refusals at independent executable admission. Fifteen transport header controls, 13 prior metadata controls, 22 direct new codec controls plus six invalid endpoint pairs and three malformed source witnesses. Actual CRLF, tab and Unicode comment manuscripts pass exact roundtrip and admission. Full 65,536-bit signed magnitude and decimal prior inputs retained.

Independent Python decoder uses strict source-prefix decoding and CRLF normalization rather than the Go sparse scanner, verifies all original fields and 30,390 record snapshots, and compares all 64 prior admitted source snapshots and all three earlier wire byte sequences identically. Deterministic compressed-wire witness SHA-256 `c2ce3630b067da1172931469d30ee3b0f30a32f55abff68b26801f4ef7ff5cd0`. Independent digest `ddee51f0f7ce9a9e743819d71b25cd41135984421155db11898a8803accabf85`.

## Size outcomes

| Lane | Wire bytes | Operation bytes | Metadata/literals | Full mandatory source-bound bytes |
|---|---:|---:|---:|---:|
| Source only (includes filename and selector) | — | — | — | 51,244 |
| Prior packed | 81,300 | 8,219 | 73,081 | 132,096 |
| Prior delta | 57,554 | 8,219 | 49,335 | 108,350 |
| Prior dictionary | 46,110 | 8,219 | 37,891 | 96,906 |
| Offsets | 38,874 | 8,219 | 30,655 | 89,670 |
| Offset-dictionary | **33,949** | 8,219 | 25,730 | **84,745** |

Offset-dictionary saves 26.37% wire and 12.55% full source-bound transfer versus SYMBOLIC.2 dictionary, 58.24% wire versus previous packed, and 91.87% versus original fixed 417,553-byte wire baseline. Source-only still smaller than full source-bound transport (1.65x source-only). Original manuscript corpus remains 49,196 source bytes; file name metadata 1,600 bytes, selector 448 bytes for source-only; source-bound transport already includes selector. All decoded owned size estimates remain exactly 504,184 bytes across lanes. Smaller wire does not imply smaller execution state.

## Measurements and honest disposition

Two complete post-recovery Linux sessions of 600 paired rows each (five workloads, six lanes including source, four phases, five randomized blocks); two separate producer/cold sessions of 275 rows each; total 1,750 raw timing rows. Fixed 100 invocations per row, three warmups and GC outside timed interval; independent seeds per replicate. 36 post-GC retained-heap batch observations (256 objects each). Co-tenancy/scheduling noise is material, especially across sessions; this is exploratory timing, not isolated machine performance qualification. Source decode-only CHECK has a different output stage and is not claimed equivalent to numeric decode-only. Ratios below are medians of within-workload/block paired ratios, not ratios of overall phase medians; greater than one means faster. Complete preproduced admission still includes maintained independent source verification. Cold fully includes producer preparation, encode, consumer decode/admission and execution.

| Phase vs previous dictionary | Offsets session 1 / 2 | Offset-dictionary session 1 / 2 |
|---|---:|---:|
| Decode | 0.518 / 0.469 | 0.477 / 0.434 |
| Admission | 0.858 / 1.008 | 0.820 / 0.974 |
| Fresh preproduced | 1.041 / 0.873 | 0.710 / 0.867 |
| Prepared invoke | 1.098 / 0.909 | 0.966 / 1.016 |
| Encode | 0.396 / 0.400 | 0.351 / 0.352 |
| Full cold roundtrip | 1.034 / 0.967 | 0.818 / 0.918 |

Fresh preproduced ratios versus direct source preparation/invoke: offsets 1.348/1.266, offset-dictionary 1.018/1.189, previous dictionary 1.655/1.412. Cold complete ratio versus direct source: offsets 0.560/0.577, offset-dictionary 0.510/0.497, previous dictionary 0.537/0.558. The compact offset-dictionary lane consistently decodes, encodes and runs fresh/cold slower than previous dictionary in this sample; prepared execution has identical representation and no new speed result. Median import allocation bytes offset-dictionary 64,313 both sessions, 233 allocations; dictionary 62,505/62,502 and 226 allocations. Nested retained admitted heap medians dictionary 19,366 B, offsets 19,367 B, offset-dictionary 19,366 B; source 19,351 B. Prepared invocation median allocations 10 and 899 B in all lanes. Smaller wire does not reduce retained execution heap.

A cloud restart erased the first run before archival, after initial deterministic checks and two exploratory timing sessions had completed. Reconstructed code produces the exact same wire digest and all deterministic counts, and all timing evidence was rerun and preserved. The first observations also indicated smaller wire but slower codecs, with no retained heap reduction; they are not included in the measured table or pooled with recovered raw results. Only the complete, post-recovery raw logs under evidence/ support the reported ratios.

**Recommendation:** retain offset-dictionary as the compact source-bound transport research comparator, previous dictionary/delta as faster comparators. Do not replace maintained execution, choose routes automatically or claim a performance improvement. The next optimization question is faster bounded source-position reconstruction or a separately proven compact metadata layout; do not gain speed by dropping validation. Eliminate no source-bound obligation without a separately reviewed trust/fidelity architecture. No external comparator or general language superiority claim.

## Qualification and reproduction

Go 1.26.4 Linux AMD64 CGO=1, Python 3.12.16. Exact maintained 618 tracked paths unchanged. Maintained H7/H68 ordinary all five packages PASS (race=0); focused source-bound overlay race PASS; vet/build PASS. Maintained single INTEGER CLI result 4, nested INTEGER result 40, typed v4 result true. Full maintained race not rerun in this overlay-only campaign (Integration IX post-merge CI separately passed); no runtime source modified. Android correctness and external performance not run.

Run `bash reproduce.sh /path/to/repo /new/workspace` after making exact maintained base and prior SYMBOLIC.2 publication available as reachable local commits. It verifies all packet checksums, reconstructs a clean base, injects only a test overlay, compares recovered wire fingerprint and independent oracle exactly, replays prior all-field and three-wire identity, exercises maintained CLI routes, verifies H7/H68 and Linux focused race. Android excludes race with explicit marker; `bash fold.sh /path/to/repo /new/workspace` enforces Go 1.26.4 Android ARM64 and correctness only. Opt-in timing uses `SIC_SYMBOLIC_MEASURE=1` on reproduce.sh and writes raw measurements separately; timing naturally varies. The default is correctness. The complete default correctness wrapper was subsequently executed end-to-end on a fresh Linux checkout, reproducing exact wire and oracle fingerprints, prior identity, H7/H68 and focused race to SYMBOLIC3_REPRODUCTION_PASS. Redacted terminal markers are included; no Android correctness claim yet.

