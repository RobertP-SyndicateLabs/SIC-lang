# FRESH.6 — proposed public grammar (Creator decision draft)

Status: **preferred design phrase agreed by Creator, 2026-12-30; proposal only**. No parser, grammar, semantic, runtime or
repository change is authorized by this document. Current maintained
source: 540cd017fc7090c27f6e1944537b5027230982f7, tree
706d4c36c212d0002a614fd42e2e71036c7d95f9.

## Recommendation

Retain the ordinary WORK invocation and add one explicit contextual
clause:

```sic
SUMMON WORK Reassess
    WITH SIGIL threshold
    RENEWING OBSERVATIONS
```

Read aloud: summons Reassess with threshold, renewing observations.
The clause requests a new, independently admitted observation scope.
It does not repair an old SIGIL, restart the host lifetime, bypass
authority, change the freshness policy or automatically retry.

Why this form: SUMMON WORK is already the language's explicit
computation boundary. RENEWING OBSERVATIONS describes the additional
action performed by this invocation; it is neither a second WITH
clause nor a new type or global freshness reset. Ordinary SUMMON WORK
and existing OBSERVE expressions remain unchanged.

## Grammar delta (illustrative EBNF)

```ebnf
invocation =
    "SUMMON", "WORK", identifier,
    [ soft_lines, argument_clause ],
    [ soft_lines, seal_clause ],
    [ soft_lines, context_argument_clause ],
    [ soft_lines, renewal_clause ],
    [ soft_lines, result_clause ] ;

renewal_clause = "RENEWING", soft_lines, "OBSERVATIONS" ;
```

Recognition should be contextual, ASCII case-insensitive exactly
where this fixed clause is structurally expected. Existing identifiers
named renewing or observations must not become globally reserved.
Qualify before/after parser and semantic compatibility, including
identifier case, ordinary invocation, multiline clauses, incomplete
phrases, duplicate clause, misplaced clause, and historical ambiguity.
The first qualified implementation should reject renewal paired with
seal, inherited context or TO ALTER rather than assuming it supports
them. Acceptance of syntax is not permission to execute unsupported
features.

## Example of intended use

The following is **proposed source**, not executable maintained SIC.
It displays the reading immediately, waits, then explicitly invokes a
new observation scope. The target actually observes before it decides.

```sic
LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL renewal_demo.
MODE CHANT.
PROFILE CIVIL.

WORK Reassess
    WITH SIGIL threshold AS INTEGER:

    SIGIL free BE OBSERVE "memory.available"

    DISCERN free IS GREATER THAN threshold:
        SAY: "STARTING BIG JOB"
    OTHERWISE:
        SAY: "NOT ENOUGH MEMORY"
    CEASE DISCERN

CEASE WORK.

WORK MAIN:
    SIGIL threshold BE 300000
    SIGIL free BE OBSERVE "memory.available"
    SAY: "free memory (kB): " + TEXT(free)

    AWAIT 6 SECONDS

    SUMMON WORK Reassess
        WITH SIGIL threshold
        RENEWING OBSERVATIONS

    SAY: "DONE"
CEASE WORK.
```

The last SAY is independently admissible, never an assertion that a
job is permitted later. The two messages about a job describe a
simulated decision only.

A repeated observation display is another intended use:

```sic
WORK Display:
    SIGIL available BE OBSERVE "memory.available"
    SAY: "free memory (kB): " + TEXT(available)
CEASE WORK.

WORK MAIN:
    SIGIL cycles BE 0
    SIGIL initial BE OBSERVE "memory.available"
    SAY: "free memory (kB): " + TEXT(initial)

    REPEAT WHILE cycles IS LESS THAN 3:
        SUMMON WORK Display RENEWING OBSERVATIONS
        cycles BECOMES cycles + 1
    CEASE REPEAT

    SAY: "DONE"
CEASE WORK.
```

This is illustrative and follows the bounded FRESH.6 repeated-display
profile (one direct renewal call per iteration, only ordinary root
mutations in the remainder of the loop body, independent Boolean
guard, no local establishments, nested loops/branches, captures or
AWAIT in the loop body). AWAIT between top-level renewals is admitted;
a practical periodic monitoring loop needs an additional independently
qualified sleep/continuation rule. Repeated observation-dependent
decision WORKs currently refuse the next renewal after the first
decision, preserving that prior action. Do not promise general
monitoring-with-action just by allowing repeated fresh sampling.

## Mandatory semantic contract

1. Explicit renewal always establishes the new generation, whether
   the prior observation is still valid or expired. The first bounded
   implementation requires the designated WORK to begin with an
   ordinary numerical OBSERVE establishment and actually reacquire
   a fresh sample. A WORK that does not observe is not admitted. A provider
   failure, cancellation, invalid or incomplete history refuses;
   no automatic retry or bypass.
2. Observation/provider authority belongs to the host; the clause
   creates no authority. Retired snapshots and all their associated
   metadata remain immutable. Original observations and derived
   values keep their original expiry even when their numerical
   payload equals a new reading.
3. Arguments are evaluated in source order with normal accounting and
   cancellation, and independent ordinary values alone transfer.
   No stale/protected value, observation-dependent control,
   unresolved reachability consequence, hidden storage, or unproved
   effect crosses the admitted boundary.
4. Independently proven total operations can discharge only their own
   otherwise conservative failure consequence when the result does
   not influence continuation. The exact research rules admit only
   full-domain identities ordinary INTEGER x + 0 or x - x and
   conservatively bounded literal + TEXT(INTEGER reference) rendering;
   still retain provenance of the computed value. Division by an
   observation-dependent denominator, overflow-prone expressions,
   dependent branch selection, and unresolved failure possibilities
   cannot be silently discounted. No blanket clearing of reachability.
5. Each invocation owns a distinct scope and frame, preserving
   cumulative existing logical charges, resource budget, cancellation,
   prior accepted actions and original host lifetime. Independent
   loop counters and guards qualify only within demonstrated bounds;
   the research cap is 64 renewals and ordinary cumulative budget.
   No unbounded reset, restart, or hidden new budget.
6. An accepted observation-dependent action retains generation,
   deadline and acceptance metadata. Freshness/cancellation are
   checked at its defined actual commit point. A historical result
   is not authorization for arbitrary later publication or action.
7. A returned observed value retains its generation/deadline. Normal
   subsequent use may refuse when stale. Independent continuation
   does not revive any retired-scope binding or dependent decision.
   Unsupported state/effects refuse; no silent fallback.
8. Canonical execution remains default. Existing Runic explicit
   routes remain unchanged; no automatic dispatch or Runic support
   implied. Production syntax/API and implementation require exact
   qualification, compatibility, diagnostics, AIC pin/schema update
   and independent review plus explicit authorization.

## Alternatives not recommended

- A bare RENEW statement: unclear which frame/scope it affects and
  risks appearing to refresh all retained values.
- Automatically renew every late OBSERVE: changes established
  programs and could conceal provenance or invalidate earlier decisions.
- SUMMON WORK Reassess ANEW: concise but ambiguous about what is
  actually renewed (whole WORK vs observation scope).
- WITH FRESH OBSERVATIONS: reads well alone but duplicates WITH when
  explicit arguments already appear; might imply a supplied snapshot
  rather than an explicitly new acquisition.

Creator agrees with the preferred phrase. A distinct authorization
is still needed for a production candidate implementation, its scope,
qualification, publication and eventual merge. Approval of the phrase
is not authorization to change the parser or runtime.
