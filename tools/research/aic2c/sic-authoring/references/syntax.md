# Bounded examples

All manuscripts begin with LANGUAGE "SIC 1.0"., GRAMMAR CANONICAL.,
SCROLL <identifier>., MODE CHANT., PROFILE CIVIL. as in the fixtures.
WORK MAIN: ... CEASE WORK. is the canonical entry point. Typed arguments
are declared WITH SIGIL name AS INTEGER, and a typed return obligation
with MUST YIELD INTEGER:. BESTOW returns that value. SUMMON WORK with
TO YIELD SIGIL binds the returned value in the caller. DISCERN ...:
OTHERWISE: ... CEASE DISCERN expresses branches. SAY: emits output;
RAISE OMEN expresses failure. A CHECK pass does not guarantee a policy
will admit the supplied inputs.

Bundled, synthetic manuscripts:
- [Reserve](../assets/reserve.sic): CHECK accepts; canonical execution
  prints `reserve accepted` then `35`. Direct named Calibrate with
  120 85 returns 35. Direct 120 115 returns 5 and bypasses MAIN policy;
  it is not equivalent to canonical invocation of the changed workflow.
- [Quotient](../assets/quotient.sic): direct Compute -7 3 prints -2.
  Zero divisor fails with C1-R010 and no result.
- [Remainder](../assets/remainder.sic): direct Compute -7 3 prints -1.
- [Fraction text](../assets/fraction.sic): canonical outputs -3/4 and
  3/1. No decimal rounding or typed JSON FRACTION.
- [Policy refusal](../assets/refuse.sic): CHECK accepts, canonical
  execution refuses insufficient_capacity with no stdout.
- [Unknown reference](../assets/unknown.sic): CHECK refuses C1-S004.
- [Nested call](../assets/nested.sic): canonical prints 13, CHECK accepts,
  opt-in Runic Outer refuses unsupported nested WORK, no stdout.

Examples are static teaching resources. The commands below assume a
trusted approved executable and explicit authorization for the chosen
local action. Replace source.sic with a specific named approved path.
```sh
sic analyze --canonical source.sic
sic run source.sic
sic runic source.sic Calibrate 120 85
```
Do not execute refusal examples unless explicitly exercising the fixture
in an isolated environment. Native static admission alone is not an
independent behavioral oracle.
