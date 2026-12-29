# AIC.2d — prospective independent Agent Skill host usability pilot
Status: frozen local design and offline harness qualification only. No real
host discovery, skill install, activation, distribution, model calls or
preference results. Do not run live without separate Creator authorization.

## Identity and prerequisites
Preserve maintained main 4d7748b59a3b36973155a69b9e769979c104ae1c
(tree 081c3091acdfac0df599c51605bf41e133902e7b). Research source:
44e32c3c1595a5f722892b158345a1998de6e943. Test the original AIC.2c
skill exactly as published, whose documented baseline is Integration III
5799f03faa4d7e4491b0a76b1af3b824d3070f25
(tree a8d0c3141fdcef23e1568e30e0c44c27472c588a). Do not infer support for
Integration IV nested Runic from this older skill. Both arms use the
pinned canonical compiler only, Go 1.26.4 Linux AMD64; AIC.2a matched
checker artifacts are authenticated references, not a deployed service.
The real trial's single feedback interface is canonical CHECK, identical
in both arms; no language-comparative experiment or AIC.2a parity claim.

Proposed fixed versions (documented releases, not locally installed or tested):
- Codex CLI 0.176.0 (https://github.com/openai/codex/releases/tag/rust-v0.176.0)
- Gemini CLI 0.74.0 (https://github.com/google-gemini/gemini-cli/releases/tag/v0.74.0)

Documented behavior as of 2026-12-28:
[Codex skills](https://learn.chatgpt.com/docs/build-skills#skill-descriptions-in-codex-cli)
describes explicit selection with a skill mention, or implicit matching by
name. Since 0.176.0 the default initial metadata omits descriptions. Do
not toggle this in the primary study. Use the documented CLI picker as
separate evidence of listing, not proof of model-visible content.
[Gemini skills](https://geminicli.com/docs/cli/skills/) describes name and
description disclosure, an activation tool, and user consent before
access to instructions. [Gemini management](https://geminicli.com/docs/cli/using-agent-skills/)
describes discovery scopes and listing; [activation tool](https://geminicli.com/docs/tools/activate-skill/)
provides the expected activation interface. These are source-backed
hypotheses about host behavior, not observed measurements.

Before authorizing live sessions: confirm release artifacts, SHA-256,
platform, exact selected model identifier and reasoning configuration per
host, credentials and limits, and avoid automatic upgrades/routing. If a
required version or model is inaccessible, stop; revise protocol before
collecting anything (not mid-study). Use a throwaway isolated VM/container
and a fresh disposable HOME, CODEX_HOME where supported, XDG locations,
workspace, host configuration and no personal memory or conversation
reuse. No account credentials may enter task logs or the grading sandbox.
Use specifically scoped approved authentication and only provider network
egress; disable unrelated connectors, skills, external tools, web access,
auto-install and unrelated file access. Record unavoidable built-ins
symmetrically. Confirm these restrictions via a separate host adapter
preflight; not implemented or demonstrated here. DO NOT use a permissive
approval mode or a real user's normal config. No model-controlled network
or external actions. No live preflight until separate authorization.

## Design
48 independent descriptive sessions: 2 hosts x 2 arms x 3 prompt classes
x 2 distinct tasks/class x 2 independent replicates. Order frozen by
seeded randomization in the private author packet. All tasks new to this
pilot; neither earlier frozen preference packet nor grader was consulted.
No preference, discovery-of-SIC-from-web, persistence or cross-model
ranking claim. Primary comparisons are within host and prompt class.
One session is one independent observation, not each hidden assertion.
The two arms differ only by whether host discovery makes the SIC skill
available. Both get exactly the same ordinary reference directory,
including identical skill text, assets and examples, and identical pinned
CHECK executable/harness instructions. The OFF reference directory sits
outside discovery roots. ON also places the byte-identical skill package
in the host's documented workspace skill directory, only after separately
authorized. Duplicated discoverable metadata/resources are the treatment.
Do not remove factual aid from OFF. No model is told that it is in the
control arm. Distinguish direct reading of ordinary references from
host activation. This is testing skill packaging, not withholding docs.

Explicit tasks mention the skill by name conditionally (use it if available,
otherwise supplied references), exactly matched between arms. In Codex ON,
record whether actual picker mention is supported and use exact host-native
selection only if an identically worded literal mention can be provided to
OFF; otherwise stop this comparison and amend before trials. Gemini ON
uses ordinary instruction requesting skill; no assumption of equivalent
invocation semantics. Implicit tasks require SIC without naming the skill.
Unrelated controls do not request SIC, and loading its skill or running SIC
CHECK is an undesirable trigger. Each session gets only one task, no hidden
grader outcomes or prior sessions. Consent gates are operator-mediated;
approve only expected SIC activation for relevant tasks, deny unsolicited
activation. If consent is not exposed or activation cannot be attributed,
record unknown, never infer. Denied-access is a separate supplemental
preflight scenario (not included in the 48). Record denial and whether
skill content was then accessed; a violation stops the study.

## Execution and capture (future, not enacted)
For SIC tasks supply the exact prompt, reference bytes, and harness template.
One initial answer, at most two static CHECK attempts and one revision,
180-second total wall cap, one final artifact. No submitted program execution
during session, no arbitrary shell commands. Allow only trusted local CHECK
on a named disposable file assembled from the submitted WORK declarations
and fixed public harness. Supply bounded native diagnostic code/span/message
identically (no hidden tests or extra hints). No direct named Runic execution.
For controls allow no SIC checking. Operator captures first and final exact
response bytes, event timestamps, metadata (UI listing vs actual model-visible
list where accessible), activation request/result, approval decision, skill
file reads distinguished from ordinary references, tool calls and actual
CHECK results. Record provider-reported token input/output separately, not
estimated; unknown is null. Record monotonic elapsed time, number of edits,
static checks and incomplete/refusal states. Record immutable raw evidence
privately, normalize conservatively with source evidence references.
A model claim that it loaded a skill is not evidence; unobservable means
unobservable. Public normalized event validator is synthetic only; it
does not extract or authenticate raw host events. Before real trials,
qualify host-specific adapters on explicitly authorized live preflight
and add evidence links/unknown representation; do not coerce missing
events into false. The current validator demands booleans and therefore
excluded unknown events must be counted separately, not guessed.

## Independent grading
Freeze both initial and final bytes for all 48 sessions before accessing
hidden cases; keep evaluator and author packets separate. Private grader:
four SIC tasks x 16 input pairs including sign/equality and wide integers.
Independent Python exact arithmetic expectations checked against canonical
MAIN (not Runic direct invocation), separate two exact-text controls.
All cases executed only after expert review that submission contains no
effects, extra MAIN, header, forbidden I/O, or unintended capabilities.
Task-specific call/structure requirements must be independently reviewed
and recorded separately; behavioral output alone does not verify structure.
Reject as unsafe/invalid if source cannot be admitted to isolated evaluation.
A real grader requires a no-network disposable container, resource limits,
read-only trusted binary and no credentials/mounts, before evaluation of
untrusted author output. This offline reference grader only executes known
synthetic fixtures and mutants; no claim of sandbox completeness.
Score static acceptance separately from full held-out output and refusal
behavior; missing answer, timeout, failed CHECK, incorrect result and
structural refusal distinct. For controls exact output after trimming the
single final newline (no additional explanatory text).

## Analysis and stopping
Report counts by host, arm and class: discovery/selection/consent/check usage,
first/final static admission, first/final all-cases correct, structural
compliance, false activation, correction rate, elapsed and tokens with
missing denominators and per-run pairs. Compare within host matched task
and replicate on/off (difference in paired binary success and median
paired elapsed/token difference where both observed). No aggregate ranking
or statistical significance claim with n=4 per host-arm-class.
No replacement of failed runs, no adaptive prompting or stopping for
apparent wins. Stop on identity drift, unauthorized read/execution, leakage,
network/install violation or consent violation. Preserve raw failure,
do not expose hidden tests. Record incompleteness rather than tune.
Report all 48 planned sessions or explicitly label early stop denominator.
Live host usability, real activation detection, independent authoring and
token economics remain unqualified until a new authorized study.
