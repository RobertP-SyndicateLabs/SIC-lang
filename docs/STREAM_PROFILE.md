# Maintained canonical JSONL stream profile (Integration VI)

Integration VI maintains an **explicit** canonical stream execution
profile. It is not an automatic route, a general file API, a change to the
canonical grammar, or Runic execution. Ordinary `sic run`, named Runic,
and nested Runic remain unchanged. The existing canonical expression and
WORK policies apply.

```sh
sic stream --help
sic stream examples/stream_sum.sic input.jsonl
sic stream examples/stream_sum.sic < input.jsonl
gzip -dc evidence.jsonl.gz > evidence.jsonl
sic stream examples/evidence_audit_stream.sic evidence.jsonl
```

The operator explicitly supplies a regular input file or the process's
standard input. No source language expression can open a file, choose a
path, or consume a second stream. The caller must check decompression
success before running the auditor; the uncompressed JSONL stream is the
input contract. Named source and input paths must refer to regular files;
this is not a filesystem sandbox for hostile path replacement.

## Source contract

The checked manuscript retains an empty canonical MAIN and uses three
case-sensitive conventional WORK names, not new grammar keywords:

- `Begin MUST YIELD CODEX` produces initial state.
- `Accumulate WITH SIGIL state AS CODEX, SIGIL record AS CODEX MUST YIELD CODEX`
  receives the previous accepted state and exactly one new record.
- `Conclude WITH SIGIL state AS CODEX MUST YIELD TEXT` returns the final
  response only when EOF follows a complete line.

The profile checks the whole manuscript before the reader is consumed. It
allows ordinary typed values, local bindings/mutation, invocation, conditions,
loops and refusal in the admitted subset. It rejects all other instructions,
authority/context/lifetime/protection metadata, observation, direct output,
networking, parallelism, and recovery blocks, including in unused helpers.
Lifecycle WORKs cannot be invoked by other source WORKs.

Each record is parsed with canonical strict JSON, preserving exact INTEGER,
BOOLEAN, TEXT, VOID, CODEX and LITANY. No floating point, exponent syntax,
duplicate decoded names, malformed Unicode, extra JSON value, blank line
or non-object top level is accepted. Each line requires LF, including the
last record; CRLF is accepted and trailing JSON whitespace counts against
the byte ceiling. Empty input is a valid transport (the application may refuse).
Only native immutable typed CODEX results are transferred between fresh
ordinary WORK invocation frames in one process. State cannot be supplied
externally or persisted, and a failure never invokes Conclude. The source
application owns schema, coverage and semantic decisions. In APP.2 these
checks include all nested typed fields and exact reconstructed shape.

| Ceiling | Value |
|---|---:|
| Source bytes | 1 MiB |
| Record bytes excluding LF (including CR if any) | 16 KiB |
| Input bytes including line separators | 64 MiB |
| Records | 65,536 |
| Logical charges per lifecycle invocation, including nested WORKs | 4,096 |
| Total logical charges across all lifecycle invocations | 67,108,864 |
| Retained state measured payload bytes / nodes | 32 KiB / 2,048 |
| Final TEXT bytes excluding CLI newline | 4,096 |

These are separate explicit profile limits, not a reset of one hidden
budget: total includes Begin, every attempted Accumulate and Conclude.
Canonical accounting charges per original instruction/expression; framing
and JSON decoding are separately bounded transport work, not claimed to be
logical charges. Existing canonical numerical, structure, invocation-depth
and other ceilings remain. The normal run's logical limit stays unchanged.

No intermediate stdout is emitted; one final writer call conveys Conclude's
ordinary TEXT plus newline. Failure/cancellation before that boundary
suppresses output. An external writer failure or signal after bytes were
accepted cannot roll back those bytes. Source errors preserve canonical
locations; input failures include ordinal record number and do not echo
malformed input bytes. This is not an authenticity proof, confidentiality
guarantee, arbitrary I/O facility, long-lived service or complete
application security boundary.

The public Go API accepts a caller-owned io.Reader, which must cooperate
with cancellation or be interrupted by its owner to release a blocking
Read. The CLI process handles SIGINT/SIGTERM while blocked on input using
one outstanding read with a private buffer. On cancellation, main exits
the process with status 130; an OS read not yet released dies with that
process. Successful reads leave no detached worker. Cancellation is
cooperative at the canonical and publication checkpoints; arbitrary
host I/O and externally accepted output cannot be undone.
