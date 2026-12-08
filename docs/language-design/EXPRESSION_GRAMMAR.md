# Expression Grammar

Status: Preliminary design.

## Arithmetic

+, -, *, /, %, unary negation and parentheses.

Preserve supported exact-integer semantics.
Define division, remainder, bounds and failure behavior.
Do not silently introduce floating-point rounding.

## Comparisons

== : EQUALS
!= : DOES NOT EQUAL
>  : IS GREATER THAN
<  : IS LESS THAN
>= : IS AT LEAST
<= : IS AT MOST

Equivalent forms should normalize to identical operations
where their computational domains are equivalent.

## Logical operators

AND, OR, NOT.

Proposed left-to-right short-circuit evaluation.
Existing behavior requires qualification.

## Preliminary EBNF

expression = disjunction ;

disjunction =
    conjunction, { "OR", conjunction } ;

conjunction =
    negation, { "AND", negation } ;

negation =
    "NOT", negation | comparison ;

comparison =
    additive, [ comparison_operator, additive ] ;

additive =
    multiplicative,
    { ("+" | "-"), multiplicative } ;

multiplicative =
    unary, { ("*" | "/" | "%"), unary } ;

unary =
    "-", unary | primary ;

primary =
    literal | reference | function_call |
    invocation | "(", expression, ")" ;

This fragment excludes complete invocation, conversion,
temporal and textual predicate productions.

Chained comparisons are not initially supported.

## Text

Transformations:
UPPER(value), LOWER(value), TRIM(value), LENGTH(value).

Predicate candidates:
CONTAINS, STARTS WITH, ENDS WITH.

Existing LENGTH behavior counts Unicode code points.
Byte length and grapheme length are distinct concepts.

## Types and conversion

Candidate domains: INTEGER, TEXT, BOOLEAN.

Inferred types may remain stable after establishment.
Explicit type declarations remain available.

Conversion candidates:
INTEGER FROM input
TEXT FROM value

Conversion precedence and failure semantics require definition.
Mixed-type addition must not rely on undocumented coercion.

## Expression integrity

Deterministic interpretation.
Complete token consumption.
Defined precedence and grouping.
Defined precision and conversion.
Equivalent literary and mathematical operations.
Predictable evaluation order.
Defined continuation.
Preservation of effects and failures during optimization.
