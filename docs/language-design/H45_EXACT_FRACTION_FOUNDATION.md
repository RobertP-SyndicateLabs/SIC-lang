# H.4d.3b Exact fractional kernel candidate

This internal foundation retains mathematical fractions as normalized,
immutable pairs of existing SIC INTEGER values. A denominator is strictly
positive and nonzero; zero has the unique representation 0/1. A whole
fraction remains a fraction until explicit exact INTEGER extraction.

Addition, subtraction, multiplication, division and ordering operate
without binary64 conversion. Each retained reduced component is bounded
by the existing INTEGER bit ceiling. Binary arithmetic may temporarily
require cross-products twice that ceiling plus one bit for addition.
These are magnitude bounds, not total host allocation or time guarantees.

No existing INTEGER division, historical floating behavior, grammar,
value-domain dispatch, structured JSON, publication or protection
contract changes. The fraction kernel is not manuscript-accessible.
Internal n/d rendering is lossless but does not establish public syntax.

Before language integration, establish explicit construction and
conversion semantics, type validation, lifetime accounting, protected
consequence admission, and serialization policy. No canonical keyword
is adopted by this checkpoint. Native qualification remains pending.
