# SYS.1 proposed syntax and bounded host I/O direction (not adopted)

## Computational intent

SIC should be able to express binary formats directly, without requiring a
Python decoder or a Go helper to interpret every field. This candidate uses
a narrowly checked typed domain BYTES and explicit width/signedness/byte
order. The operation spellings are research syntax only; no existing
ordinary identifier is reserved and no Creator grammar decision is implied.

Current witness:
```sic
SIGIL record AS BYTES BE OCTETS("4d31002afeffffff0000000000000064")
SIGIL header BE TAKEBYTES(record, 2)
SIGIL reading BE UNPACKI32LE(TAKEBYTES(DROPBYTES(record, 4), 4))
SAY: HEXTEXT(header)
SAY: reading
```

The technical suffix I32LE precisely encodes signed 32-bit little-endian.
It does not declare a second arithmetic domain; unpack returns exact INTEGER
and pack explicitly refuses out-of-range inputs. No implicit narrowing,
two's-complement overflow, host alignment or native endianness.

**Linguistic direction for later Creator review.** The current prototype
uses function-style contextual spelling consistent with existing TEXT(...)
and LENGTH(...). A literary alternative might express the same obligation
with "UNPACK ... AS SIGNED 32 BIT LITTLE ENDIAN", or construction
"PACK ... INTO UNSIGNED 16 BIT BIG ENDIAN". These phrases are examples
only, not proposed mandatory grammar; longer syntax could introduce new
delimiter ambiguities and is not implemented. Preserve the concise
technical spelling or settle an equivalent phrase before production admission.
BYTES is ordinary when not in a type position. All function names remain
ordinary identifiers except at their explicit parenthesized call sites.

## Standalone bounded host input contract (future work)

A future binary input route should resemble named checked execution, not
ambient arbitrary file access. A caller explicitly supplies one ordinary
unprotected immutable byte snapshot of at most 65,536 octets (or a narrower
profile ceiling), identity, exact byte length, and lifetime. A source WORK
declares a BYTES parameter. Canonical CHECK/admission happens before
acquiring input or permitting computation; no automatic host fallback.
The host owns acquisition, opens no manuscript-supplied path, copies
caller-owned memory, validates size before materialization, and imports no
credential or authority. Original data and accepted history must not be
silently altered or renewed. If acquisition is an observation, its origin,
time/expiry and failure provenance are retained and checked at publication.

For a later cooperative reader adapter: negotiate fixed-size frames,
read exactly the authorized bounded length, reject truncation/excess,
check cancellation and deadline before/after read, reject stale input
with no new action. An arbitrary io.Reader can block even after context
cancellation: do not promise physical interruptibility or start unbounded
goroutines. Use caller-owned cancellation or transactional host capability.
Do not grant write, network, process, memory-address or arbitrary file path
authority merely because input is binary. External output requires its
own finite resource profile, explicit committed publication semantics, and
independent receiver authority (the completed renewal research similarly
distinguishes owned acceptance from delivered bytes).

Future acceptance: exact frame read vs short/trailing input, capacity
refusal prior to allocation, mutation of original host buffer after
snapshot, read cancellation/staleness/failure, data provenance through
typed parsing, no output on preadmission rejection, and no cross-frame
or out-of-bounds access. Later systems work can investigate fixed-width
bitwise operations, native value lowering and governed network/file ports
without weakening exact arithmetic or introducing unsafe pointers.

This packet does not implement the host input route; the executable
witness accepts supplied hexadecimal TEXT entirely inside existing source.
