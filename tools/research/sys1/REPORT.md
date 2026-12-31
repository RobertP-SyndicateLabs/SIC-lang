# SYS.1 — native bounded binary values and fixed-width storage

## Scope and exact identity

Independent executable isolated research against the unchanged maintained
Integration VIII documentation-only main:
`5e346d7125f367e3ea2890ce1bf01167160fb0c1`,
tree `18ce6cdb4f91b079b4c7078ee3719b30ebcfeced`.
Candidate commit `35ca5729393a4b06e3e2736ad50ef6b78b91116f`,
tree `4ec44da1fb9ea26f61828c9d3e9c228678dae9d9`.
This is a source-level Canonical research implementation, not a native
backend, production adoption, broader external I/O, or cross-language
performance claim. No new reserved words, hardware, arbitrary memory
address or pointer access, filesystem, network, process or device authority.

The candidate adds a distinct immutable BYTES domain: a bounded octet
sequence retained separately from Unicode TEXT and exact INTEGER.
Hexadecimal decode/render, byte count, checked prefix take/drop, bounded
join, and explicit byte equality operate natively on those values.
Binding replacement and ordinary typed WORK parameter/return/capture work;
slices make independent retained copies, no discarded backing remains.
The per-value maximum is 65,536 octets, independently of the existing
4-MiB TEXT ceiling. The new resource bounds do not promise a global
memory/RSS ceiling; multiple retained values may use more memory.

Pack and unpack are exact fixed-width operations. Signed variants use
two's-complement encodings; unsigned variants never wrap negative input.
8-bit operations have no endian suffix. 16, 32, and 64-bit operations
select explicit BE/LE order. Input values outside the stated signed or
unsigned mathematical domain refuse; all unpack inputs must match width.
UINT64 maximum retains exact mathematical INTEGER rather than host int64
or FLOAT. No narrowing, truncation, saturation, implicit numeric promotion,
native endianness, alignment assumptions, or automatic TEXT rendering.
JSON remains unaffected. Ordinary language syntax remains the default;
unsupported BYTES execution in named Runic, bounded JSONL stream or
renewal routes refuses (no fallback). Raw BYTES output, generic equality,
and implicit rendering are statically rejected; explicit HEXTEXT and
BYTEEQUAL are required. Host I/O design is separate (see proposal).

## Practical executable witness

`binary-record.sic` is a self-contained benign synthetic measurement
record: two ASCII magic octets M1, one unsigned 16-bit big-endian identifier
(42), one signed 32-bit little-endian delta (-2), and one unsigned 64-bit
big-endian cumulative count (100). SIC parses these fields directly,
passes/captures immutable BYTES across ordinary WORKs, changes one binding,
and verifies retained value equality. The external Python oracle checks
native SIC output; it never substitutes for the SIC computation.

## Qualification

- Actual CLI Python oracle: 3,584 numeric conversions (1,792 values across
  14 width/sign/endian modes, 128 each, including domain extremes; both
  encode/decode); 56 invalid range or length cases. Independent Python
  A separate exhaustive 8-bit campaign covers every 256 wire value in
  both sign interpretations and both encode/decode directions (1,024).
  `int.to_bytes` / `int.from_bytes` gate expected values.
- Actual CLI data oracle: 1,280 slice, join, length and equality results
  from 256 independently generated binary specimens; 14 malformed,
  selector/maximum-width resource checks; 24 contextual identifier
  compatibility specimens were byte-identical with preserved old runtime.
  The actual source binary-frame fixture and both selected named Runic
  refusals passed. All 109 deterministic CLI oracle result rows preserved.
- Actual old stream route still sums 2+3 to 5; a byte-operation-bearing,
  statically CHECKed stream manuscript refuses before invalid input is
  processed; a renewal manuscript with byte operation refuses before
  observing/publishing any measurement.
- Focused source tests: eleven exact boundary examples, fourteen invalid
  runtime examples, ten static domain/arity negatives, 24 contextual-named
  assignments immediately after SUMMON, typed pass/return/capture and alias
  retention, exact maximum width, overflow and six explicit bulk-operation
  cancellation probes, pre-canceled host, ten exact logical-budget
  cutoffs. Protected strings (including malformed) refuse before parsing;
  protected RHS refuses even when LHS would fail first. Expired observation
  carried through encoded bytes refuses at publication. Supplement verifies
  both prefix slices have separate backing and two distinct observation
  dependencies retain combined provenance, earliest deadline, and
  continuation consequence. The supplement uses Go unsafe.StringData for
  test-only pointer identity, not as a language feature or unsafe memory read.
- H60 same 53 diagnostic identities; source reference counts change only
  C1-R001 +1, C1-R003 +2, C1-R021 +1. H61 source inventory 34 hashes
  including new byte-operation implementations. AIC 119 authorities,
  31 static identities, 118 direct checker/CLI comparisons and 57
  malformed/stale/unsupported controls; all 175 prior process rows exact
  after stripping only three rebound identity fields. JSON Schema 175
  positive and six negative cases. Six SYS.1-specific AIC comparisons
  confirm static nonexecution (invalid runtime width and invalid hex
  text can pass CHECK; invalid domains/arity refuse). No packet contains
  mutable external measurement inputs or private device data.
- Full Linux H7/H68 ordinary and race=1 all-five-package qualification,
  vet and build passed on the exact candidate. All eight targeted execution mutants caught; see
  evidence. Candidate Go 1.26.4 Linux/AMD64; Fold not run. No race on
  other platforms or performance/RSS/constant-time claim.

## Limits and next step

A research grammar recommendation and future bounded host snapshot I/O
contract are separately documented in GRAMMAR_IO_PROPOSAL.md. The current
function-like spellings are deliberately contextual and provisional.
Further scope includes bitwise operations, wider binary transport,
typed storage/layout contracts, native RuneCode lowering, safe governed
file/network input and output. No claim of external receiver freshness,
arbitrary I/O interruption, crash-safe persistence, broad systems
language completeness, or secret-dependent timing equivalence is made.

## Reproduction

`bash reproduce.sh <repo containing maintained base> <new workspace>`
checks the packet manifest, reconstructs the exact two commits via
patches and commit objects, gates diagnostic/AIC identities, reruns
actual CLI oracle and route controls, AIC/schema, focused and Linux
H7/H68 race/negative mutants. Other hosts skip only Linux race/mutants
and unavailable JSON Schema. All results are independent of the three
renewal tracks and other current capability research candidates.
