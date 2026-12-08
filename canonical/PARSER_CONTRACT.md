# SIC C1-P1 Experimental Structural Contract

Status: Experimental implementation candidate.
Authority: Design Checkpoint II and C1-L1.
Canonical adoption: Pending.

## Architecture

Parse invokes the qualified canonical Lex function.

It produces a structured manuscript, undertaking,
instruction and expression representation.

It does not execute SIC or implement another runtime.

Existing R4 arithmetic, storage, value representation
and runtime machinery remain unchanged.

## Recognition

The complete manuscript must be recognized.
Lexical and structural failures return no manuscript.
Invalid instructions in nonexecuted branches fail.
Unknown instructions are never silently ignored.
No legacy fallback is implemented.

## Structural boundaries

Headers occur in their specified order.
Header declarations end with periods.
WORK concludes with CEASE WORK.
A period follows the outer WORK closure.
Nested closures do not require periods.
Simple instructions end at logical newline boundaries.
Blank lines and comments do not create scope.

This experimental subset rejects periods following
simple instructions.

## Expression normalization

Symbolic and literary comparisons lower to identical
operation names in the structured representation.

Arithmetic is not evaluated by the parser.
Integer literals remain textual.
Comparison chaining is rejected.

Precedence, highest first:

1. Literals, references and grouping.
2. Arithmetic negation.
3. Multiplication, division and remainder.
4. Addition and subtraction.
5. Comparisons.
6. NOT.
7. AND.
8. OR.

Binary arithmetic and logical operators associate left.

Short-circuit evaluation is a semantic obligation
to be implemented and qualified later.

## Continuation

Physical newline tokens are retained by the lexer.

The parser supports continuation:

- After BE and assignment TO.
- After SAY colon and BESTOW.
- After binary operators and unary operators.
- After parameter and argument commas.
- Before eligible WORK and SUMMON clauses.
- Inside grouped expressions.

Multiword comparison phrases remain contiguous
within a physical line.

Outside grouping, a leading binary operator following
a completed expression is rejected.

## Bounded vocabulary

This implementation preserves the qualified C1-L1
keyword classifications without altering the lexer.

Contextual versus globally reserved vocabulary
remains subject to subsequent reconciliation.

REPEAT WHILE and CEASE REPEAT follow Checkpoint II.
Earlier WHILE and CEASE WHILE specimens remain
historical candidates requiring explicit reconciliation.

No full-language vocabulary adoption is asserted.

## Semantic boundary

The parser does not certify:

- Exactly one MAIN.
- Unique undertaking or parameter names.
- Binding declaration or mutation eligibility.
- Operand and result types.
- Invocation arity.
- Mandatory return fulfillment.
- Ownership or confidentiality.
- Runtime failure and effect behavior.

Those responsibilities belong to semantic validation
and qualified R4 integration.

## Experimental guards

Source size: 4 MiB.
Token count: 500000.
Recursive parser nesting: 256.

These are provisional frontend engineering limits,
not previously ratified SIC language limits.

Flat expression tree depth and semantic traversal
resource budgets require subsequent qualification.

## Diagnostics

C1-P001 Unexpected grammatical token.
C1-P002 Missing expected token.
C1-P003 Invalid manuscript header value.
C1-P004 Invalid passage closure.
C1-P005 Invalid instruction boundary.
C1-P006 Invalid expression.
C1-P007 Experimental parser resource limit.

The implementation reports the first detected failure.
Unexpected implementation faults are not converted
into ordinary source diagnostics.

## Qualification boundary

Successful parsing is not successful execution.

FirstLight structural recognition does not certify
its computational results.

Parser benchmarks include lexical recognition.
They do not measure execution-engine performance.

No canonical adoption or broad release is authorized.
