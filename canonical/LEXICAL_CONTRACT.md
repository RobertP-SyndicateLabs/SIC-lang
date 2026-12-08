# SIC C1-L1 Experimental Lexical Contract

Status: Experimental implementation candidate.
Authority: Design Checkpoint II.
Grammar adoption: Pending.

## Responsibilities

The lexer recognizes source words, literals, punctuation,
operators and physical newlines.

It does not validate complete instructions, expression
precedence, binding identity, types or return contracts.

Multiword constructions remain parser responsibilities.

## Source integrity

- Valid UTF-8 required.
- ASCII identifiers: [A-Za-z_][A-Za-z0-9_]*
- Identifier identity is case-sensitive.
- Keyword recognition is ASCII case-insensitive.
- Canonical keyword values are normalized to uppercase.
- Unicode TEXT content is preserved.
- Source spelling is retained in Lexeme.
- LF and CRLF are accepted.
- Bare CR is rejected.
- Spaces and tabs are skipped outside literals.
- Physical newlines become NEWLINE tokens.
- Comments begin with // and end before newline.
- Invalid UTF-8 and embedded NUL are rejected everywhere.
- Unescaped control characters are rejected except
  permitted tabs and line endings.
- A leading BOM outside TEXT is rejected.

## Literal recognition

INTEGER tokens contain ASCII decimal digits.
Unary negation is a separate token.
No fixed-width conversion occurs in the lexer.
Numeric bounds are enforced by subsequent validation.

TEXT uses double quotes.

Supported escapes:

    \n \r \t \" \\

Unknown escapes and unterminated TEXT are rejected.
Physical newlines are prohibited inside TEXT literals.

## Source coordinates

Byte offsets are zero-based.
Lines and code-point columns are one-based.
Spans are end-exclusive.
CRLF occupies two source bytes but one physical newline.
A tab advances the source column by one code point.

## Grammatical boundaries

LET and other unrecognized words are not C1 keywords.

Lexical classification alone does not authorize a word
as an instruction. Canonical grammatical rejection of
legacy instructions must be qualified by the parser.

The lexer may tokenize adjacent valid lexemes that form
an invalid expression or instruction. The parser must
reject invalid combinations and consume all input.

Logical continuation is not implemented by this lexer.

## Diagnostics

C1-L001 Invalid UTF-8.
C1-L002 Embedded NUL.
C1-L003 Illegal character.
C1-L004 Unterminated TEXT.
C1-L005 Invalid escape.
C1-L006 Invalid newline.
C1-L007 Invalid control character.

Lexical failure returns no usable token stream.

Diagnostic messages do not reproduce complete literals.

## Performance

Initial implementation uses a source-integrity preflight
followed by lexical recognition.

This is an experimental correctness-oriented design.
Allocation, throughput and potential single-pass
validation improvements require measurement.

The qualified R4 runtime is not invoked by this package.

No comparative performance acceptance is established.

## Remaining specification

Exact source-size and token-count bounds.
Complete canonical reserved-word inventory.
Legacy-word policy in identifier positions.
Logical newlines and multiline clauses.
Complete grammar and semantic validation.

This bounded lexer does not certify complete canonical
manuscript validity or authorize canonical execution.
