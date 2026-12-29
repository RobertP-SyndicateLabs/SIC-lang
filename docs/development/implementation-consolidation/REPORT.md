# SIC implementation consolidation — disposition and delivery roadmap

**2026-12-29. Planning and authenticated evidence audit, not a promotion or release.** Creator authorized this consolidation and separately isolated APP.2 implementation only. No main, runtime, prior research or remote changes made by this audit. Integration VI–X are proposed scopes, not automatic authorizations.

## 1. Implementation-led mandate

SIC must develop as a superior **general-purpose language in its own right**. An engineer should be able to learn SIC once and write, debug, maintain and deploy increasingly varied sophisticated applications. Three complementary pillars:

1. Native capability, developer productivity and reliable, efficient execution. Broaden and deepen **both canonical SIC and Runic** when actual applications reveal limitations, preserving canonical semantic authority. Practical general-purpose superiority is not Turing completeness or a count of arithmetic benchmarks. Build libraries, reusable software and tooling as needed.
2. Independent AI competence and evidence-earned choice. Make SIC accessible with transparent documentation, usable tools, clear limits, then measure correct generation, repair, maintenance, cost and voluntary preference. Selection of another language is evidence to learn from, not suppress.
3. Faithful verified distillation/unification. Author once in SIC and eventually realize the same computational meaning in other languages or native targets without relearning each. SIC expresses intention; Runic preserves and distills meaning; RuneCode realizes execution. Foreign targets preserve obligations or refuse. Distillation is additional value, not a substitute for native capability.

Provisional effort heuristic: language/runtime implementation 30%, application development 25%, qualification/integration 20%, interoperability implementation 10%, formal verification 10%, exploratory research 5%. Assurance and governance remain mandatory across all categories. Every new work item should have a real task, demonstrated capability gap, coherent minimal change, acceptance manuscript and independent expected outcomes. End with a concrete disposition (ready, named blocker, rejected, superseded, long-term), not automatic another research campaign.

## 2. Authenticated reference and limits

| Reference | Commit | Exact tree |
|---|---|---|
| Main | b7e080f0e00a842ed3f044d5045fb80a47498fb8 | bacfb164c2b359230796e18a3aff9630d65ecaa2 |
| Research | 45229b60c515140a151c5415974532921fce74a8 | bfde8d10c3a6052c155a79d9867a2d03cf9251be |

Remote heads and local isolated tree identities confirmed. Read actual repo history, source map, maintained README/Runic guide, language contracts, principal campaign reports and selected evidence summaries. Main 563 tracked files and research 4,136; relative to integrated Gate H reference 391e294, 30 and 179 reachable commits respectively. These are not feature or test counts. Never merge wholesale research history.

INVENTORY.csv classifies published principal campaigns, integration ancestry, semantic obligations and selected pre-Runic trials; each source is pinned to a commit and SHA-256. PRE_RUNIC_SOURCE_CATALOG.csv separately pins 66 public earlier benchmark READMEs, historical sources not newly independently adjudicated. INTEROP-CONTROL.txt reproduces the reported type weakness against original checker unchanged. verify_inventory.py verifies sources and pinned trees from full clone.

Classification semantics:
- maintained: actual existing functionality, selected lineage or obligation attached to integrated runtime. Not every old research overlay shipped.
- ready_for_integration_qualification: strong enough bounded evidence to justify isolated current-main qualification; NOT permission to merge.
- requires_implementation: named missing/incomplete capability or enforcement.
- requires_specific_evidence: named open qualification gate, often a useful experiment with mixed cost.
- superseded: historical comparison, precursor or completed phase; preserve evidence and reuse methods, not old runtime as separate adoption candidate. Formal and CLQ witnesses remain relevant.
- rejected: adoption hypothesis failed its criterion, or inconclusive strategy cannot authorize action. Preserve negative evidence and any bounded correctness findings.
- long_term_research: design/longer objective, not currently delivered.

Rows include overlapping lineage and replication, never interpret count as distinct features. This audit did not rerun Go/Lean suites, access private Fold/grader archives, or independently execute every old report; privacy and frozen studies preserved. APP.2 is underway, not counted as passing or maintained. AIC.0 private pilot context not newly authenticated from repository. Old contract prose can predate adoption (e.g. H62 still describes FR.1 as experimental); reconcile via new current decision and docs, preserve historical evidence.

## 3. Maintained vs unfinished

| Area | Maintained canonical SIC | Maintained explicit Runic | Work |
|---|---|---|---|
| Numeric / types | Exact adaptive INTEGER with 65,536-bit ceiling; normalized exact FRACTION, explicit conversion, TEXT, BOOLEAN/TRUTH, CODEX/LITANY/VOID | Ordinary INTEGER only, exact + - * / %, negation and six comparisons | Actual missing operations, eligible FRACTION/TEXT/structured lowering |
| Control | DISCERN/OTHERWISE, AND/OR/NOT short circuit, REPEAT WHILE, mutation, named WORK | Branches/loops with admitted comparisons, fresh local lifetimes, acyclic nested calls/capture | Canonical already has compound Boolean; extend Runic rather than reimplement. Expand both wherever actual gaps are found. |
| Data | Strict structured JSON MANIFEST/EXTRACT/INSCRIBE, TEXT operations and structured equality | Non-INTEGER and effects excluded | General bounded native input, EOF, schema and lifetime, reusable collection/text operations where missing |
| Governance | INVISIBLE/EPHEMERAL, SEALED, context, refusal, ownership/containment, conservative observation/publication | Protected/ephemeral/contextual/effectful execution excluded | Actual pre-payload eligibility enforcement; dependency-aware continuation independently |
| Effects | WEAVE, CHOIR, governed ALTAR, explicit OBSERVE, local Core Observatory Live | No effects, observation or parallelism | Useful sustained application and explicit authority, no broad network access |
| Tooling | Go build, explicit canonical lex/parse/analyze, run. Historical unflagged adapters/placeholders not complete toolchain. | Opaque prepared handles and explicit CLI routes | Versioned capabilities/CHECK, useful diagnostics, modules/library/editor tools as application needs justify |
| Assurance | H60/H61 identities, H62 domain, H63 cost, H64 compatibility, H65 effects, H68/H7 qualification | Independent actual record verification, tested preservation | Actual records and modeled/empirical trace correspondence, branches/loops; not whole compiler proof |
| Translation / native | Maintained engine in Go, no automatic foreign generation or native compiler | Private numeric representation, not public ABI | Interop.1+ actual verified generated artifacts, native/RuneCode later |

The pinned README, docs/RUNIC_PREVIEW.md, canonical parser/validator and H62–H66 contracts establish the supported boundary; older abbreviated grammar docs do not exhaust current parser capabilities. Current nested 128 reachable acyclic WORKs, 512 slots/4,096 records per WORK, 8,192 aggregate slots/16,384 aggregate records; canonical logical default 1M steps/128 active calls distinct from I/O and other host limits. Named WORK selection is *not* MAIN's authority or policy; complete source CHECK first, no fallback. Canonical default, both Runic routes explicit.

I-A selected 44 canonical source files, I-B selected the R.3b.1a direct-PC single preview; no wholesale research merge. Integrations III–V: exact FRACTION-to-TEXT, single-WORK signed quotient/remainder, nested acyclic execution then nested signed quotient/remainder. Physical COV.3a correctness only. COV.2d prepared Fold ratios 1.55–1.96x, short fresh substantially slower, sustained fresh mixed. Historical CLQ.2c governed sustained prepared Runic 1.61–2.72x vs direct Python on five workloads; Go 6.64–7.51x faster than Runic, C family led too. Distinct contracts/generations; no universal dominance or compounded ratios.

## 4. Immediate candidate queue (not sequence of new authorizations)

| Priority | Candidate | Required promotion evidence |
|---|---|---|
| P0 | APP.2 standalone evidence application and native ingestion | Exact current tree, real corpus, independent outcomes, stringent I/O/refusal and ownership tests; only current implementation authorization |
| P1 | Fleet Reserve Audit E.1a (33 fixtures, 19 refusals) and APP.1 | Rebase as documented runnable examples incl. negatives; APP.1 trusted transport replaced after APP.2 passes. E.1a synthetic scope, not real allocation decisions. |
| P1 | AIC.1b read-only capability/CHECK tooling | Bind current grammar/runtime incl. new ingestion, strict requests/version/source hashes, static diagnostic parity and privacy sentinel; no execution or live trial. Useful separately from skill distribution. |
| P1 | Documentation reconciliation | README current; RESEARCH_PROGRESS, H62 FR.1 prose and historical state docs older. New current pointer and validated examples; leave frozen evidence intact. |
| P2 | R.3b.2d typed equality/adaptive structural audit | Separate candidates, exact current record field/null/empty/diagnostic/ownership parity and corruptions, both routes where applicable. |
| P2 | R.4c.4 + physical .4a guarded explicit-slot | Strongest scoped performance candidate; only if realistic application profiling shows need. Old single-WORK profile not generalized nested. Guard+exact fallback; current-main correctness, independent controls and Fold. |
| P3 | R.4c.7 unified shared direct producer | Allocation/retention benefit, no broad latency or Fold qualification; depends on explicit-slot eligibility and demonstrated memory need. Native ARM64 replication. |
| P3 | AIC.2c skill prototype | Local package/docs/examples only; requalify offline on current capabilities while preserving frozen study. No distribution or activation now. |
| hold | R.4d.1 scoped reuse, R.3c proof supply, R.3b.1b lazy provenance, earlier mixed H8 overlays | Named application need + economics and current exact semantic tests. No unreviewed combinations. |
| reject/hold | R.4b blocks, R.4d.2 automatic recommendation, R.2d combination, packed private rows, warm-tail | Preserve negative/inconclusive outcomes. Fresh hypotheses and unseen prospective corpus only if warranted; no automatic dispatch. |
| hold | CONF.3/FRESH.3/Interop.0 | Shadow/correspondence prototypes are not actual production enforcement or translators; specific implementation gates below. |

P0 and P1 give direct developer value quickly. Seven ready inventory *rows* include repeated evidence for the R.4c.4 family; they are not seven independent capabilities. Research-to-main backlog is measured by distinct useful candidate decisions, not archival proof/negative reports that should never be merged as runtime.

## 5. Dependency-ordered roadmap

### VI Native data handling — current APP.2 candidate

Define explicit host input authority, bounded file/stdin data, precise row/byte/depth/type validation, explicit EOF distinct from failure/empty line, state carried within one owned execution, logical accounting and cancellation, no ambient path/network grant. Existing grammar/authority where possible; new vocabulary or semantics needs specific Creator review. Runic unsupported effects still refuse.

Acceptance: actual 32,276 COV.3a public evidence rows, independent expected outcomes and exact ordered key set, complete nested field equality, result:

```text
EVIDENCE_AGREEMENT|32276|16282|15344|554|64|32
```

No Python transport, batching or eight-field external state carry on actual run. Native Go runtime input substrate is SIC functionality; external independent test oracle/fixture preparation remains legitimate. If native gzip or path support not implemented, explicitly distinguish ordinary pre-decompressed file/stdin. No premature success summary, resource/refusal on truncated/extra/malformed rows, bool/float vs INTEGER, schema mismatches, duplicate decoded keys, limits and overflow, cancellation and I/O cleanup. Test input authority, stale/forged state, error context without leaking sensitive payload; detect intentionally omitted EOF or misclassification. Prior accepted ordinary outputs not globally rolled back (H65); auditor specifically withholds summary until complete validation. Exact main-based candidate, Linux race/H7 and physical Fold where supported; no integration granted yet.

### VII Computational expansion and reusable software

Use native auditor and diverse app portfolio as requirements, not a speculative keyword checklist. Canonical already supports Boolean algebra, TEXT/FRACTION and several structured operations; demonstrate actual missing collection construction/update/iteration, text handling, compositional types, library/modules/import/version/developer tools as needed. Extend Runic compound logic/short circuit including exact charges and source spans, then eligible FRACTION/TEXT/structured operations. Broaden canonical too as actual application tasks demand. Calls/recursion and richer composition have separate frame/lifetime/resource obligations; protected/effectful Runic separate.

Acceptance portfolio:
- Offline synthetic logistics/inventory simulator building on E.1a. Changing data, maintenance/availability/reserves, understandable policy and exact audit/refusal. No real vehicle control or dispatch.
- Exact ledger/data reconciliation with mixed Unicode TEXT, structured records, INTEGER/FRACTION, resource and input faults.
- Long-running local Observatory/reporting plus non-domain-specific CLI text/data utility. Cancellation, lifecycle/cleanup, bounded effects.
- Shared reusable code used by two independently authored applications; cold reader can modify a rule and predict a refusal. Record how much needed code can be written in SIC without compiler alteration/foreign helpers. Compare same independently defined tasks and outcomes, not Turing completeness.

FV.1h alongside chosen branch/loop profile, actual emitted record and modeled/observed outcomes, mutable state and source provenance. No need to wait for hypothetical full compiler proof. **Dependency VI input substrate, actual demonstrated application gaps.**

### VIII Information integrity — separate CONF/FRESH gates

CONF.4: actual narrow pre-payload enforcement on disposable candidate. CONF.3 binds owner/generation in shadow after argument binding, not pre-payload enforcement. Define issuer/proof, bound exact source/profile/owner/storage generation, one-shot consumption, cancellation/expiry and linearization under concurrent state change. Independent arithmetic domain checking before secret-dependent consequence; unknown refuses uniformly. Distinct protected inputs differential, identical public domains, no mutation or published protected value; preserve C1-R012 and disclosure rules. No physical side-channel/whole-run confidentiality claim.

FRESH.4: actual nonempty multi-binding continuation, independently checked dependency/live state and several permitted cuts. FRESH.3 is narrow four-instruction fixture, x=12 then y=24 with 6→10 charges, host observation discarded; not general suspension or new source authority. Explicit replacement and owner generation, stale/replayed/forged controls, concurrent contenders one winner, cancel/budget/provider failure, preserve historical expiry and refuse unauthorized publication. Eligibility to continue ≠ authority to publish.

Acceptance: successive changing synthetic observations in local app, legitimate resumed calculations, independently checked dependency history and refusal of stale publication. CONF and FRESH must not be merged together by implication.

### IX Interoperability — distinct from native application development

Interop.0 interpreted a portable 18-record restricted contract, not actual Runic numeric encoding or generated Python/Go artifacts. 25 operator pairs, 8 triples, 4,583 valid cases (only projected start line, not complete spans). Independent review and **this audit's reproduction** found Python `verify` accepts False for integer line 0 and 6.0 for integer line 6. Go Line is int, target ordinary json.Unmarshal is trusted local harness not safe untrusted decoder. Correct before widening, valid case evidence preserved.

Interop.1: exact field schema (type(value) is int, not bool/isinstance coercion), reject duplicates/extra/missing/case aliases and malformed numeric/wire types, exact bounds and ordering; qualify both targets before execution. Independently verify actual admitted numeric Runic record, complete spans and continuation/fidelity, then generate restricted Python and Go **source** from same SIC manuscript. Bind source bytes/profile/records/target/toolchain/capability/domain and artifact digest; independent checker reconstructs actual semantics and verifies generated artifacts, not generator self-check or hash alone. Prevent post-check replacement. Exact quotient truncation toward zero, dividend-signed remainder, arbitrary precision vs fixed-width wrap, intermediate ceiling, zero refusal, cancellation before budget, full spans and ordered effects. Real synchronized cancellation and malformed artifact negative controls, supported host assumptions stated. Unsupported case refuses, no silent weaker translation. Broader targets Rust/C/LLVM IR/Wasm/native after profiles and explicit gates.

Acceptance one bounded SIC manuscript emits independently runnable Python/Go artifacts with identical qualified full outcomes against canonical reference. Unsupported/malformed artifacts rejected before execution. No CLI spelling or production target yet; one engineer should eventually reuse SIC knowledge across many realizations.

### X AI-native tooling and actual authoring evidence

AIC.1b local capability/CHECK can become maintained earlier (P1), separate from live experiments. Versioned exact manifest, static check not runtime correctness/permission, diagnostic source/span/code/hash, privacy constraints and examples. AIC.2g native host observation and provider-only egress isolation, shell denial, independent grader, metadata/discovery/consent/activation/read chronology. AIC.2f 270 synthetic checks + 40 offline process assertions; netns denied, no live model/host observation. Do not bypass or claim actual isolation from mocks.

Preserve both frozen studies and private tasks. Equal docs/tool access, fixed prompts/order, independent behavioral grader, no contamination. Separate authorization for live model calls or skill installation/distribution (none here). Measure informed initial choice, competence, experience/transfer and blind discovery separately and skill packaging effect separately. First PASS model should not be steered; independent outside model must author/check/repair/execute meaningful SIC app without developer coaching; compare correctness, time, tokens and repairs and later voluntary selection. No preference demonstrated yet.

### Longer-term integration

Native RuneCode/compiler/ABI after real profile breadth and independently verified artifact correspondence; explicit selectable route, exact memory/ownership, bounds, code and trusted environment; no automatic economic selector or domain narrowing. Real app library ecosystem, interoperability/FFI roundtrips, modules/package management, editor/tooling, sustained reliability, reproducible deployment and independent onboarding necessary to general-purpose goal. Separate native release/Creator gate.

## 6. Integration gates

1. Scope task and proven gap, exact baseline tree, non-goals, affected semantic profiles; independent frozen acceptance oracle before candidate result. Get Creator authorization for vocabulary/semantic changes and merge scope.
2. Isolated reproducible patch/manifest, changed-path allowlist, preserve prior refs. No unreviewed optimizers, implicit dispatch or default change. Inspect all authority/ownership and lifetime effects.
3. Clean full gofmt/build/test/vet, Go1.26.4 qualification or justified version, supported Linux race and H60/H61/H68/H7, full CLI stdout/stderr/status, exact spans/diagnostic identity, budget/cancel/cleanup, negative controls that actually fail, independent oracle. Relevant previous COV/FR/CLQ on exact resulting tree. New I/O and representation limits explicitly enforced.
4. Physical Fold correctness for exact candidate as appropriate; Android race absent if unsupported, not assumed from Linux. Separate performance with current contract, paired balanced order, self-controls/noise, independent sessions, fresh/prepared and sustained, allocation traffic vs retained vs RSS separately. Uncertainty is not pass, correctness-only no speed claim; no compounding different benchmark ratios.
5. Independent review of exact candidate and oracle, proof scope and independently replayed theorems where applicable; classify disposition with named remaining blocker. Never replace empirical implementation validation by proof count.
6. Separate redacted/publication, PR and explicit Creator merge authorization, expected base/head/tree and exact path inventory, pre/post H7 and Linux race, physical evidence exact tree where required. Stop on drift and requalify. Keep pre-integration rollback ref and reviewed revert rather than rewriting history. Reconcile docs/examples in authorized scope, keep canonical default, explicit Runic; no live AI trials, skill distribution, automatic dispatch, unrelated production or release/tag activation.

## 7. Progress measurement

- Native app acceptance: APP.1 32,276 rows in 127 invocations, one trusted Python adapter carrying eight decimal state fields. Target one native user-level execution, same exact final output and refusals; Core Observatory is already maintained local application demonstration. Count distinct documented maintained apps with positive/negative acceptance, not legacy exit-code examples.
- Dependencies: count external executable helpers in actual app, externally carried semantic state and policy outsourcing (build tools, fixture generator and independent grader separate).
- Capability coverage by canonical/Runic single/Runic nested/target profile and unsupported refusal. Increment on exact qualified merge; multiple routes not multiple syntax features.
- Candidate disposition: count distinct useful pending candidates (not archival research), age since qualified, named gate and review decision. Track design-to-main time, post-merge regressions and rollback readiness.
- Real task coverage: diverse preregistered portfolio, task success without compiler changes or foreign helpers, independently expected exact output and failure, human cold reader time/error/maintenance correctness.
- Generated-language coverage: currently zero maintained automatic foreign source generation; Interop.0 portable interpreters not counted. Track independently checked distinct source/artifact profiles with matched full contract.
- Independent AI competence/preference: no demonstrated preference, distinguish static and hidden runtime correctness, token/time/revisions and voluntary choice after matched experience; preserve honest negative observations.
- Runtime and assurance: fresh vs prepared vs process startup, sustained throughput/tail latency, allocation/retention/RSS, independent semantic controls incl. cancellation and refusal. Freeze baselines and contract; raw and matched governance separate. No universal claim from a benchmark.

Every integration should deliver a user-visible capability or necessary risk reduction anchored in a real application, with evidence of retained obligations. Revisit this report after APP.2 qualification to update its actual narrower/broader scope and decision. Do not authorize the rest of the roadmap by implication.
