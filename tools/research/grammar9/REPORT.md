# GRAMMAR.9 — Creator decision, not adoption

Frozen COMBINED.9: 1219ab135e218d38c89d2ed1af4ebe0a98c3bf57, tree b64d9d16487605540f2cf6ecbf97bcee15797261. Source publication c57120c9c5b59e10d9263ff07fd4a3747aaa78bb. Isolated grammar trial recovered after a cloud snapshot rollback: reconstructed tree 1e4d61924e435590eeb4e56b098ed16e43b19214 differs from the lost trial only in recreated source/test text; no claim of byte-identical lost source or logs. Main and frozen combined repo unchanged.

## Recommendation: manuscript-first, compact technical forms where precision wins

SIC's literary identity should communicate stable computational intent and obligations. Existing parentheses, numerical notation and explicit conversions remain legitimate. Avoid unrestricted synonyms or theatrical verbosity. H41 already settled MANIFEST as preferred to INTERPRET for typed interpretation.

| Operation | Existing research call | Recommended experimental literary form |
|---|---|---|
| New singleton CODEX | FIELD("cost", amount) | FIELD "cost" WITH amount |
| Immutable LITANY extension | APPEND(items,value) | EXTEND items WITH value |
| TEXT split | SPLIT(line,"|") | SPLIT line AT "|" |
| Exact decimal TEXT as FRACTION | DECIMAL(text) | MANIFEST text AS DECIMAL TO YIELD FRACTION |

FIELD creates one member rather than modifying a record; EXTEND retains the original; SPLIT preserves empties, current delimiter contract is one Unicode scalar; decimal is exact signed ASCII finite decimal text, not float, locale or exponent. The long decimal phrase deliberately states the representation and result domain, consistent with MANIFEST ... AS JSON TO YIELD.

```sic
SIGIL price BE MANIFEST "12.50" AS DECIMAL TO YIELD FRACTION
SIGIL entry BE FIELD "name" WITH "gear"
SIGIL fields BE SPLIT "A||C" AT "|"
SIGIL row BE EXTEND fields WITH entry
SAY: INSCRIBE row AS JSON
SAY: TEXT(price)
```

## Binary domain

BYTES means immutable octets, distinct from TEXT and INTEGER. Retain seven explicit research primitives initially; later literary alternatives below are examples only, not executed by this witness.

| Primitive | Proven compact spelling | Possible future literary choice |
|---|---|---|
| Hex TEXT to BYTES | OCTETS("0102") | MANIFEST "0102" AS HEX TO YIELD BYTES |
| BYTES to hex TEXT | HEXTEXT(record) | INSCRIBE record AS HEX |
| Length | BYTECOUNT(record) | COUNT OCTETS record |
| Prefix | TAKEBYTES(record,2) | TAKE 2 OCTETS FROM record |
| Drop prefix | DROPBYTES(record,2) | DROP 2 OCTETS FROM record |
| Join | JOINBYTES(a,b) | JOIN a WITH b |
| Equality | BYTEEQUAL(a,b) | a EQUALS b (only if BYTES equality deliberately extended) |

These words and existing collection/text equality domains must not be silently broadened. Prefer compact precision pending broader design.

Width, signedness, endian: one compositional phrase can replace 28 names without losing deliberate wire intent.

```sic
SIGIL id BE PACK 42 AS UNSIGNED 16 BIT BIG ENDIAN
SIGIL delta BE PACK (-2) AS SIGNED 32 BIT LITTLE ENDIAN
SIGIL byte BE PACK 255 AS UNSIGNED 8 BIT
SIGIL reading BE UNPACK delta AS SIGNED 32 BIT LITTLE ENDIAN
SAY: HEXTEXT(id)
SAY: reading
```

Compact equivalents are PACKU16BE(42), PACKI32LE(-2), PACKU8(255), UNPACKI32LE(delta). No implicit wrapping, host endian/alignment or second arithmetic type. Widths 8/16/32/64, explicit SIGNED/UNSIGNED, no endian qualifier for 8-bit, mandatory BIG or LITTLE ENDIAN otherwise. Keep technical aliases only if Creator explicitly wants them; they are not yet maintained public SIC.

## Witness construction and compatibility

The parser prototype recognizes FIELD/EXTEND/SPLIT and PACK/UNPACK only with structural lookahead: one first atom or parenthesized expression followed by WITH/AT/AS respectively. First compound and signed operands must be grouped, e.g. PACK (-2). Second operand uses prefix precedence 7, group to extend scope. No new reserved words, speculative evaluation or type-directed fallback. Top-level comma within a compact two-argument call rules out literary grouped recognition, preserving MERGE FIELD("a",1) WITH FIELD("b",2). MANIFEST's existing branch recognizes AS DECIMAL TO YIELD FRACTION; inherited INTERPRET alias also works as a trial side effect. Both paths create the same AST operation and preserve actual source spans (different text legitimately has different positions).

This is parser-only research. No normative EBNF, H60/H61 or AIC identity changes; full integration H7/H68 not claimed. Before adopting, choose spellings explicitly, implement only chosen forms, qualify contextual names including adjacent mutation and delimiters, nested operands, malformed diagnostics, full route and provenance replay, source authority pins, Linux normal/race and Fold. Byte input/output authority and arbitrary pointer/file/network access are separate and not added.

The original lost trial passed 39 paired expressions, 686 exact budget/cancel prefixes, 32 protected C1-R021 refusals, 126 new contextual cases on frozen combined and trial, 1,512 inherited cases, ten malformed refusals, canonical/compiler regression, and complete Linux reproduction including focused race. Since files were lost after this verified result, the reconstructed tree is separately rerun; only newly retained actual logs qualify the recovered packet.

## Recovered exact qualification

All original counts freshly reproduced on tree 1e4d61924e435590eeb4e56b098ed16e43b19214: 39 source-pair expressions and 686 exact logical budget/cancellation prefixes; 32 protected no-output refusals, 126 contextual legacy cases independently passed on frozen combined and recovered trial, 1,512 inherited compatibility cases, ten malformed clauses refused, existing positive cross-family application and negatives passed. Output, failure ID, step and poll counts matched paired expressions; source spans intentionally vary. Full ordinary canonical and compiler packages passed (compiler 78.728 seconds qualification only), focused race passed, vet passed. The source-only reproduction wrapper executed end-to-end from the actual public commit, verified prior packet checksums, reconstructed exact combined commits and experimental tree, and reran focused/base-overlay/vet/race checks. It passed GRAMMAR9_REPRODUCTION_PASS. All retained evidence refers to recovered tree. The final full packet has additional logs and the same exact source patch, with updated manifest; no physical Fold test or production H7/H68 result is claimed.
