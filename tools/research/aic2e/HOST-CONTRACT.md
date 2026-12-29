# Candidate host capture contracts — not native log parsers

Pinned releases: Codex CLI 0.176.0
(https://github.com/openai/codex/releases/tag/rust-v0.176.0) and Gemini CLI
0.74.0 (https://github.com/google-gemini/gemini-cli/releases/tag/v0.74.0).
Public AIC.2d baseline remains Integration III 5799f03faa4d7e4491b0a76b1af3b824d3070f25.
Do not change references, CHECK, frozen tasks/order, or rescue unsuccessful
sessions. Do not use latest binaries; exact per-host model/effort must be
selected separately. Pins are proposed and no executable downloaded.

## Capture mapping (operator must establish collection source)
| Field | Codex CLI contract | Gemini CLI contract |
|---|---|---|
| discovery | workspace inventory scoped to exact SIC skill identity, not a text grep | workspace inventory scoped to exact SIC skill identity |
| ui | picker rendering for SIC entry (not model-visible) | listing UI for exact SIC entry |
| model | actual provider context or verified host-side equivalent, otherwise unknown | actual provider context or verified host-side equivalent, otherwise unknown |
| activation | host-native selection/load record, not a mention in response | actual activation tool invocation/result |
| consent | N/A where no consent event; otherwise explicit operator decision | operator-mediated approval/denial tied to matching request |
| skill_read | audited read of exact discovery-root asset | audited read of exact discovery-root asset |
| reference_read | audited ordinary reference directory read | same |
| checks | trusted bounded local CHECK broker, not model claim | same |

Codex's documented default initial skill list since 0.176.0 omits
descriptions, while UI may show them
(https://learn.chatgpt.com/docs/build-skills#skill-descriptions-in-codex-cli).
Gemini documents a skill activation tool and consent mechanism
(https://geminicli.com/docs/tools/activate-skill/). These are protocol
hypotheses from public docs, not observed behavior. Do not toggle description
mode for a trial. Capture each channel separately; missing or inaccessible
native evidence is unknown, never guessed from model prose. Raw mock source
labels in adapter.py are not real event names or verified telemetry.

The future native collector must bind exact skill path, package digest,
host version, config digest, model identifier, session ID, monotonic clock,
event ordering, requests and returns by correlation ID, process/file/network
audit scope and source artifact byte ranges. Preserve raw capture privately
and commit it independently before parsing. Redact credentials and hidden
tasks before any release. Bind translated record to raw byte range/hash
and verified collector identity. Current normalized mock schema binds
each single observation to a fixture session and config and uses unique
sequence IDs and required source classification. It intentionally has no
native-event chronology or causality proof. Before live use qualify
request/response correlation, actual event order and read after denied
or pending activation; an approved state must never retroactively
authorize an earlier read. Repeated readings must be conservatively
aggregated and unknowns retained. No free-text matching can supply evidence.

## Isolation prerequisites
The mock preflight enumerates 20 named predicates. False => reject; missing /
unknown => hold. Use two independent arms with byte-identical references
and CHECK, no discovery-root copy in OFF condition; no personal HOME/config,
skills or history, no unrelated tools. A separate authorized preflight in
throwaway VM/container must establish every predicate with external
observations. Verify release artifact and config; record isolated workspace
and fresh disposable HOME, model and reasoning pins, identical reference
and binary digests in both arms, distinct sessions. Only approved provider
egress, no model-driven network or shell, no unrelated permissions, no
automatic installation. CHECK broker allowlists exactly the trusted binary
with fixed harness and limits, no arbitrary source execution. Separate
grader VM/container with network disabled, no sensitive host mounts or
auth, readonly trusted executable and enforced resource limits. Test denied
operations with harmless synthetic probes, not real secret discovery or
external actions. This packet has no launcher or enforcement code; it
only checks mock observed states. Never use a live user's normal profile.
Unknown isolation evidence blocks trial release.

AIC.2d frozen protocol remains as published. Before any live call, prepare
a separately versioned amendment defining native adapters and evidence
source contracts, actual operator-controlled preflight and failure gates;
have independent review and owner authorization, then pin. If one host
cannot expose a required surface, preserve its unknown denominator and
revise scope before collecting anything. No trial has begun.
