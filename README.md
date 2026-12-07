SIC-lang — The Ritual Orchestration Language

[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
**Verification:** Local regression, static analysis, contextual acceptance and executable qualification

**Version:** v0.4.0  
**License:** Apache 2.0  
**Status:** Active Development — Phase 7D Verified Developer Preview
**Runtime architecture:** R4
**Preview identifier:** developer-preview-r4
**Broad release:** Pending creator-defined release gates


## Build From Source

```sh
CGO_ENABLED=0 go build -o sic ./cli
```

Run the example smoke suite with:

```sh
scripts/run_examples.sh
```

A language of intention, discipline, and deterministic orchestration.


## What is SIC?

**SIC (Sacred Index Code)** is a human-readable orchestration language designed to unify how humans — and AI systems — express:

- behavior
- state
- parallel execution
- error handling
- service interactions
- structured workflows

SIC is not “just another syntax.”

It is a **ceremonial programming model** that treats computation as **intention, action, and consequence**.

It reads like a scroll.  
It executes like a workflow engine.  
It behaves like a disciplined runtime.


## The Four Pillars of SIC

SIC is built on four foundational principles:

### 🜁 Intention  
Explicit behavior via **WORKs**, with inspectable execution boundaries.

### 🜂 Responsibility  
Deterministic failure, recovery, and scoping.  
Failure is named. Recovery is structured.

### 🜃 Orchestration  
Sequential, parallel, and service-level execution as first-class language concepts.

### 🜄 Clarity  
Explicit state, controlled propagation, and well-defined side effects are core design requirements.


## Why SIC Exists

Modern systems fragment intent across:

- Bash scripts
- Python automations
- YAML pipelines
- Kubernetes manifests
- Workflow engines
- HTTP services
- configuration files
- state machines

This leads to brittle systems and unclear behavior.

**SIC aims to unify these responsibilities.**

SIC is designed as a single, explicit language for expressing:

- workflows
- automation
- distributed service calls
- stateful systems
- orchestration logic
- parallel tasks
- failure behavior
- HTTP endpoint routing

No YAML → Go → Bash → Python → JSON → Terraform → back to YAML.

Just **SIC**.


## Who SIC Is For

SIC is designed for:

- Engineers building orchestration-heavy systems
- Teams managing workflows, automation, and services
- Developers tired of YAML-driven complexity
- Researchers exploring deterministic execution models
- AI systems that must express intent safely and explicitly




### MIRRORS — Minimal JSON

MIRRORS currently provides compact JSON text validation and serialization through statement forms. JSON is stored in SIGILs as compact normalized text.

```sic
BIND JSON FROM raw AS SIGIL cfg.
WRITE JSON cfg AS TEXT INTO SIGIL out.
```

Invalid JSON raises the stable OMEN name `invalid_json`. MIRRORS does not currently provide field access, mutation, object models, LIST, or COLLECTION behavior.

### HANDS — Text Expression Functions

HANDS functions are pure expression helpers for text shaping and checks. They do not mutate SIGILs and are used only inside expressions.

```sic
SAY: LOWER(TRIM(phrase)).
SAY: LENGTH(phrase).
SAY: CONTAINS(phrase, "SIC").
```

Available HANDS functions:

- `LOWER(text)`
- `UPPER(text)`
- `TRIM(text)`
- `LENGTH(text)`
- `CONTAINS(text, value)`
- `STARTS_WITH(text, prefix)`
- `ENDS_WITH(text, suffix)`

HANDS does not define LIST, COLLECTION, SPLIT, JOIN, FIELD, OBSERVE, FRAME, JSON, FILE, or HTTP behavior.

## Core Concepts

### WORK — Units of Intention

```sic
WORK GREET WITH SIGIL name AS TEXT:
    SAY: "Hello, " + name + ".".
ENDWORK.
```

A WORK owns its execution and temporary-binding lifetime.

### SIGIL — Named State

```sic
LET SIGIL mood BE "joyful".
```

### EPHEMERAL SIGIL — Scoped State

```sic
EPHEMERAL SIGIL secret BE "hidden".
```

EPHEMERAL bindings are cleaned up when their owning
lifetime exits, including normal completion, early return,
OMEN failure, and runtime error.

Cleanup removes new bindings or restores shadowed
predecessors and their original visibility metadata.

Logical cleanup does not guarantee physical memory erasure.

### INVISIBLE SIGIL — Confidential State

```sic
INVISIBLE SIGIL secret BE "protected".
```

INVISIBLE bindings may participate in protected computation.

They are excluded from default child inheritance.
Explicit SUMMON arguments retain their confidentiality
classification.

SAY, SCRIBE, LOG, standalone FALLS_TO_RUIN,
SEND BACK, and THUS WE ANSWER expression output
derived from INVISIBLE values is redacted as [REDACTED].
ALTAR return boundaries are described separately below.

INVISIBLE is a confidentiality classification, not complete
capability authorization or comprehensive exfiltration prevention.

### SUMMON — Call a WORK

```sic
SUMMON WORK GREET WITH SIGIL "Ada".
```

SUMMON isolates ordinary child SIGIL mutations.

Expression SUMMON captures the child result.
Statement SUMMON discards the result.

A successful child return does not terminate its caller.
Unhandled child failures propagate outward.

Protected return values are redacted before transfer
to the caller.

### SEND BACK / THUS WE ANSWER — Return Values

```sic
SEND BACK "Done.".
```

The equivalent return form is:

```sic
THUS WE ANSWER WITH "Done.".
```

Both forms terminate their owning WORK after successful
expression evaluation.

Returns propagate through nested control flow.
Required lifetime cleanup and ownership validation
precede successful result delivery.

Explicit empty returns remain distinct internally from
normal completion without a return.


IF / WHILE — Deterministic Control Flow

WHILE count < 3:
    SAY: count.
    LET count BE count + 1.
ENDWHILE.



OMEN / FALLS_TO_RUIN — Structured Failure Handling

OMEN "network_down":
    RAISE OMEN "network_down".
FALLS_TO_RUIN:
    SAY: "Recovered gracefully.".
ENDOMEN.

RAISE OMEN immediately interrupts execution. A matching
FALLS_TO_RUIN handler may recover; otherwise the failure
propagates outward.

Completed ordinary mutations are preserved. EPHEMERAL
bindings are cleaned up according to their lifetime owner.
OMEN recovery is not transactional rollback.



WEAVE / CHOIR — Orchestration

WEAVE: sequential orchestration

CHOIR: parallel multi-task orchestration using isolated
ordinary SIGIL snapshots and deterministic source-order
error selection.

Worker output ordering is not guaranteed.

Successful child returns complete their own invocations.
BIND_CHANT runs after successful worker completion.

A return executed by BIND_CHANT terminates its owning WORK.

Concurrent runtime internals remain subject to isolation
and race-freedom verification.




CHAMBER / ENTANGLE / RELEASE — Ownership Discipline

Scoped state ownership with runtime enforcement.

A successful return cannot bypass ownership validation.

Unreleased entanglements invalidate an otherwise
successful return. Rejected return values are not emitted.

The enclosing ownership frame is restored on exit.

This is runtime ownership enforcement, not a claim of
compile-time borrow checking or verified concurrent isolation.



SEALED WORK (v0.4.0)

A SEALED WORK requires a matching SEAL token to execute.

WORK SEALED VAULT WITH SIGIL UNUSED AS TEXT SEAL "vault_key":
    SEND BACK "TREASURE".
ENDWORK.

Invocation:

SUMMON WORK VAULT WITH SIGIL UNUSED SEAL "vault_key".

Without the correct seal, execution raises:

OMEN "sealed_work"



ALTAR — HTTP Services

ALTAR raises an HTTP server and binds routes to WORKs
or inline responses.

The current runtime uses a process-level ALTAR singleton.

Each request receives a fresh SIGIL environment containing
eligible visible parent bindings and INVISIBLE request data.

Mapped WORK returns and inline SEND BACK expressions
derived from INVISIBLE bindings are redacted.

An explicit empty return produces a zero-byte response body
when no RESPONSE_BODY override is present.

Normal mapped WORK completion without a return or body
override produces OK followed by a newline.

A present RESPONSE_BODY override takes precedence,
including empty and whitespace-only values.

Nonempty response bodies currently receive a trailing newline.

Unhandled execution failures reject successful response
delivery and its response controls.

Complete response-control authorization and concurrent
request isolation remain under development.

Canonical Route Syntax

Unquoted paths are canonical:

ROUTE GET /hello TO SEND BACK "Hello".



Example: ALTAR Service

LANGUAGE "SIC 1.0".
SCROLL altar_demo
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    SAY: "Raising ALTAR.".

    ALTAR AT :15080:
        ROUTE GET /hello TO SEND BACK "Hello from SIC!".
        ROUTE GET /secure TO SEND BACK "Secure route active".
    ENDALTAR.

    SAY: "ALTAR active.".

    LET SIGIL forever BE "yes".
    WHILE forever IS "yes":
        SLEEP 1000.
    ENDWHILE.
ENDWORK.

Run:

CGO_ENABLED=0 go build -o sic ./cli
./sic run examples/altar_demo.sic

Then:

curl http://localhost:15080/hello



SEALED ALTAR (v0.4.0)

An ALTAR can be sealed on first bind.

Once sealed, all future modifications require the correct seal

Attempts without the seal or with the wrong seal raise:


OMEN "sealed_altar"

SEAL is only allowed in the ALTAR header, never in the body.

ALTAR sealing controls route-registration modifications;
it does not authenticate HTTP clients or authorize requests.

Registration is currently incremental, not transactional.
A later declaration failure may leave earlier routes registered.
Listener activation and complete declaration validation
are not atomic.

Sealing behavior remains subject to further capability
and security verification.



## Current Status — v0.4.0 Development Line / R4 Preview

### Implemented Runtime Features

- Lexer, parser, and Go execution runtime.
- WORK execution and SIGIL state.
- LET mutation.
- EPHEMERAL lifetime ownership and restoration.
- INVISIBLE classification and ordinary expression redaction.
- IF and WHILE control flow.
- SUMMON statement and expression invocation.
- SEND BACK and THUS WE ANSWER return propagation.
- OMEN, RAISE OMEN, and FALLS_TO_RUIN recovery.
- WEAVE sequential orchestration.
- CHOIR concurrent orchestration and BIND_CHANT.
- CHAMBER, ENTANGLE, and RELEASE ownership enforcement.
- Arithmetic, boolean, comparison, and text expressions.
- HANDS text expression functions.
- MIRRORS minimal JSON operations.
- TIME primitives and SLEEP.
- ALTAR HTTP routing and response controls.
- SEALED WORK and SEALED ALTAR mechanisms.
- Positive and negative examples and regression tests.

Implementation does not imply complete semantic,
security, or concurrency verification.

### Phase 7D — Expression and Representation Integrity

Phase 7D completed a bounded engineering and verification
campaign covering:

- Expression-output confidentiality.
- ARCWORK confidentiality and failure containment.
- Adaptive exact INTEGER arithmetic.
- Canonical value representation.
- SIGIL storage encapsulation.
- Representation-aware assignment, invocation and return paths.
- Direct visibility metadata lookup.
- Capacity-aware visible environment snapshots.

The adopted R4 runtime retains canonical integer representations
where supported while preserving raw text behavior at relevant
language boundaries.

The developer preview executable has been constructed,
installed and verified on Android ARM64.

The final qualification includes 250 authenticated regression
tests, 51 finite program comparisons, 33 HTTP comparisons and
600 additional paired contextual executions without correctness
exceptions in those accepted comparisons.

These results do not establish universal performance superiority,
complete security enforcement or comprehensive race freedom.

### Remaining Runtime Stabilization

Current verification priorities include:

- Expression behavior outside the completed verification scope.
- Capability authorization and protected-value transfer.
- Runtime metadata and response-control provenance.
- Concurrent execution and ownership isolation.
- Temporal semantics.
- Diagnostics and specification reconciliation.

### Planned Language Evolution

Approved vocabulary direction includes:

- DISCERN for conditional execution.
- BESTOW for WORK returns.
- CEASE with named structural delimiters.

These are future canonical forms, not currently
implemented replacements for existing syntax.

Migration and compatibility rules remain to be specified.

### Future Architecture

- Remote SUMMON and distributed workflows.
- Persistent CHAMBERs.
- Scheduler primitives.
- SIC_D and canonical intermediate representation.
- SIC_VM bytecode execution.
- Cluster orchestration.
- Native compilation and transpilation research.

Future architecture items are design objectives,
not promises of availability in a particular release.


Repository Structure

SIC-lang/
├── cli/              # CLI entry point
├── compiler/
│   ├── lexer.go
│   ├── parser.go
│   ├── runtime.go
│   └── tokens.go
├── examples/         # Example SIC scrolls, including negative cases
├── scrolls/          # Design scrolls & philosophy
├── go.mod
├── LICENSE
└── README.md



Building & Running

Build

CGO_ENABLED=0 go build -o sic ./cli

Run a Scroll

./sic run examples/hello_plus.sic



Philosophy

SIC is a language of responsibility.

Where most languages obscure intent with syntax, mutation, and ambiguity, SIC makes intention explicit.

It treats:

behavior as ceremony

state as something to be honored

failure as something to be handled with dignity


Its aesthetic is ritual.
Its purpose is clarity.
Its goal is to unify how humans command machines.



Contributing

SIC is under active development.

Feedback, issues, and scroll contributions are welcome.

Formal code contributions will open once:

SIC_D stabilizes

the analyzer subsystem begins

ALTAR completes its extended service semantics


Until then:

Open issues

Propose features

Discuss SIC’s evolution




Supporting SIC

If you believe in SIC’s mission and want to accelerate its growth:

https://github.com/sponsors/RobertP-SyndicateLabs

Your support advances:

the SIC virtual machine

distributed SUMMON

persistent CHAMBERs

the analyzer

the official SIC_D dialect

documentation and onboarding



License

Apache 2.0 — open for experimentation, research, and commercial use.



SIC is a language built not just to run — but to endure.

If you’re ready, proceed to the scrolls.
If you’re brave, read the CHANT.
If you’re foolish, summon a CHOIR.

And if you’re wise —

SIC will orchestrate your systems.

## Language Semantics

The semantic and security contracts for SIC v0.4
are maintained in the following documents:

📜 [SIC Language Semantics](SEMANTICS.md)

[SIC v0.4 Runtime Semantics](SEMANTICS_v0.4.md)

[SIC Security and Capabilities](SECURITY_CAPABILITIES.md)

## Developer Preview Documentation

- [Developer Guide](docs/DEVELOPER_GUIDE.md)
- [Runtime Architecture](docs/RUNTIME_ARCHITECTURE.md)
- [Research and Validation](docs/RESEARCH_VALIDATION.md)
- [Changelog](CHANGELOG.md)
- [Development Roadmap](ROADMAP.md)

The developer preview is a development milestone.
It is not a general-availability release or an announcement
that all creator-defined release gates have been satisfied.
