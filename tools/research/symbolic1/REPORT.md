# SYMBOLIC.1 — symbolic transport versus numerical packing

**Status: isolated research witness, not an adopted SIC grammar, public CLI route, native machine language, or RuneCode specification.** Maintained source unchanged.

Base: `5e346d7125f367e3ea2890ce1bf01167160fb0c1`, tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`. Go 1.26.4 linux/amd64, CGO enabled, GOMAXPROCS=2. The Go test overlay uses the maintained single named INTEGER WORK Runic v2 numeric records, reconstructs them and invokes the existing source-bound admission gate. There is no additional production route, default, or execution authority.

## Transport experiment

- Fixed-width numeric reference: 16-byte records (Kind, Reserved, A, B, Span), six unsigned 64-bit source coordinates, decimal literal bytes and length.
- ASCII compact operation symbols; operands inferred from opcode, explicit six decimal position fields, literal where required.
- Unicode UTF-8 equivalents derived from provisional Runic families (Λ binding, Δ transformation, Ψ discernment, Ω undertaking, Φ authority, Τ temporality).
- Packed numeric canonical variable-width integers; implicit reserved-zero and span-index-per-PC, operand presence from verified kind, explicit six coordinates and length-bound exact decimal constants. Encoder rejects noncanonical or unused fields; decoder reconstructs the identical stream.

Each wire contains version, parameter/slot counts, SHA-256 source binding, WORK selector, record count, operands, spans and constants. Original source and diagnostic file identity are separately mandatory. The wire is neither an authentication scheme nor a standalone source-free executable. Existing `r3bAdmit` checks source fidelity and structure; unchanged executor performs all operations, budgets and lifetime checks. Unsupported domains (nested v3, BOOLEAN v4, arbitrary effects) remain outside scope.

### Actual quotient example

```text
LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Qualification.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
BESTOW a / b
CEASE WORK.
WORK MAIN:
CEASE WORK.
```

Actual operational Unicode display (not complete wire):

```text
Φ#
Φ!
Τ?
Φ#
Φ#
Λ↓ 0
Φ#
Λ↓ 1
Δ÷
Ω↩
```

ASCII equivalent: `c h p c c r 0 c r 1 / y`. These include actual charge, historical publication and lifetime operations, not ornamental glyphs. Full wire takes 314 B Unicode, 287 B ASCII, 723 B fixed, 140 B packed; admission still needs 213 B source and 25 B file identity.

## Correctness

64 actual admitted manuscripts (60 initial fixtures plus quotient, remainder, full 65,536-bit positive literal and wide negative), all 25 maintained v2 op identities, 6,078 source records. Four lanes: 256 exact roundtrips, 24,312 reconstructed records, 8,448 matching execution fingerprints including outcomes, diagnostics/spans, logical budget/cancellation counts and completion. 4,096 malformed/stale refusals, 768 lossy-encoder refusals, 22 explicit malformed controls. Encoder validates against maintained numeric structure, decoder bounded by 96 MiB gross input, 4,096 records and 512 slots, canonical decimal syntax and existing integer ceiling.

Independent Python parser reads all four wire formats from compressed evidence, independently matches Go input fields/coordinates and original source SHA, verifying digest `6e301afe9b56a12580ed737c703579fb1ee3c7fffd1b967c1063c098d8bfef15`. Controls cover altered bytes, truncation, append, nonminimal varints, noncanonical spellings/spans, confusable Unicode, changed governance opcodes, stale source, unused constants and reserved metadata. Semantic mutation may decode but must refuse at maintained admission. These tests do not prove all production adversarial inputs.

## Corpus bytes

All 64 specimens, raw uncompressed, not model tokenizer counts.

| lane | opcode/operand | metadata/literals | wire | source-bound |
|---|---:|---:|---:|---:|
| Source only | — | — | 49,196 | 51,244 |
| Fixed | 97,248 | 320,305 | 417,553 | 468,349 |
| ASCII | 10,647 | 149,060 | 159,707 | 210,503 |
| Unicode | 25,791 | 149,060 | 174,851 | 225,647 |
| Packed | 8,219 | 73,081 | 81,300 | 132,096 |

Packed wire 80.53% smaller than fixed reference; ASCII 61.75%, Unicode 58.13%. Unicode adds 15,144 bytes over ASCII (UTF-8). Packed metadata/literals still ~89.9% of wire. Even packed wire alone is 1.65x source, and fully source-bound representation ~2.58x source-only selected manuscript. No whole-artifact advantage versus source claimed. All lanes reconstruct the same owned-size estimate (504,184 B corpus); no persistent executor RAM reduction established. Further study: exact delta/dictionary spans and binary integer magnitudes with unchanged admission.

## Linux timing — exploratory, not native execution benchmarks

Five workloads (subtract, counter, nested, wide arithmetic, 1,024-digit constant), same arguments 20/32; actual output verified. 100 invocations per row, three warmups, GC outside measured region, five randomized paired blocks per phase. Two originally retained sessions of 500 rows each; same seeded order. Ratio uses median within workload/block pair, not mean of disparate tasks. Co-tenancy and scheduling remain noise sources.

Decode source means canonical CHECK whereas wire-only decode makes a record stream, not authority; unlike outputs. Admission means source PrepareRunicPreview versus pre-produced wire decode and same source fidelity gate. Fresh adds same Invoke to admission; production cost measured separately. Prepared uses same admitted executor. One-time roundtrip includes source prepare + encode + decode + maintained re-admit + invoke versus direct source prepare + invoke. Heap probe retains 256 objects for each of three post-GC batches; shared input excluded.

| phase | fixed | ASCII | Unicode | packed |
|---|---:|---:|---:|---:|
| Decode (different outputs) | 5.611 / 5.726 | 1.817 / 1.790 | 2.042 / 2.031 | 3.606 / 3.492 |
| Admission | 1.324 / 1.476 | 1.245 / 1.340 | 1.313 / 1.407 | 1.421 / 1.483 |
| Fresh | 1.365 / 1.313 | 1.207 / 1.388 | 1.395 / 1.304 | 1.580 / 1.390 |
| Prepared | 1.149 / 0.873 | 1.037 / 0.772 | 1.013 / 0.931 | 1.021 / 0.911 |

Greater than one is faster for defined phase; source divided by lane elapsed. Pre-produced packed fresh improvements replicated, not in prepared execution. Median allocated bytes for admission source ~103,041–103,043 versus 70,433 packed, counts 298 versus 218. ASCII/Unicode median ~72,249 B /257 allocs. Fixed raw decode faster than varints. No tokenizer available locally, no AI-model experiment. Physical Fold correctness pending, no Android timings claimed.

## Recovered supplemental measurements

Following a cloud workspace rollback, the original 1,000 paired rows and original deterministic wire evidence survived byte-for-byte; missing supplemental producer/retained-heap evidence was regenerated, not reconstructed from old reported values. Supplemental session has 225 rows. Cold producer+consumer paired ratios: fixed 0.691x, ASCII 0.450x, Unicode 0.618x, packed 0.600x, so packed cold roundtrip elapsed about 1.67x direct source preparation/invocation. Source-only remains superior for one-time production and use. New measurements are exploratory and affected by concurrent qualification.

Post-GC retained heap medians (bytes per independently retained object; nested workload, three batches of 256):

| phase | source | fixed | ASCII | Unicode | packed |
|---|---:|---:|---:|---:|---:|
| Decode (different outputs) | 8,925 | 10,389 | 10,397 | 10,397 | 10,389 |
| Admitted Runic | 19,350 | 19,357 | 19,359 | 19,359 | 19,354 |

No material difference after admission. The data support compact machine-facing transport and reuse of pre-produced streams, not glyph-based computational speed or more expressive execution. Preserve every provenance and authority check.

## Final qualification and reproducibility

Post-rollback maintained Linux H7/H68 ordinary gate passed exact base and tree; focused test-only race passed, vet/build and actual existing CLI routes passed (quotient runic/nested return 4; nonexistent symbolic CLI command refused). No tracked source changes. The original H7 partial interrupted log is retained separately; the new complete gate was run. The test-only overlay was rerun and regenerated the complete compressed wire corpus byte-for-byte, followed by independent Python replay. Both original paired timing sessions survived; supplemental data were regenerated and all 1,225 timing rows plus 30 heap observations are summarized from the actual logs. Full maintained race not newly rerun; isolated focused race was executed. No previous missing report or archive bytes are represented as recovered.

Reproduce with `bash reproduce.sh /path/to/repo /new/scratch/directory`. Wrapper validates manifest, clones clean detached exact maintained base, runs overlay correctness and compares wire/oracle bytes, vet/build/CLI/H7 and focused Linux race (Android explicitly skipped). Optional `SIC_SYMBOLIC_MEASURE=1` reproduces timing/heap tests; default is correctness only. Component commands exercised; wrapper syntax checked, entire wrapper not yet physically reproduced. No production activation.
