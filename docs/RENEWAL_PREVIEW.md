# FRESH.8 observation renewal preview (isolated candidate)

This isolated candidate adds a contextual invocation suffix to Canonical SIC:

```sic
SUMMON WORK Reassess
    WITH SIGIL threshold
    RENEWING OBSERVATIONS
```

CHECK admits this syntax only in the bounded renewal manuscript profile.
The ordinary `sic run` route, both Runic previews, and `sic stream`
explicitly refuse renewal-bearing manuscripts before execution. Existing
ordinary manuscripts retain their semantics. Renewing calls
are per-site; an ordinary call to the same WORK reuses the current
observation scope, and refuses if it has expired. No implicit fallback.

Run the isolated candidate with
`sic renewal-preview <manuscript.sic>`. The command explicitly grants
the existing host memory provider; only `OBSERVE "memory.available"`
is in this profile. The five-second maximum age is unchanged. Actual
actions are **simulated** into an owned, in-memory historical ledger;
no arbitrary writer or callback becomes an action executor. After
completion or refusal the CLI emits a JSON report, not a current
recommendation or authority to launch a job. The report preserves
accepted historical events with generation, acceptance timestamp,
and observation deadline (null for independent MAIN messages). The
external report writer can fail and may block; no external writer
atomicity, timing, or effect guarantee is claimed.

MAIN may establish one initial observation, ordinary INTEGER bindings,
total discarded arithmetic, simulated SAY, independently governed AWAIT,
ordinary or renewing calls, and a bounded (ordinary step limit) loop
with an independent INTEGER comparison and independent mutations.
After explicit renewal, retired observed bindings and aliases cannot
be read or reassigned. CHECK reports the retired reference, including
possible retirement after loops. No context acquisition, seal, protected
payload, TO ALTER, return capture, nested loop, loop-local establishment,
or other effect is admitted in this profile.

Target WORKs begin with ordinary memory observation and take only
ordinary INTEGER parameters; they return nothing and contain only
proved-total INTEGER establishments, total SAY displays and ordinary
INTEGER decisions. Two-way decisions still require equal per-action
logical charges and count. A one-sided DISCERN needs no OTHERWISE;
its true branch emits historical SAY records, and its false branch
emits none. Every branch instruction must remain a proven-total SAY.
Both choices execute the same private display calculations and final
freshness/cancellation checks, consuming identical logical steps and
historical slots. The false choice does not publish placeholder text.
This preserves budget and capacity independence of continuation.
A silent decision can therefore refuse if freshness expires or a
logical limit is reached, exactly as its visible counterpart can. No blanket discharge of caller
control, failure consequences, or expired bindings occurs. Arbitrary
addition/overflow and variable divisors are not assumed total. Internal
totality remains conservatively restricted to atomic INTEGER values,
full-domain identities and exact division by a nonzero literal, plus
bounded INTEGER-to-TEXT displays. These are research admission limits,
not general SIC language rules.

The original host lifetime and canonical cumulative one-million logical
step cap govern every generation. A distinct scope is derived directly
from that lifetime for each explicit renewal; no chain of old contexts
or frames accumulates. The historical simulation report is limited to
1,024 logical historical slots, irrespective of whether a one-sided
decision actually displays each record and independently of their payload, and each rendered text
has a fixed worst-case bound (4,096 literal bytes plus largest supported
signed INTEGER rendering). This bounds report memory separately from
logical renewal count; it is not the former 64-renewal limit. The
preview also limits source to 1 MiB. No arbitrary long-running daemon,
physical timing equivalence, general observation/provider authority,
confidentiality across time/failure/source diagnostic channels, or
production action-publication guarantee is established.
