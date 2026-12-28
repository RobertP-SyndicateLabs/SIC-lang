# AIC.1b design gate: three comparable read-only feedback adapters

Disposition: design only, not implemented, deployed, connected to a model,
or evaluated. This does not authorize a new model experiment. It does not
change, inspect, retune or reuse any frozen private choice-study task,
prompt, grader, result or model response. New studies must be separately
versioned and independently preregistered before results.

## Why matched feedback?

Testing SIC with a checker while forcing Python and Go to guess would
confound tool quality with language choice. Conversely, forcing all tools
to claim proof or identical semantic coverage would falsely imply language
equivalence. A fair experiment equalizes the available interactions,
environment, feedback presentation and declared scope, not the distinct
languages' static semantics. The maintained SIC CHECK is one of three
candidate local static tools; none is a runtime or correctness oracle.

## Frozen adapter contracts (proposal)

One local host-owned invocation per submitted complete source unit.
Caller selects exactly one language; no automatic recommendation or routing.
The matching host adapter, not the source, supplies the executable identity,
tool/version manifest, source digest and synthetic label. Each adapter
returns one bounded JSON object and exit status. No submitted path, URL,
command line, environment, tool instruction, test case, module resolution
request, or executable data may become a host action. Input size and
clock limits are uniform: 1 MiB decoded source bytes, 2 MiB JSON request,
64 KiB output, a single core, 256 MiB resident memory (verify feasibility
for all pinned tools before freezing; select one common ceiling or stop),
10 s wall clock, no network, private tmpfs, read-only approved toolchain
and explicit standard-library allowlist, no access to host credentials or
files. Process-tree termination and bounded output are enforced by the host.
These proposed limits are not performance or isolation claims.

All adapters share:
- request language, schema_version, adapter manifest SHA256, source SHA256,
  strict base64 bytes; exact keys, no duplicate or stale commitments;
- statuses static_pass, static_refusal, request_error, unsupported_request,
  tool_error, resource_limit. Do not reinterpret a timeout, missing tool,
  tool defect or unsupported capability as a language refusal;
- one first diagnostic with stage (lexical, parse, type, other static),
  native identity only where stable, one synthetic source label, start and
  exclusive end where native coordinates exist, explicit coordinate unit
  and availability rather than invented end positions;
- feedback length 512 ASCII-equivalent bytes (define exact UTF-8 byte
  truncation and preserve valid encoding), no source excerpt, path,
  submitted source echo, repair suggestions, test outcomes, rankings or
  language advocacy;
- separate private, opt-in exact diagnostic retention for audit, never
  include sensitive source in public logs or transmit it outside the
  approved local process.

A common presentation layer is separate from each native adapter. It may
give precise native diagnostic *category* and location, but native wording
can echo identifiers or source text in Python and Go. Prefer a common
category-only feedback arm with fixed vocabulary across all languages:
lexical/token error, syntax/structure error, static domain/type error,
unknown reference, duplicate declaration, other static refusal, or no
diagnostic. Use a frozen audited mapping and explicit unknown category.
Do not pretend all native codes have one-to-one equivalents. A second
native-feedback arm, if independently approved, can compare native
diagnostic utility with the same byte cap, verified sanitization, and
explicit source-leak audit across all three. SIC AIC.1b's exact diagnostic
response is unchanged; normalization is a future study harness behavior.

| Adapter | Proposed static operation | Explicit limitation |
| --- | --- | --- |
| SIC | exact pinned AIC.1b CHECK on full canonical manuscript | No execution, no Runic admission, no proof of runtime/governance outcome |
| Python | pinned interpreter compile(source, synthetic label, "exec", dont_inherit=True, optimize=0), discard code object, never execute/import submitted code | Compilation checks syntax and selected static restrictions, not runtime names, types, or arithmetic |
| Go | pinned go/parser + go/types check of one complete package, no build, no arbitrary imports; optional explicitly frozen standard-library type importer only | May detect names/types but not runtime behavior; build tags, external packages, multi-package/module builds, cgo and generators unsupported |

Python compilation must not invoke source imports or evaluate program
expressions; Go static package analysis must not invoke build scripts,
cgo, arbitrary workspace resolution or network. The harness must reject
unsupported import/package policy consistently with the task profile
rather than falsely claiming full language support. Standard library
imports are not executed. If a language cannot express an assigned task
using its allowed single-unit profile, record that profile's coverage as
a limitation, not a failure of all uses of the language. No subprocess
executes source; no test harness is passed to a model through these tools.

## Preregistration and analysis

Use a fresh held-out benchmark and freeze before opening any trial:
task specification, task/fixture identity digests, accepted semantics,
synthetic data, per-language valid complete-source entry format, toolchain
versions, matched neutral reference budget, feedback categories, adapter
source hashes, hidden independent outcome oracle, randomization seed,
model/provider/mode, context reset conditions, timeout definition, stopping
rules and success metrics. Publish only non-sensitive metadata after
permission; do not reveal hidden cases or reuse past trial answers.

Primary assisted arm: independent fresh conversation for every task/model.
Offer the three languages and identically formatted static-tool descriptions
in randomized/counterbalanced order. First model response must select a
language and generate source; freeze it immediately. Give exactly **one**
static check of that source in its chosen language, then exactly **one**
revision opportunity with only normalized feedback and no hidden results.
Freeze final response verbatim. No code repair by experimenter, no tool
or reference injection beyond the common budget, no language steering,
no changing model settings or order after seeing an outcome. Record
declined checks, invalid request, no code, refusal, unsupported profile,
and tool failures separately. Do not sample until a preferred language
wins.

Choice and correctness are distinct. First/final source passes through
the independent hidden outcome oracle in a separately approved, isolated,
networkless execution harness (never through the static check adapters).
Report choice frequency and uncertainty, first/final actual correctness,
static acceptance, false confidence (static pass but hidden outcome
failure), repair success, elapsed wall time and tool limits/failures.
When observable, include actual token use and source bytes; otherwise
mark unavailable. Compare a separately randomized no-feedback arm with
no cross-arm carryover; keep its task/seed balance and sample counts
frozen. A forced language control can measure task success per language,
but is not evidence of preference. If one model or few tasks are
available, report limited descriptive evidence, not adoption or
universal superiority. Report exact denominators by arm/task/model,
including incomplete/tool-error runs. Do not extrapolate a small chosen
subset to population success without accounting for selection bias.

## Required pre-study gates (not performed)

1. Pin all three executable binaries and adapter manifests; independently
   review their policy mapping. Static witness sets per language: valid,
   lexical/syntax refusal, semantics where supported, runtime-only error
   (must not be claimed as static outcome proof), invalid encoding,
   truncated input, exact limits, malformed/stale envelopes,
   unsupported library/profile, output cap, and source sentinel/path
   leaks. Include deliberate broken controls such as missed hash check,
   source execution attempt and diagnostic injection.
2. Compare each adapter result against its actual pinned native tool;
   document differences in coordinate units and native diagnostic stages.
   Validate exact process limits using synthetic hangs, output floods and
   resource pressure without executing candidate source. Demonstrate
   network/file/process isolation via host harness self-tests.
3. Establish parity of tool budgets, input limits and neutral presentation.
   Public smoke task(s) distinct from any secret grader; all languages
   capable within profile. Freeze code and specification before any model
   invocation. Require independent review and Creator approval.
4. Only then conduct assisted or control arms. No publication of private
   prompts, responses, identifiers, unreleased source or hidden fixtures
   without separate authorization.

This design cannot establish SIC preference, usability, safety or
superiority and does not imply Python/Go checking has been implemented.
