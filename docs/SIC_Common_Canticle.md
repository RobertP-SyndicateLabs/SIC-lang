LANGUAGE "SIC 1.0".
SCROLL STRONG SIC_Common_Canticle
MODE CHANT.
PROFILE "CIVIL / IMPERIAL SPEC".

WORK PREFACE WITH SIGIL UNUSED AS TEXT:
    SAY: "This scroll is the living canticle of SIC.".
    SAY: "SIC is Sacred Index Code.".
    SAY: "It records the rites of a language under active stabilization.".
    SAY: "Implemented rites and future intentions must remain distinct.".
ENDWORK

WORK SIGIL_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "SIGILS".
    SAY: "  LET SIGIL name BE <expr>.".
    SAY: "  EPHEMERAL SIGIL name BE <expr>.".
    SAY: "  INVISIBLE SIGIL name BE <expr>.".
    SAY: "  SIGILs preserve applicable textual behavior.".
    SAY: "  The runtime may retain canonical INTEGER values.".
    SAY: "  EPHEMERAL bindings belong to a lifetime owner.".
    SAY: "  Owner exit removes temporary bindings or restores predecessors.".
    SAY: "  Cleanup also restores predecessor visibility metadata.".
    SAY: "  Cleanup applies to normal completion, return, and failure.".
    SAY: "  Logical cleanup is not physical memory erasure.".
    SAY: "  INVISIBLE bindings may participate in protected computation.".
    SAY: "  Default child inheritance excludes INVISIBLE bindings.".
    SAY: "  Explicit protected arguments retain their classification.".
    SAY: "  Tainted SAY and WORK return expressions become [REDACTED].".
    SAY: "  Protected SCRIBE and LOG expressions are redacted.".
    SAY: "  Standalone FALLS_TO_RUIN output preserves redaction.".
    SAY: "  Confidentiality classification is not complete authorization.".
ENDWORK

WORK CONTROL_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "CONTROL".
    SAY: "  IF SIGIL name EQUALS <expr> THEN: ... ELSE: ... END.".
    SAY: "  IF OMEN \"name\" IS PRESENT THEN: ... END.".
    SAY: "  Advisory OMEN inspection is retained internally.".
    SAY: "  RAISE OMEN does not establish advisory state.".
    SAY: "  Public advisory-state creation is pending specification.".
    SAY: "  WHILE SIGIL name EQUALS <expr>: ... ENDWHILE.".
ENDWORK

WORK ARC_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "ARCWORK".
    SAY: "  ARCWORK: ... ENDARCWORK.".
    SAY: "    RAISE SIGIL name BY <num or SIGIL>.".
    SAY: "    LOWER SIGIL name BY <num or SIGIL>.".
ENDWORK

WORK OMEN_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "OMENS".
    SAY: "  RAISE OMEN \"name\".".
    SAY: "  OMEN \"name\": ... FALLS_TO_RUIN: ... ENDOMEN.".
    SAY: "  RAISE OMEN immediately interrupts execution.".
    SAY: "  A matching FALLS_TO_RUIN handler may recover.".
    SAY: "  Unhandled OMENs propagate outward.".
    SAY: "  Completed ordinary SIGIL mutations are preserved.".
    SAY: "  Protected-body EPHEMERAL bindings are cleaned up before recovery.".
    SAY: "  Recovery inherits the enclosing lifetime owner.".
ENDWORK

WORK ALTAR_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "ALTAR".
    SAY: "  ALTAR AT :15080: ... ENDALTAR.".
    SAY: "  ROUTE GET /hello TO WORK GREET.".
    SAY: "  ROUTE GET /hello TO SEND BACK \"Hello\".".
    SAY: "  ALTAR raises an HTTP service in the current runtime.".
    SAY: "  The current ALTAR is a process-level singleton.".
    SAY: "  Requests receive fresh SIGIL environments.".
    SAY: "  Request-specific bindings are INVISIBLE and untrusted.".
    SAY: "  Mapped and inline protected return expressions are redacted.".
    SAY: "  Explicit empty returns produce empty bodies without an override.".
    SAY: "  Normal mapped completion defaults to OK without an override.".
    SAY: "  A present RESPONSE_BODY override takes precedence.".
    SAY: "  Empty overrides remain empty.".
    SAY: "  Nonempty bodies receive a trailing newline.".
    SAY: "  Unhandled failures reject successful response delivery.".
    SAY: "  Cleanup and ownership validation precede successful delivery.".
    SAY: "  Response-control authorization remains under stabilization.".
    SAY: "  Concurrent request isolation requires further verification.".
    SAY: "  ALTAR seals control registration, not HTTP client authentication.".
    SAY: "  Registration is incremental rather than transactional.".
    SAY: "  A later failure may leave earlier routes registered.".
    SAY: "  Listener activation and complete validation are not atomic.".
ENDWORK

WORK SUMMON_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "SUMMON / ANSWER".
    SAY: "  SUMMON WORK Name WITH SIGIL arg.".
    SAY: "  LET SIGIL result BE SUMMON WORK Name WITH SIGIL arg.".
    SAY: "  SUMMON isolates ordinary child SIGIL mutations.".
    SAY: "  Expression SUMMON captures the child result.".
    SAY: "  Statement SUMMON discards the child result.".
    SAY: "  Successful child returns do not terminate their caller.".
    SAY: "  Unhandled child failures propagate outward.".
    SAY: "  THUS WE ANSWER WITH <expr>.".
    SAY: "  SEND BACK <expr>.".
    SAY: "  Both return forms terminate their owning WORK.".
    SAY: "  Return expressions must evaluate successfully.".
    SAY: "  Returns propagate through nested control flow.".
    SAY: "  Cleanup and ownership validation precede result delivery.".
    SAY: "  Empty returns differ internally from normal completion.".
    SAY: "  Protected returns are redacted before caller delivery.".
ENDWORK

WORK WEAVE_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "WEAVE".
    SAY: "  WEAVE: ... SUMMON ... ENDWEAVE.".
    SAY: "  WEAVE invokes its child WORKs sequentially.".
    SAY: "  Successful statement SUMMON results are discarded.".
    SAY: "  Unhandled invocation failures propagate outward.".
ENDWORK

WORK CHOIR_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "CHOIR".
    SAY: "  CHOIR: ... SUMMON ... ENDCHOIR.".
    SAY: "  Workers execute concurrently.".
    SAY: "  Default inheritance uses isolated visible SIGIL snapshots.".
    SAY: "  Successful worker return values are discarded.".
    SAY: "  Error selection follows source order.".
    SAY: "  Worker output ordering is not guaranteed.".
    SAY: "  BIND_CHANT executes after successful worker completion.".
    SAY: "  A BIND_CHANT return terminates its owning WORK.".
    SAY: "  Concurrent runtime isolation requires further verification.".
ENDWORK

WORK CHAMBER_RITES WITH SIGIL UNUSED AS TEXT:
    SAY: "CHAMBER / ENTANGLE / RELEASE".
    SAY: "  CHAMBER establishes an isolated ownership frame.".
    SAY: "  ENTANGLE establishes a core ownership obligation.".
    SAY: "  RELEASE discharges the named obligation.".
    SAY: "  A successful return cannot bypass ownership validation.".
    SAY: "  Unreleased entanglements invalidate successful returns.".
    SAY: "  The enclosing ownership frame is restored on exit.".
    SAY: "  Runtime ownership enforcement is not compile-time proof.".
ENDWORK

WORK FULL_DUMP WITH SIGIL UNUSED AS TEXT:
    SAY: "=== SIC COMMON CANTICLE ===".
    SUMMON WORK PREFACE WITH SIGIL UNUSED.
    SUMMON WORK SIGIL_RITES WITH SIGIL UNUSED.
    SUMMON WORK CONTROL_RITES WITH SIGIL UNUSED.
    SUMMON WORK ARC_RITES WITH SIGIL UNUSED.
    SUMMON WORK OMEN_RITES WITH SIGIL UNUSED.
    SUMMON WORK ALTAR_RITES WITH SIGIL UNUSED.
    SUMMON WORK SUMMON_RITES WITH SIGIL UNUSED.
    SUMMON WORK WEAVE_RITES WITH SIGIL UNUSED.
    SUMMON WORK CHOIR_RITES WITH SIGIL UNUSED.
    SUMMON WORK CHAMBER_RITES WITH SIGIL UNUSED.
    SAY: "=== END CANTICLE ===".
ENDWORK

High-level language vision (Empire of Languages, CHANT, etc.)

Implemented runtime features under active stabilization:

SCROLL / MODE / PROFILE headers

WORK & SIGIL params

SAY / LET / THUS / SEND BACK

IF / ELSE / END

SUMMON

ARCWORK

WEAVE

OMEN / FALLS_TO_RUIN

WHILE

EPHEMERAL

ALTAR HTTP services + ROUTE

CHOIR / BIND_CHANT

CHAMBER / ENTANGLE / RELEASE

INVISIBLE confidentiality classification

SEALED WORK / SEALED ALTAR

HANDS text expression functions

MIRRORS minimal JSON operations

TIME primitives / SLEEP

Implementation does not establish complete semantic,
security, or concurrency verification.

## Planned Canonical Vocabulary

DISCERN — conditional execution.

BESTOW — WORK return.

CEASE — named structural delimiters.

These are approved vocabulary directions, not currently
implemented replacements for existing grammar.

Migration and compatibility rules remain to be specified.

## Semantic Contracts

- [Language Semantics](../SEMANTICS.md)
- [Operational Semantics](../SEMANTICS_v0.4.md)
- [Security and Capabilities](../SECURITY_CAPABILITIES.md)

## Phase 7D — Representation Integrity

The R4 developer preview preserves the language's established
rites while refining their internal execution.

Exact INTEGER arithmetic, canonical value retention,
representation-aware state transfer and visible environment
construction form part of the adopted runtime.

The ceremonial vocabulary remains distinct from its internal
representation.

- [Runtime Architecture](RUNTIME_ARCHITECTURE.md)
- [Research and Validation](RESEARCH_VALIDATION.md)
