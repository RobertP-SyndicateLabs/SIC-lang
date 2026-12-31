# SIC Examples Index

## Start here: canonical C1

The maintained runtime supports explicit canonical manuscripts. Build with the command below and run [FirstLight](../conformance/canonical/valid/FirstLight.sic):

```sh
CGO_ENABLED=0 go build -o sic ./cli
./sic analyze --canonical conformance/canonical/valid/FirstLight.sic
./sic run conformance/canonical/valid/FirstLight.sic
```

For a live, opt-in loopback observation service, see [Core Observatory Live](CoreObservatoryLive.sic) and the [root README](../README.md). The [stale-reading comparison](stale-reading-demo/README.md) demonstrates ordinary freshness refusal; the separate [bounded renewal preview](../docs/RENEWAL_PREVIEW.md) supports repeated observation with simulated historical output. The historical R4 examples indexed below continue to exercise the legacy-compatible route. Do not mix their spellings with canonical C1 unintentionally.

Examples for Sacred Index Code (SIC), a Ritual Orchestration Language.

These scrolls demonstrate the current Go runtime during semantic
stabilization. They are not evidence of complete language, security,
or concurrency verification.

## Running Examples

From the repository root, build the current SIC runtime:

```bash
CGO_ENABLED=0 go build -o sic ./cli
./sic run examples/hello.sic
```

The executable runs SIC through the current Go runtime.
Native compilation of SIC programs is not implemented by this build.

The standard smoke suite is:

```bash
bash scripts/run_examples.sh
```

The smoke suite checks 24 positive examples and one expected-failure
example. Ten service or sleep demonstrations are skipped.
`debug_sigils.sic` is not included in that suite.

Exit-code smoke checks do not establish complete behavioral correctness.
Expected failures should also be checked for their intended error.

## Language Fundamentals

- [hello.sic](hello.sic) — Basic SIC program and output.
- [hello_plus.sic](hello_plus.sic) — Introductory expression and output example.
- [if_demo.sic](if_demo.sic) — Conditional execution.
- [while_demo.sic](while_demo.sic) — WHILE iteration.
- [expr_demo.sic](expr_demo.sic) — Arithmetic, comparisons, and ordinary output.
- [arcwork_demo.sic](arcwork_demo.sic) — ARCWORK demonstration.
- [scribe_demo.sic](scribe_demo.sic) — SCRIBE demonstration.
- [yields_lex_test.sic](yields_lex_test.sic) — Legacy-named return and invocation example.

## Invocation and Orchestration

- [summon_demo.sic](summon_demo.sic) — Expression SUMMON and captured WORK return.
- [send_back_demo.sic](send_back_demo.sic) — SEND BACK expression and return capture.
- [weave_demo.sic](weave_demo.sic) — Sequential statement SUMMON execution.
- [choir_demo.sic](choir_demo.sic) — CHOIR structured concurrency and BIND_CHANT.
- [choir_isolation_demo.sic](choir_isolation_demo.sic) — Task-local state and parent isolation.

## Lifetime, Confidentiality, and Sealing

- [ephemeral_demo.sic](ephemeral_demo.sic) — Scoped restoration and removal of temporary bindings.
- [invisibility_demo.sic](invisibility_demo.sic) — Protected computation, default exclusion, explicit argument transfer, and return redaction.
- [choir_invisibility_demo.sic](choir_invisibility_demo.sic) — Default exclusion of invisible bindings from CHOIR tasks.
- [sealed_demo.sic](sealed_demo.sic) — SEALED WORK invocation and recovery from seal failures.
- [choir_sealed_demo.sic](choir_sealed_demo.sic) — CHOIR invocation with a matching seal.

## Failure and Ownership

- [omen_demo.sic](omen_demo.sic) — Immediate OMEN interruption, recovery, and continuation.
- [falls_demo.sic](falls_demo.sic) — Ordinary state preservation across OMEN recovery.
- [chamber_demo.sic](chamber_demo.sic) — CHAMBER-local state isolation.
- [entangle_demo.sic](entangle_demo.sic) — ENTANGLE and RELEASE; intentional unreleased ownership failure.

## Text and JSON Processing

- [hands_demo.sic](hands_demo.sic) — HANDS text expression functions.
- [mirrors_demo.sic](mirrors_demo.sic) — MIRRORS JSON binding and serialization.

## ALTAR HTTP Services

- [altar_demo.sic](altar_demo.sic) — Mapped WORK routes and protected request-path output.
- [altar_inline_demo.sic](altar_inline_demo.sic) — Inline responses and request-derived redaction.
- [altar_json_demo.sic](altar_json_demo.sic) — Public JSON with explicit response content type.
- [altar_mirrors_demo.sic](altar_mirrors_demo.sic) — Public JSON normalization and protected request JSON processing.
- [altar_response_demo.sic](altar_response_demo.sic) — Response status, headers, empty returns, normal completion, and body overrides.
- [sealed_altar_demo.sic](sealed_altar_demo.sic) — SEALED ALTAR registration and seal enforcement.
- [sealed_altar_negative_demo.sic](sealed_altar_negative_demo.sic) — Recovery from invalid seal placement in an ALTAR body.

## Additional Demonstrations and Diagnostics

- [choir_sealed_negative_demo.sic](choir_sealed_negative_demo.sic) — Recovery from an incorrect CHOIR seal.
- [debug_sigils.sic](debug_sigils.sic) — SIGIL diagnostic example; not included in the standard smoke suite.
- [heartbeat_demo.sic](heartbeat_demo.sic) — Heartbeat demonstration; excluded from the standard smoke suite.
- [rate_limit_demo.sic](rate_limit_demo.sic) — Rate-limit demonstration; excluded from the standard smoke suite.
- [threads_demo.sic](threads_demo.sic) — Threads demonstration; excluded from the standard smoke suite.

## Invocation and Return Semantics

- SAY produces ordinary output without completing WORK.
- SEND BACK and THUS WE ANSWER WITH complete the current WORK.
- Expression SUMMON captures the returned value.
- Statement SUMMON discards the returned value.
- WEAVE executes invocations sequentially.
- CHOIR tasks use isolated invocation environments; their ordinary
  output order is not guaranteed.
- CHAMBER ownership validation must succeed before a successful
  return can propagate out of the chamber.

## Lifetime and Confidentiality

EPHEMERAL governs binding lifetime. INVISIBLE governs protected
information and its ordinary disclosure boundaries.

Invisible values remain available for protected computation.
Default SUMMON inheritance excludes invisible bindings.
Explicit protected argument transfer retains invisibility.

Ordinary SAY and return boundaries redact protected expressions
as `[REDACTED]`. A protected WORK return is redacted before delivery
to an ordinary expression SUMMON caller.

MIRRORS preserves explicit-flow confidentiality through JSON
binding and serialization. JSON normalization is not a complete
canonical JSON specification.

These demonstrations do not establish complete non-exfiltration,
implicit-flow protection, or concurrent safety.

## Expected Failures and Recovery

`entangle_demo.sic` intentionally terminates with an ownership
failure because an entangled core is not released.

The negative sealed examples demonstrate expected OMEN recovery.
Successful recovery is different from an unhandled runtime failure.

A BAD marker in a recovery demonstration indicates incorrect behavior
even if the process exits successfully.

## Testing ALTAR Locally

The mapped, inline, JSON, MIRRORS, and response-control examples
remain active for manual HTTP testing. Stop them after testing.

Several examples share port 15080 and must be run separately.
The response-control example uses port 15083.

The current port-only ALTAR syntax may listen on all network interfaces.
For local-only testing, use a temporary copy of the scroll and replace
the port-only address with an explicit loopback address:

```sic
ALTAR AT "127.0.0.1:15080":
    ROUTE GET "/hello" TO SEND BACK "Hello.".
ENDALTAR.
```

Use only synthetic request data during testing.
A listener announcement alone does not establish successful binding.

### Expected HTTP Behavior

| Example | Method and path | Expected response |
| --- | --- | --- |
| altar_demo | GET /hello | 200, public greeting |
| altar_demo | GET /who | 200, [REDACTED] |
| altar_inline_demo | GET /hello | 200, public greeting |
| altar_inline_demo | GET /request | 200, [REDACTED] |
| altar_inline_demo | GET /who?name=example | 200, [REDACTED] |
| altar_json_demo | GET /info | 200, public JSON |
| altar_mirrors_demo | GET /sample | 200, normalized public JSON |
| altar_mirrors_demo | POST /echo, valid JSON | 200, [REDACTED] |
| altar_mirrors_demo | POST /echo, invalid JSON | 500 |
| altar_response_demo | GET /info | 201, public JSON and response headers |
| altar_response_demo | GET /plain | 200, plain ok |
| altar_response_demo | GET /empty | 200, zero-byte body |
| altar_response_demo | GET /normal | 200, OK |
| altar_response_demo | GET /override | 200, override wins |
| altar_response_demo | GET /empty-override | 200, zero-byte body |

Nonempty successful response bodies include the runtime's trailing
newline. Explicit empty returns remain empty. Normal completion
without a return or override produces OK.

A present RESPONSE_BODY override takes precedence, including an
empty override. Response controls in these examples use public
constant values, not protected request-derived information.

Request bindings are invisible. Ordinary mapped and inline return
boundaries redact protected request-derived expressions.

Reserved response-control authorization, listener lifecycle, and
concurrent request safety require further hardening.

## Semantic Contracts

- [Language Semantics](../SEMANTICS.md)
- [Operational Semantics](../SEMANTICS_v0.4.md)
- [Security and Capabilities](../SECURITY_CAPABILITIES.md)
- [Common Canticle](../docs/SIC_Common_Canticle.md)
- [Project README](../README.md)

## Phase 7D / R4 Contextual Qualification

The final contextual campaign accepted:

- 51 paired finite-program executions.
- 33 paired HTTP response comparisons.
- One negative execution case.
- 600 additional paired executions across 12 finite workloads.

The additional contextual workloads were:

hello, arcwork_demo, chamber_demo, choir_demo,
choir_invisibility_demo, choir_isolation_demo,
choir_sealed_demo, choir_sealed_negative_demo,
expr_demo, invisibility_demo, omen_demo and summon_demo.

Seventeen authentic programs were outside the contextual
execution coverage. This is distinct from the older
example smoke-suite inventory.

Service examples may continue running until explicitly
stopped. Negative examples must be interpreted according
to their expected failure behavior.

See [Research and Validation](../docs/RESEARCH_VALIDATION.md).
