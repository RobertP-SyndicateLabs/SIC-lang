# FRESH.3 — Bounded nonempty canonical continuation shadow

Research-only test overlay. Base b7e080f0e00a842ed3f044d5045fb80a47498fb8,
tree bacfb164c2b359230796e18a3aff9630d65ecaa2. Extends FRESH.2
(996577ec903f7fae82b833d70b877432e65c6db2); no production source edits,
new grammar, authority changes, automatic refresh or publication permission.

## Witness

Unlike the empty MAIN used in FRESH.2, the fixture owns a checked, exact
four-instruction MAIN. An actual host-scoped simulated memory observation
is acquired first and discarded from the live computational store. Its
original historical metadata is retained on the executor. The actual
canonical passage engine executes the first two instructions on an owned
frame: `SIGIL x BE 7` and `x BECOMES x + 5`. The resulting retained
INTEGER is 12 after six instruction/expression entry charges. It is not
dependent on the old observation.

The host-owned split point is PC 2 (zero-based); this is a test harness
cut on real instructions, not a resumable MAIN invocation implementation.
The independent consumer reparses and rechecks exact source and compares
the checked work AST to the actual retained AST. It rejects any extra
live storage entry, wrong/non-INTEGER/protected/raw/observation-dependent
binding, unexpected frame context or restore ownership, unknown modeled
worker/effect/dependency state, output before the cut, or modified cut PC.
It binds actual executor, frame, work, output, retained value identity,
historical metadata, lifetime, provider, observation authority, acquisition
pointer, generation and cut version, source digest, timestamps, resource
counters and provenance. It does not use a caller-supplied certificate
safety Boolean. Producer and independent consumer do not grant new public
authority; they are private test functions, not cryptographic certificates.

Under the maintained scope mutex, with cancellation/lifetime checks,
the existing scope replacement and acquisition functions are used.
Natural expiry (not clock editing) permits a single replacement, fresh
retention does not. The certified version is consumed even if acquisition
or resumed computation fails; no stale rollback or implicit retry occurs.

After replacement, the same actual frame resumes its next checked local
instruction `SIGIL y BE x * 2`. The result is 24, after ten total
charges, preserving x and the resource allowance. Scope lock spans the
pure suffix instruction, not arbitrary effects or source observation
acquisition. The subsequent actual `SAY: y` is tested independently and
must still refuse with C1-R020 and empty stdout because the original
historical publication safeguard remains active. The fresh observation
is available only to the research host, not published or admitted as a
source value. This demonstrates continuation of a bounded computation,
not permission to deliver its result. Existing historical authority
and all previous expiry obligations are unchanged.

## Qualification design

- Independent Python powerset oracle enumerates 4,096 modeled flags,
  admitting only the empty set. The actual Go consumer matches the
  4,096 observations. All 12 individually omitted modeled guards have
  distinguishable oracle witnesses.
- The fixed arithmetic and charge model independently expects x=12 after
  six charges, y=24 after ten, and refusal of the next charge at a
  six-charge allowance.
- 24 altered certificate fields reject without acquisition. Twelve
  actual unsafe frame/store/control mutations reject both stale and newly
  issued certificates: extra/dependent/wrong-value binding, wrong frame,
  wrong PC, modified AST, lower budget, removed history, prior output,
  invisible/raw binding and temporary state.
- Natural monotonic expiry; two contenders attempting a single certified
  cut, one replacement and one resumption, original metadata retained,
  fresh sample fresh and combined dependency stale, old historical gate
  still rejects actual SAY. Old certified cut cannot replay.
- Synchronized provider cancellation during acquisition yields no value
  and performs no suffix; old history is retained and replay refuses.
  After acquisition, request and executor lifetimes are checked before
  and after local suffix. If cancellation is observed after a local
  commit, that commit is not silently rolled back; no research value is
  returned. Arbitrary host/provider behavior and bounded cancellation
  latency are not proved.
- Actual exhausted budget: six charges already consumed; replacement
  acquisition succeeds but next canonical charge refuses with C1-R001;
  no y or returned value, no output, no budget reset, consumed certificate
  cannot replay.

## Limits

This experiment uses exact allow-listed source and fixed private frame
ownership, synthetic host observation, pure straight-line prefix and
suffix and explicit PC. The mechanism does not discover general safe
cut points or scan an arbitrary live graph. Worker, call/capture,
alias/effect and unrepresented safety facts remain conservative fixture
state, as in FRESH.2. It does not support concurrent source mutation,
arbitrary providers, source-observation suffixes, arbitrary call graphs,
persistent external effects, dynamic observation-dependent control,
or an actual production MAIN suspension. No whole-run confidentiality,
general source proof, fresh-result publication, Android qualification,
or performance claim.

Reproduction: with Go 1.26.4 on PATH and repository containing base,
run `bash reproduce.sh REPO NEW_OUTPUT`. The wrapper uses isolated
git archive, manifest checks, ordinary regression/vet and Linux focused
race, independent model, deliberate omissions and restoration. Go
parallelism is capped at two because independent research campaigns were
running concurrently.

## Observed disposition

PASS within the above bounded shadow witness. After an executor reset,
the source was reconstructed and the complete wrapper executed from a fresh
Git archive with Go 1.26.4 Linux AMD64. All six focused test functions
(including the twelve actual-state subtests), ordinary repository regression,
vet, focused race on FRESH.3 and maintained generation tests, independent
Python model and restoration passed. Eight independent deliberately removed
implementation guards (retired, alias, worker, digest, PC, value, dependency,
history) all produced actual failing tests; the original compiled overlay
was restored byte-for-byte. See evidence files. The initial pre-reset
focused run was not used as final qualification evidence.

The wrapper reports no performance or physical device result. The public
evidence contains Go test observations, model output and identities only;
an incidental read-only host telemetry-token warning was omitted from
public evidence. It did not affect the pinned compiler or gate results.
