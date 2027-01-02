# SIC-Lang — Sacred Index Code

**A language of intention, responsibility, and governed computation.**

[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

SIC-Lang is an experimental programming language for expressing computational
intent in readable manuscripts, with explicit rules for state, invocation,
coordination, failure, authority, and observable consequences.

**One language to master. One coherent architecture. One SIC.**

## A 20-second demonstration

[Run the stale-reading comparison](examples/stale-reading-demo/README.md) on
Linux or Android (Termux), or [watch the original Fold recording](https://www.linkedin.com/feed/update/urn:li:activity:7544091823619731456/).
An ordinary Python script uses an expired memory reading; careful Python
enforces an explicit age check; SIC's built-in observation policy refuses
the expired reading without a handwritten check. A fresh SIC reading is
accepted if memory is sufficient. This simulates starting a job; it does
not launch one. The checked-in example explains the current limitations.

## Project status

| Layer | Standing |
|---|---|
| Maintained runtime (`main`) | R4 / C1 canonical developer preview, Integration IX consolidation |
| Canonical language | Implemented bounded subset, selected explicitly with `GRAMMAR CANONICAL` |
| Optimized canonical runtime | Qualified canonical consolidation (I-A) |
| Runic | Explicit single/nested INTEGER WORK previews; separate v4 INTEGER/BOOLEAN research route |
| Native data and binary representation | Bounded exact-decimal, immutable collection and BYTES expressions; separate data-stream preview |
| Observation renewal | Explicit bounded `sic renewal-preview` and separate convergence research route; historical simulated events and live telemetry, not real actions |
| RuneCode, native backends and cross-language distillation | Research/design objectives; not released |
| Broad public release | Pending Creator-defined gates |

The maintained runtime is built in Go and still executes SIC manuscripts
through its Go execution engine. The original Runic previews are explicitly selected with `sic runic` or `sic runic-nested`; IX adds a separate typed research route. Ordinary `sic run` remains the default. See [supported preview boundaries and examples](docs/RUNIC_PREVIEW.md). Integration VI maintains the explicit [canonical JSONL stream profile](docs/STREAM_PROFILE.md) for bounded ordinary record processing through `sic stream`. It is neither general filesystem access nor automatic Runic dispatch.

See the [research progress and evidence index](docs/RESEARCH_PROGRESS.md)
for pinned checkpoints, reproduction instructions and limitations. See the
[Integration I final disposition](tools/integration-i/FINAL_DISPOSITION.md)
for completed physical Android ARM64 qualification and integration boundaries.

## Run a canonical manuscript

The repository declares Go 1.25.3 in [go.mod](go.mod); the recorded qualification
uses Go 1.26.4. From a clean checkout:

```sh
git clone https://github.com/RobertP-SyndicateLabs/SIC-lang.git
cd SIC-lang
CGO_ENABLED=0 go build -o sic ./cli
./sic analyze --canonical conformance/canonical/valid/FirstLight.sic
./sic run conformance/canonical/valid/FirstLight.sic
```

FirstLight expresses a simple capacity policy. It calculates the remaining
capacity, then reports a successful result only if the reserve meets the
threshold.

```sic
LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL FirstLight.
MODE CHANT.
PROFILE CIVIL.

WORK Calibrate
    WITH SIGIL capacity AS INTEGER,
         SIGIL demand AS INTEGER
    MUST YIELD INTEGER:

    BESTOW capacity - demand

CEASE WORK.

WORK MAIN:
    SIGIL capacity BE 120
    SIGIL demand BE 85

    SUMMON WORK Calibrate
        WITH SIGIL capacity, SIGIL demand
        TO YIELD SIGIL reserve

    DISCERN reserve IS AT LEAST 10:
        SAY: "The core is stable."
        SAY: reserve
    OTHERWISE:
        RAISE OMEN "insufficient_capacity"
    CEASE DISCERN
CEASE WORK.
```

Expected output:

```text
The core is stable.
35
```

Try changing the demand to 115 in a copy of the manuscript: it must not
report a stable core. The intended outcome is a named failure. This is an
example of SIC's distinction between correct computation and an authorized
successful consequence.

[FirstLight source](conformance/canonical/valid/FirstLight.sic) ·
[Convergence](conformance/canonical/valid/Convergence.sic) ·
[Harmony](conformance/canonical/valid/Harmony.sic)

## Try the opt-in Runic preview

```sh
./sic runic conformance/canonical/valid/FirstLight.sic Calibrate 120 85
# 35
```

This executes only the named INTEGER WORK after complete verified admission;
it does not execute MAIN or its policy. Unsupported inputs are refused before
execution, without automatic canonical fallback. Ordinary `sic run` remains
the default route. See [the preview guide](docs/RUNIC_PREVIEW.md).

```sh
./sic run examples/runic_nested_demo.sic
# 11
./sic runic-nested examples/runic_nested_demo.sic Parent 5
# 11
```

The nested preview supports bounded, acyclic ordinary INTEGER WORK calls,
including exact signed division and remainder and compound ordinary guard
expressions (AND, OR and NOT of INTEGER comparisons and BOOLEAN literals).
It is a separate explicit
route, not automatic dispatch. Recursion, protected values, non-INTEGER
bindings and context/effectful operations remain unsupported.

```sh
./sic run examples/runic_nested_arithmetic_demo.sic
# 21
./sic runic-nested examples/runic_nested_arithmetic_demo.sic Parent -7 3
# -21
```

The example combines the quotient and dividend-signed remainder as
`quotient * 10 + remainder`. Division truncates toward zero; a zero divisor
is refused without publishing a result. Fresh preparation can be
substantially slower than canonical; reusing admitted plans is where the
measured execution advantage appeared in Integration IV. Integration V
qualifies nested arithmetic correctness, not new speed claims.

Integration VII maintains ordinary immutable `COUNT`, `KEYS` and `MERGE` collection operations and a [historical catalog audit example](docs/COLLECTION_PROFILE.md) using the explicit stream profile. The Runic routes remain distinct and do not admit these operations.

IX adds `sic runic-typed-research <file.sic> <WORK> [typed arguments ...]`, an independently admitted private v4 representation for ordinary named INTEGER/BOOLEAN WORKs with typed bindings, mutation, captures and bounded acyclic calls. The original v3 nested route remains INTEGER-only. Recursion, FRACTION, TEXT, collections, BYTES, sealed/contextual WORKs, protected values and effects remain outside v4. See the [typed Runic contract](docs/RUNIC_TYPED_RESEARCH.md).

## Process a bounded external dataset

```sh
printf '{"amount":2}\n{"amount":3}\n' > input.jsonl
./sic stream examples/stream_sum.sic input.jsonl
# 5
./sic stream examples/stream_sum.sic < input.jsonl
# 5
```

The maintained stream profile reads a regular file or standard input,
validates each JSONL record, invokes checked ordinary WORKs with native
typed state, and publishes a final TEXT result only after successful EOF.
The admission and resource limits are defined in the [stream guide](docs/STREAM_PROFILE.md).
It does not authorize network requests, protected-value streaming, general
filesystem access or arbitrary effectful execution.

## Native data and binary representation

IX admits contextual canonical expressions for exact domains:
`ENSHRINE key WITH value` constructs a one-member CODEX (not authority or
sealing); `AUGMENT list WITH value` constructs an immutable LITANY;
`SUNDER text AT delimiter` splits on one Unicode scalar;
`MANIFEST text AS DECIMAL TO YIELD FRACTION` converts exact decimal text
without floating-point approximation.

The separate `sic stream-data-preview <manuscript.sic> [input.jsonl]`
route admits these data expressions and temporary FRACTION operations in
the bounded JSONL lifecycle; the original stream allowlist remains.
The [invoice manuscript](examples/invoice_data_preview.sic) keeps native
typed state and exact signed cents inside SIC, using synthetic data.
See [native data preview](docs/NATIVE_DATA_PREVIEW.md).

BYTES is an immutable, bounded octet sequence. Explicit MANIFEST and
INSCRIBE hexadecimal and fixed-width signed/unsigned endian conversions,
COUNT OCTETS, source-first DRAW/SHED, CONJOIN and MATCH OCTETS provide
exact binary representation. No implicit rendering, unchecked integer
wrapping, pointers, arbitrary I/O or activation in Runic, renewal or
stream. See [binary representation preview](docs/BYTES_RESEARCH.md).

## Try the explicit observation renewal preview

Integration VIII adds the invocation-site clause:

```sic
SUMMON WORK Reassess
    WITH SIGIL threshold
    RENEWING OBSERVATIONS
```

The bounded profile can explicitly acquire a fresh host-memory observation
even after the previous one expires, then make another simulated decision
within a bounded loop. The earlier observation and its authority are not
revived. Ordinary invocations do not implicitly renew.

Use `sic renewal-preview <manuscript.sic>` on a manuscript admitted by
the [renewal preview contract](docs/RENEWAL_PREVIEW.md). The CLI explicitly
grants the memory provider and returns a historical JSON report; it does
not emit live recommendations, start jobs or authorize subsequent actions.
The five-second freshness policy and cumulative step budget remain.
IX admits proved-total one-sided decisions with identical logical
charges and slots for silent/visible branches. The preview remains
bounded to 1,024 logical slots even when some are silent. Ordinary
`sic run`, both stream routes and Runic routes refuse renewal-bearing
manuscripts before execution; there is no silent fallback.

[Integration VIII qualification and compatibility repair](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/14) ·
[Physical Fold evidence](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/a1457c4ca96f36cbbfc225ce3ecb1a0a7fbe6694/tools/integration-viii/contextual-fold/REPORT.md)

IX also maintains the separate explicit
`sic renewal-convergence-research <manuscript.sic> <new-private-directory> <max-logical-slots>`
route for bounded live historical claims and a private journal
(1–32,768 cumulative logical slots). Claims remain subject to freshness,
generation and cancellation. A terminal committed chunk can remain
claimable independently of producer progress. Slow or failing sinks can
lose live output; historical journal commitment is not recipient delivery
or fresh action authority. No arbitrary writer, crash recovery or
general observation provider is established.
See the [convergence contract](docs/RENEWAL_CONVERGENCE_RESEARCH.md).

[Controlled PR](https://github.com/RobertP-SyndicateLabs/SIC-lang/pull/16) · [Corrected Linux report](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/dff826d3035ef6c886dfb8e802963724bb9be4d9/tools/integration-ix/repair/REPORT.md) · [Corrected Fold report](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/9fbd0453533132c0cb571f693afcd9cb342ce82a/tools/integration-ix/repair-fold/REPORT.md) · [Post-merge Linux CI](https://github.com/RobertP-SyndicateLabs/SIC-lang/actions/runs/53237772102).

## Local machine-readable language checking

```sh
./sic aic capabilities
./sic aic check < request.json
```

The local read-only AIC interface provides versioned capability discovery
and structured static CHECK of exact submitted source bytes. It never
executes a manuscript or selects a runtime. See the
[AIC protocol and client example](docs/aic/README.md).

## What the language is designed to express

- **Intention:** WORKs declare their computational responsibilities;
  `MUST YIELD` states a return obligation and `TO YIELD` identifies the
  caller's result binding.
- **Responsibility:** explicit failures, bounded execution, lifetime and
  ownership; mutation and publication have defined boundaries.
- **Orchestration:** sequential and concurrent work, scoped information,
  service interactions and explicit communication.
- **Clarity:** exact adaptive INTEGER arithmetic, readable expression and
  control vocabulary, and stable diagnostics.

The canonical engine and legacy engine coexist. A manuscript explicitly
selects the C1 canonical grammar before execution; a canonical failure
does not retry using the legacy engine. Historical manuscripts without
the discriminator retain the established legacy path. Canonical and
historical vocabularies should not be mixed casually.

For the exact admitted semantics and compatibility boundaries, consult
[canonical grammar](canonical/grammar.ebnf), [canonical semantic contract](canonical/SEMANTIC_CONTRACT.md),
[historical compatibility](docs/language-design/H64_COMPATIBILITY.md)
and [canonical inspection commands](docs/language-design/H66_CLI.md).
Implemented features are not a claim of comprehensive security, general
race freedom or all-domain semantic equivalence.

## A runnable application: Core Observatory Live

[Core Observatory Live](examples/CoreObservatoryLive.sic) is a canonical
SIC manuscript that requests actual memory and CPU thermal information,
evaluates explicit policies and provides nine HTTP endpoints. When
required observations are unavailable, it is designed to report an
indeterminate assessment rather than invent a measurement.

The observation capability requires explicit opt-in. Run it locally,
then query the loopback endpoint from another terminal:

```sh
./sic run --observe examples/CoreObservatoryLive.sic
# In a separate terminal:
curl http://127.0.0.1:15081/health
curl http://127.0.0.1:15081/report
```

Stop the local service with Ctrl+C. Actual provider availability depends
on the host. The historical qualification includes physical Android ARM64
execution on a Galaxy Fold; this is not a guarantee of every host or
sensor. See the [examples index](examples/README.md).

## Integration I: qualified execution

The exact canonical consolidation and opt-in Runic source were qualified on
Linux AMD64 and a physical Galaxy Fold (Android ARM64) using Go 1.26.4.
On the Fold, all 18 canonical timing cells met the prespecified 5% noninferiority
margin, and ten substantive CLI workloads improved by 10.0–54.2% in paired
elapsed time. Adding Runic cleared 17 of 18 default-path cells; process startup
is inconclusive. The 10,000-iteration nested named WORK achieved 5.09x fresh
Runic speedup on the Fold (6.26x on Linux) with full admission included.
Small fresh invocations may favor canonical. Android race detection was not
run; Linux race checks passed, but some Linux timing cells remain inconclusive.
These are scoped results, not whole-language performance claims.
See [qualification evidence and limitations](tools/integration-i/FINAL_DISPOSITION.md).

## Research: Runic and computational economy

SIC expresses the intention. Semantic authority establishes its meaning.
Runic experiments investigate how to distill that checked meaning into
a smaller and cheaper executable representation without removing its
obligations.

As of the December 25, 2026 research checkpoint:

- A bounded exact-INTEGER Runic executor supports local bindings,
  conditional control, mutation and nested iteration in research overlays.
- Compact numeric operation records are 16 bytes rather than 48 bytes
  in the earlier generic representation. The measured admitted-plan heap
  fell 24–35% across seven WORK shapes.
- A complete fresh nested invocation (including independent admission)
  measured up to 6.75x against optimized canonical SIC in one later
  paired campaign; this is a workload-specific result.
- In the sustained, prepared CLQ.2c comparison, 6,157 bounded governed
  outcome configurations matched. Runic was 1.61–2.72x faster than the
  tested directly expressed Python comparator at 10,000 iterations
  (80/80 paired wins). The tested Go, Node.js, C and C++ comparators
  remained substantially faster.
- The first independent computational fact checker verified inductive
  range certificates over 415 operation positions per domain. It did not
  introduce specialized execution or authorize unguarded input assumptions.

These are **experimental results**, not a language-wide ranking or a claim
that default SIC execution uses Runic, native machine code, or complete verified
cross-language distillation. Full external source-admission equivalence
and realistic application comparisons remain open. Physical-device qualification
of the selected Integration I preview is now recorded separately above. The current comparisons include bounded deterministic
cancellation and resource/commitment obligations, not every SIC capability.

Read [the pinned comparative qualification](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/2126f6c5acfdb59ac977d2e05368ef9a7f154c32/tools/benchmarks/clq/clq2c/REPORT.md)
and [the complete research index](docs/RESEARCH_PROGRESS.md), which separates
qualified findings from deferred experiments. The design is documented in
[Runic architecture](docs/language-design/RUNIC_ARCHITECTURE.md); RuneCode
and native backends remain future work.

## Verification and compatibility

```sh
go test ./...
go vet ./...
bash scripts/run_examples.sh
```

The historical example script is an exit-code smoke suite, not proof
of full behavioral equivalence. For the maintained Gate H qualification
on the pinned source and supported toolchain, see
[H.7 qualification instructions](docs/language-design/H73_READINESS.md)
and [queued publication obligations](docs/language-design/H74_QUEUED_PUBLICATION.md).
Race qualification requires a supported host and C toolchain.

- [Development status](docs/development/CURRENT_STATE.md)
- [Roadmap](ROADMAP.md)
- [Historical tag and commit caveats](docs/development/HISTORICAL_RELEASES.md)
- [Research progress](docs/RESEARCH_PROGRESS.md)
- [Legacy R4 README at the preserved implementation checkpoint](https://github.com/RobertP-SyndicateLabs/SIC-lang/blob/391e294fb69601335d55c3451f3d49e74247a17c/README.md)
- [Security policy](SECURITY.md)
- [Contribution guidance](CONTRIBUTING.md)

## Philosophy and participation

SIC pursues comprehension, precision, coherence, economy, and character:
computational intent that is closer to how humans communicate, without
surrendering formal precision or disciplined execution. The ritual
vocabulary is intentional; it is meant to convey computational
responsibilities, not merely decorate familiar syntax.

Comparative superiority is an objective to demonstrate through evidence,
not an assumption. Researchers and developers are welcome to reproduce
the published experiments and examine diagnostic and semantic boundaries.
Formal contributions and broad release remain subject to the established
project gates.

Licensed under [Apache 2.0](LICENSE). If you wish to support further
development, see [GitHub Sponsors](https://github.com/sponsors/RobertP-SyndicateLabs).
