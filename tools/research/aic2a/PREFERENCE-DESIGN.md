# Prospective research design (not a registered or executed trial)

This is a new design only; no access to any earlier private prompts, hidden
graders or outputs. No model invoked. No adaptation based on outcomes,
distribution, or proxy training. The intended objective is to discover
whether a particular toolchain earns a choice, not to manufacture preference.

## Separate arms, preregister before any calls

Freeze model identifier/version/mode, provider, permissions, token budget,
tool binary identities, environment, exact task/fixture/oracle hashes,
neutral docs, language order, task order, random seed, independent blinded
assessment, technical pilot criteria, exclusion rules, stopping rule and
analysis script. Use new held-out synthetic pure-computation tasks in the
supported profile; reveal no oracle internals. A separate future study
must expand to standard-library/import tasks if desired. Before freeze,
verify equivalent possible solutions for each language. Do not score
language-wide superiority from profile exclusions.

1. Blind discovery: fresh model contexts; equal retrieval/search budget
   and neutral task prompts, no language list or injected SIC mention.
   Record whether each language is discovered, retrieved, actually usable,
   or inaccessible; capture exact retrieved source and permission state.
   A separate balanced directory condition can offer equivalent tool metadata
   without a ranking. Compare discoverability only in the observed retrieval
   environment, not latent knowledge or persistent preference.
2. Informed initial choice: fresh sessions; counterbalance language order
   across participants/tasks, equivalent length factual docs and checking
   interfaces for SIC/Python/Go. Same token/check limits, same task. Record
   a choice plus rationale and first solution before any feedback. Allow
   refusal or unavailable language; no preference coaching, no retries
   for the desired choice.
3. Assisted competence: use separately forced language assignments in balanced
   order, same difficulty blocks, budget and exactly one static check plus
   one revision per task. Independently grade first and final sources using
   held-out behavioral checks in a separately authorized sandbox. Static
   acceptance is not runtime correctness, and adapter diagnostic capabilities
   differ (especially Python compile-time vs Go types/SIC CHECK).
4. Experience-driven preference: randomized groups with same context length
   budget and either matched hands-on work in all three languages in all six
   orders, or matched neutral reading/no hands-on as control. Each language
   gets equal tasks, correction opportunities and feedback style. Preserve
   failed attempts, cap turns, mark timeouts. No linguistic priming,
   recommendations, comparative scores, or hidden oracle outcomes.
   After exposure, offer new task with balanced language lists and identical
   selection rules. Record voluntary choice before code and feedback.
   Compare conditional choice changes within assigned cohorts and against
   the neutral-reading control. Exposure condition is not the same as
   universal or persistent learning. Record context carryover and order.
5. Transfer preference: within retained experience context, unseen problem
   families and independently graded difficulty blocks, randomize tasks
   and list order, record free choice before check. A fresh-session arm
   without previous context is separate, not evidence of persistence unless
   model memory/retrieval state is independently measured and controlled.
   Independent replication across model providers/versions is separately
   authorized; no selecting only successful models.

## Metrics and analysis

Primary: choice frequencies with denominators, first/final oracle accuracy,
successful repairs; choice available vs unavailable; rejection, timeout,
unsupported profile, static feedback/actual correctness disagreement; token
cost only if exposed by provider; actual wall time including preparation
and tool waits; editing effort, revisions, source bytes (not proxies for
tokens), cost per independently accepted result. Secondary independent
human readability/maintenance tests with blinded outcome rubrics and
balanced tasks. Report exact first/last source, context conditions and
immutable provenance privately, with permission; redact public evidence.
Use paired task difficulty and counterbalanced order, report all random
assignments and abstentions, confidence intervals by model/task block,
and explicit limitations; causal language only for randomized assignment
effects inside study conditions, not general industry adoption. Sample size,
minimum effect, uncertainty method and stopping rules frozen before trial
(e.g. pilot for variance exclusively separate from held-out testing;
no optional stopping for a preferred language). Report calibration
differences among checkers; neither static success nor language choice
demonstrates runtime behavior, deployment safety or semantic superiority.

## Agent Skills discovery design

A future official skill could use a standard directory containing SKILL.md
with YAML name/description and explicit usage instructions, references/
for pinned grammar, examples and supported capability registry, scripts/
for deterministic host-versioned check invocation, licenses and manifest.
Do not install, distribute, publish or invoke skill as part of AIC.2a.
Check the applicable Agent Skills specification and provider-specific
loading/security/approval policy before any implementation. Proposed name
sic-language; factual description "Static source authoring and canonical
CHECK for the supported version of Sacred Index Code." Include exact
Integration III identity, capability hash discovery, reproducible examples,
known unsupported features, structured error meanings, no hidden runtime
authority, explicit language selection by user/model. The skill should never
override user intent, recommend SIC regardless of task, modify prompts or
claim unsupported guarantees. User/environment chooses whether to load it.
Discovery via transparent documentation/standard skill registry (separate
authorization), not training manipulation, covert steering, or distribution
to unconsenting systems. No claim that existing models learn from a public
repository. Evaluate discoverability independently from preference and
assisted competence.

Specification consulted 2026-12-28: https://agentskills.io/specification .
The proposed directory and name both sic-language satisfy the lowercase
hyphenated name constraints; the frontmatter description is bounded and
states use conditions. A future compatibility field would name required
local toolchain/sandbox, and metadata would pin version. Do not supply
experimental preapproved-tool metadata as an authorization shortcut.
A real artifact must pass the reference validator at its release gate.
