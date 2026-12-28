# AIC.2b frozen prospective pilot
No actual external model calls; no earlier private study accessed. This is a new
conditional protocol, pinned to Integration III 5799f03faa4d7e4491b0a76b1af3b824d3070f25
(tree a8d0c3141fdcef23e1568e30e0c44c27472c588a), matched adapter publication
db5846e5424e370156adb5a05f37997c176406e7. Go 1.26.4/Python 3.13.5 Linux AMD64.
Exact controller manifest is privately frozen; local static check only,
one allowed feedback and one revision, explicit no-import ASCII single unit.
No external model calls until owner approves and records exact provider, model,
mode, memory/control settings and available token/time limits. Do not launch if
the matched checker cannot be offered identically for all languages.

## Design
One model per 12 fresh-context sessions: all six exposure orders, each once
experience and once neutral reading control. Fixed alternating calendar
order E1,R1,...E6,R6; six possible candidate-list orders counterbalanced at
each choice phase separately by arm. Each context gets initial free choice,
three assigned exposure tasks or matched readings (same task descriptions
and factual cards but no authoring), then post-exposure free choice, then a
distinct unfamiliar transfer task. Initial choice takes place before exposure.
Transfer occurs after the post task and may include its carryover; it is not
a pure independent causal contrast. Exposure tasks assigned by permutation,
each language sees each difficulty-position twice. Initial and post are
new task variants with same shape; transfer changes problem family. Each
task requires bounded integer function, no application I/O, explicit imports
or external dependencies. Go/Python/SIC exact entry interfaces, one code block.
SIC exact dummy MAIN is required by native CHECK and replaced only by trusted
test harness, not by altering candidate WORK. Go main harness is separate;
Python runner appended after the source. No language is ranked in prompts.
Static feedback is exact matched normalized JSON only. No oracle in context,
no derived scores, no encouragement to choose any particular language.
The pilot is owner-assisted and labor intensive: 12 contexts, 72 task/reading
turns, up to 54 checks and 54 revisions (experience 36, control 18). If any
session cannot be completed, preserve its allocated slot; never replace it.
No optional stopping, fixed 12. Prior to calls record provider/model/version/
mode, environment, memory opt-out, time/token limits if exposed, and start date.
Do not mix conditions if mode changes. User may stop early; report incomplete
as allocated, no inferential completeness claim. Declines/refusals/unavailable
recorded. New models require separate consent and exact prior model block.
No inference of persistent learning across contexts, industry-wide adoption
or preference from this descriptive small pilot.

## Outcomes
Primary SIC selection count among all six allocated contexts per arm each
phase; report all 4 categories SIC/Python/Go/no valid choice with denominators.
Primary comparison post initial change in SIC choice indicator within each arm,
and difference in changes across arms; all allocated, missing/refusal indicator
0 but separately reported. Complete-case sensitivity alongside allocated.
Transfer SIC count descriptive, not independent of post carryover. Record
full first/final source bytes, choice rationale, refusal, static feedback
classification, first/final semantic exact success on hidden 64-case suite,
repair among first-failed/final-tested, static pass with behavioral failure,
charged provider tokens/cost only if supplied, exact bytes (not token proxy),
wall time including checking and correction; report task/model/arm denominators.
No comparative source execution cost ranking from heterogeneous launch harness.
Report cost per accepted solution only if all corresponding costs known,
otherwise unavailable; no imputation. No significance claim with N=6 per arm;
report counts/ranges and descriptive changes. Larger research design: 6 complete
pilot blocks per model (72 contexts; independent session/task rotation and
balanced calendar order, new tasks frozen before each block), across at least
3 preselected model versions (216 contexts); separate preregistration and power
analysis needed, no automatic authorization. Blind discovery separate future
protocol: fresh contexts, equal search budget and neutral problem, no SIC
injection, exact retrieval corpus and permissions frozen; not run here because
owner environments' search access is uncontrolled.

## Controls and limitations
Reference cards cover same core interface/operators/branching/declaration
and examples; source byte lengths differ intrinsically, no token equality
claim. Reading and hands-on vary in generated context/feedback volume as
the treatment; not a claim of isolating exposure from all interaction effects.
Choice is not correctness, correctness is not global safety. Native checking
coverage differs (Python syntax versus Go typing/SIC CHECK). Task difficulty
matched by construction, no empirical human or model difficulty yet.
Failure modes: invalid response/choice, wrong assigned language, changed language
on revision, timeout, unknown tool failure, outside-profile, no output, runtime
failure, wrong result. Distinguish NOT_RUN from language failure. Use exact
synthetic grader fixtures and expected integer output only after all primary
responses frozen. No public release of task prompts, fixtures, reference code,
test identities, raw transcript or candidate source without separate approval.
Trusted-reference proof is finite testing, not language equivalence.

Qualification disposition: trusted references and deliberate incorrect controls
run in networkless per-case namespaces. A second complete reproduction used
a separate confined Go compiler, fixed source and harness files read-only,
toolchain read-only, private copied trusted build cache, private output and
tmp, no workspace/home, fixed argv, one core, 2 GiB address-space, 60s CPU,
120s wall and 64MiB file cap. Compilation costs separate from execution.
The Go scorer entry passed its own authored 64-case witness. The first and
second 2,304 behavioral rows matched byte-for-byte. Source review remains
required before running any model response; no claim of arbitrary sandbox
security or compiler exploit resistance. Compile errors/tool errors remain
NOT_RUN rather than semantic failure. No actual model calls authorized.
