# SIC Runtime Architecture

## Phase 7D / R4 Developer Preview

SIC is Sacred Index Code, a Ritual Orchestration Language.

This document describes the adopted Go-based execution
architecture, not the planned SIC_VM or native compiler.

## Execution layers

| Component | Responsibility |
|---|---|
| cli | Source execution, lexical and parser inspection |
| compiler/lexer.go | Lexical tokenization |
| compiler/parser.go | Program structure |
| compiler/runtime.go | Execution and orchestration |
| compiler/integer.go | Adaptive exact INTEGER representation |
| compiler/value.go | Canonical value foundation |
| compiler/storage.go | SIGIL representation storage |

## Numerical representation

Supported INTEGER arithmetic uses adaptive exact
representation, including values beyond machine-sized
signed integer capacity.

Small values use a compact representation. Larger values
use arbitrary-precision integer representation.

This architecture does not establish exact real-number
arithmetic, unlimited resources or universal numerical
performance superiority.

## SIGIL representation

The adopted unified SIGIL table stores sigilEntry values.

An entry contains raw textual storage or a retained
canonical value reference.

Representation-aware lookup and transfer preserve the
applicable value semantics without requiring every
operation to render the value as text.

Raw text remains important at language-visible boundaries.

## Visibility

The current unified table also contains reserved visibility
metadata.

R4 checks marker existence directly. It avoids rendering
marker values during invisibility tests.

The implementation uses a bounded local byte buffer for
constructing ordinary marker keys. Longer keys may require
allocation.

This is an implementation optimization, not a change
to the INVISIBLE classification contract.

## Environment construction

Selected SUMMON and ALTAR paths construct independent
visible-only environments by:

1. Discovering the eligible visible entry count.
2. Allocating a destination SIGIL table with a capacity hint.
3. Transferring eligible representations.

Invisible bindings and visibility bookkeeping are excluded
under the default visible-only inheritance rule.

The adopted approach discovers capacity on demand.

The research alternative that continuously maintained
capacity counters was not adopted.

## Lifetime and ownership

Complete snapshots and binding restoration preserve
raw or retained representations and visibility metadata.

EPHEMERAL cleanup removes temporary bindings or restores
their predecessors.

CHAMBER ownership validation remains a runtime responsibility.

Logical restoration does not imply physical memory erasure.

## Concurrency

CHOIR retains its bounded worker execution and established
snapshot construction strategy.

R4 does not introduce a new scheduler, concurrent ownership
model or comprehensive race-freedom guarantee.

ALTAR retains the process-level service model.

## Architectural selection

The adopted R4 design combines:

- Unified representation storage.
- D5R-style direct visibility lookup.
- D3R-style on-demand capacity discovery.

The maintained-capacity wrapper and R3 separated-domain
representation were not adopted.

Alternative architectures remain research findings,
not production runtime components.

## Memory reclamation

The runtime relies on Go-managed memory reclamation.

Bounded heap-retention measurements support the measured
research configurations only.

No independent SIC garbage collector, deterministic physical
reclamation or secure memory erasure is claimed.

## References

- [Language Semantics](../SEMANTICS.md)
- [Operational Semantics](../SEMANTICS_v0.4.md)
- [Security and Capabilities](../SECURITY_CAPABILITIES.md)
- [Research and Validation](RESEARCH_VALIDATION.md)
