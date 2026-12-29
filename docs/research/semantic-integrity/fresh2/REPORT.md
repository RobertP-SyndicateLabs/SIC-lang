# FRESH.2 bounded explicit continuation shadow prototype

Disposition: PASS within the bounded synthetic host witness. No maintained
source changes, activation, implicit refresh, authority change, or publication
permission. Base 4d7748b59a3b36973155a69b9e769979c104ae1c and exact tree
081c3091acdfac0df599c51605bf41e133902e7b. Prior FRESH.1 design at 0dfe2e4.

The single test-only overlay privately models a cut on an exact canonical
checked empty MAIN (zero source instructions) after a host-owned observation
which is discarded from the computational continuation. An external test
observer retains old metadata solely to check non-renewal. The modeled
prefix is empty; totality and lack of source effect are trivial in this
bounded witness, not a general source proof. Actual scope and executor state
are used, but worker, call/capture/alias/restore/effect/failure obligations
not represented by existing accessible executor fields are fixture-owned
Boolean model state, not inferred by a general runtime frame scanner.
No arbitrary caller-supplied state summaries are promoted to authority.

Producer issues a certificate binding owner, scope, authority, acquisition
pointer, source hash, generation, cut version, resource counters,
snapshot start/completion, age, provenance, provider wrapper, lifetime and
executor identity. Independent checker does not call producer and rechecks
source bytes and canonical.Check empty MAIN structure; rejects all 12
modeled nonquiescent/unknown flags and actual unexpected call/CHOIR,
observation control/reachability/expression and altar state. Nonempty but
valid checked manuscript is refused even with newly issued certificate.
Provider wrapper and authority are trusted fixture-owned; proof is not a
cryptographic token and does not verify arbitrary mutable provider internals
or arbitrary host mutation. No public API.

Actual replacement uses maintained prepareNextObservationGenerationLocked
and valueForDependencyLocked under the same scope mutex, after cancellation
and proof checks. Fresh retention does not start a generation. Existing
expiry-only, persistent failure, group errors, invalid/incomplete snapshot
and overflow rules remain in the maintained transition. Cut version is
consumed on replacement even if acquisition fails; no automatic retry or
stale rollback. Scope and owner lifetimes are checked before transition and
after acquisition, with maintained provider acquisition checks. A provider
that ignores cancellation can still delay the return; no bounded-time claim.
The fixture owns all non-scope state; arbitrary concurrent owner-state
mutation is not allowed or proved safe. No production change.

## Qualification evidence

- 4,096 enumerated Boolean states through actual checker: one admitted.
  Separate Python powerset oracle detects all 12 one-guard omissions.
- 18 independently mutated certificate fields all refused directly by
  checker and transition without acquisition; wrong valid source refused.
  Stale model/source/counter/call mutations checked in sequence.
- Actual natural monotonic expiry on synthetic provider; two concurrent
  contenders, exactly one replacement, two total memory reads, generation
  advances once; old metadata and original start remain unchanged;
  mixed dependency remains stale, fresh value is fresh. Resource step
  count (17) and allowance (91) unchanged. Existing historical-only
  rejection remains enforced. Stale certificate replay refused.
- Actual synchronized provider cancellation using entered/release channels;
  canceled call yields error, stale original metadata unchanged; canceled
  certificate cannot replay. No timing-based scheduling inference.
- Four deliberate implementation omissions (retired dependency, alias,
  worker, source digest) detected by real test failures; restored version
  passes. Initial digest-mutant run survived because the test checked the
  transition refusal at a fresh instant, masking false admission. This was
  not considered a detection; a direct checker assertion was added and all
  four mutations rerun. Private raw evidence preserves initial run.
- Full Go 1.26.4 Linux AMD64 regression, vet, focused race on new and maintained
  generation tests passed.

Reproduce with pinned Go on PATH, a Git repository containing exact base,
and a new output directory: bash reproduce.sh REPO NEW_OUTPUT.
Wrapper syntax checked and all constituent gates executed in isolated
baseline archive or separate mutation reconstruction; complete wrapper as a
single invocation not performed. No physical Android test. This experiment
does not solve the ordinary batch scope limitation, prove a general
source-level continuation theorem, or retire historical publication
authority. General live store closure, source/control totality, old
side-effect and worker auditing, publication route and end-to-end proof
remain separate future gates. No performance, security noninterference,
or production readiness claims.
