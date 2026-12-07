# SIC Developer Guide

## Development status

SIC-Lang is an experimental executable orchestration language.

Current development milestone: Phase 7D / R4.
Preview identifier: developer-preview-r4.

Broad public release remains pending.

## Build from source

The Go module declares Go 1.25.3.

The qualified developer preview was built using Go 1.26.4
on Android ARM64.

Clone the repository:

    git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git
    cd SIC-lang

Build:

    CGO_ENABLED=0 go build -o sic ./cli

Run:

    ./sic run examples/hello.sic

## CLI commands

| Command | Status |
|---|---|
| run | Implemented source execution |
| lex | Implemented token inspection |
| parse | Implemented program structure inspection |
| build | Placeholder |
| fmt | Placeholder |
| analyze | Placeholder |

The build command does not currently compile SIC programs
into standalone native executables.

The Go build command constructs the SIC runtime itself.

## Inspect a scroll

    ./sic lex examples/hello.sic
    ./sic parse examples/hello.sic

The lexer inspection command may print an illegal-token
diagnostic without returning a nonzero exit status.

It must not be treated as a complete validation tool.

## Explore implemented features

    ./sic run examples/arcwork_demo.sic
    ./sic run examples/summon_demo.sic
    ./sic run examples/chamber_demo.sic
    ./sic run examples/choir_demo.sic
    ./sic run examples/invisibility_demo.sic
    ./sic run examples/omen_demo.sic

See the [Examples Index](../examples/README.md).

Service examples may continue running and require explicit
termination. Use an appropriate local development environment.

## Local verification

    go test -count=1 ./...
    go vet ./...
    CGO_ENABLED=0 go build -o sic ./cli
    git diff --check

The example smoke harness is also available:

    bash scripts/run_examples.sh

Smoke checks do not establish complete semantic correctness.

## Platform scope

The constructed preview executable targets Android ARM64.

Other platforms may be buildable from source, but are not
qualified by the completed contextual campaign.

## Security and participation

Do not treat INVISIBLE, EPHEMERAL, CHAMBER or SEALED
constructs as substitutes for comprehensive security review.

Consult the existing maintainer contribution policy and
responsible vulnerability disclosure process.

- [Security Policy](../SECURITY.md)
- [Security and Capabilities](../SECURITY_CAPABILITIES.md)
- [Contributing](../CONTRIBUTING.md)
- [Runtime Architecture](RUNTIME_ARCHITECTURE.md)
- [Research and Validation](RESEARCH_VALIDATION.md)
