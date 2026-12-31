# COV.4 - independently admitted typed Runic research

Research candidate only. No production adoption, grammar expansion, automatic
route selection, or canonical fallback. Maintained `runic` and `runic-nested`
routes retain the exact original v3 INTEGER representation and scope.

`sic runic-typed-research <file.sic> <WORK> [typed arguments ...]` selects
an ordinary named nonsealed/noncontextual WORK in a fully CHECKed canonical
manuscript, not MAIN. It accepts independently typed INTEGER and BOOLEAN
parameters; signed decimal integers use the existing exact parser, Boolean
arguments are the exact lowercase strings `true` or `false`. Completed Boolean
returns use the canonical lowercase rendering. There is no INTEGER/BOOLEAN
coercion. For example:

```sic
WORK Select WITH SIGIL enabled AS BOOLEAN, SIGIL demand AS INTEGER MUST YIELD BOOLEAN:
SIGIL admitted BE enabled AND demand > 0
SUMMON WORK Preserve WITH SIGIL admitted TO YIELD SIGIL result
BESTOW result
CEASE WORK.
WORK Preserve WITH SIGIL value AS BOOLEAN MUST YIELD BOOLEAN:
BESTOW value
CEASE WORK.
```

The v4 private record bundle explicitly binds each local slot's domain and
each WORK return domain. The existing record vocabulary is interpreted in a
separate evaluator with a genuinely typed operand stack (BOOLEAN values are
not a shared condition flag or INTEGER 0/1). AND/OR consume the left operand
only on the evaluated RHS path; the skipped path keeps the typed value.
Boolean equality/inequality accept only BOOLEAN pairs; ordered comparisons and
arithmetic remain INTEGER. Mutation and by-value captures check the declared
domain; freshness/authority restrictions and call obligations remain shared
with the canonical invocation boundary. The separately admitted producer,
independent source matcher, typed flow analysis and exact regeneration bind
the private numeric records and provenance to the canonical checked source.
The candidate retains the existing structural and graph/storage limits.
This is neither a portable wire format nor an externally executable untrusted
bundle API. Scope excludes FRACTION/TEXT/collections, effects, recursion,
observation, protected/ephemeral bindings, sealed/contextual work and renewal
manuscripts. AIC remains static CHECK only and confers no typed execution
authority.
