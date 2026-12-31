# Integration IX bounded binary representation preview
This candidate admits the contextual domain BYTES:
an immutable sequence of 0–65,536 octets, distinct from Unicode TEXT,
INTEGER, CODEX and LITANY. No implicit conversion or rendering. Bindings
can be replaced without changing other retained values; slices copy their
selected portion rather than holding a reference to discarded backing
storage. The bound is per value, not a hard process memory bound. No raw
pointer, address, unchecked integer operation, or arbitrary file access.

Creator-approved contextual expressions:
- MANIFEST text AS HEX TO YIELD BYTES decodes strict even-length ASCII hexadecimal.
  No sign, whitespace, prefix or separator. INSCRIBE bytes AS HEX emits lowercase
  hexadecimal. COUNT OCTETS IN bytes counts octets.
- DRAW FROM bytes FIRST count OCTETS and SHED FROM bytes FIRST count OCTETS take/drop
  a prefix of exact length 0..length inclusive. Source before count is evaluation order.
  CONJOIN a WITH b concatenates bounded sequences; MATCH OCTETS a WITH b compares
  exact octets, not a pattern. No implicit rendering or generic BYTES comparison.
- INSCRIBE integer AS SIGNED/UNSIGNED width BIT [BIG/LITTLE ENDIAN] serializes
  exact INTEGER in the specified range to exactly width/8 bytes. MANIFEST bytes
  AS the same representation TO YIELD INTEGER requires the exact byte width.
  Width 8 has no endian clause; widths 16/32/64 require explicit endian.
  Signed values use two's complement; unsigned 64-bit full range supported.
  No wrapping, saturation, host endian, alignment, or lost precision.
- Existing JSON INSCRIBE/MANIFEST/INTERPRET unchanged; new forms use MANIFEST,
  not INTERPRET. No implicit conversion. Group compound operands. No compact
  research aliases. Names remain contextual and BYTES is recognized at type sites.
- Runic and explicit renewal/stream profiles do not acquire BYTES operations;
  no fallback. SAY/SCRIBE need explicit rendering.

Existing canonical limits/charges still apply. New operations charge one
expression plus evaluated operands, with independent bounded byte resource
ceilings and cancellation polls at each 256-byte traversal chunk. Values
are stored in immutable strings (not TEXT); mutation replaces bindings.
Overflow length is C1-R001; invalid syntax/width/range/domain is C1-R003
at runtime, static domain mismatch is refused by CHECK. Potential protected
dependencies are refused before payload evaluation (C1-R021); observation
dependencies and consequences remain attached, and existing publication gates
still apply. No constant-time or complete information-flow proof. Explicit
bounded I/O admission (host grants a single immutable buffer, exact size, no
arbitrary path; no write authority) is a future design, not this candidate.
