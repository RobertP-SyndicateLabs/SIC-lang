# AIC.1 qualified read-only prototype report

## Disposition

Research prototype only: PASS for frozen local version 1, finite evidence
below. No public grammar, maintained runtime/CLI, main, research candidates,
COV.1/COV.2, Runic admission, execution selection or deployment changed.
No claim of production service readiness, portability, automatic language
choice, AI preference or program correctness.

## Design

The static machine-readable capability manifest is grounded in the exact
maintained canonical source and documented Runic preview, not experimental
features. It gives the baseline commit/tree, supported tool operations,
scope, limits, explicit exclusions, registry hash, diagnostic identities,
units, schemas and privacy/authority boundaries. It intentionally avoids
an exhaustive inferred capability matrix. The two implemented operations
are capabilities and check; all others are unsupported.

The independent executable is stdlib + canonical package (confirmed by
repository dependency listing); it does not depend on compiler, evaluator,
legacy analyzer, network or observation runtime. It directly calls the
same canonical.Check entry used by the maintained
`sic analyze --canonical <file.sic>`. Legacy
`sic analyze` without the flag is not the canonical checker.
It does not execute, emulate, lower, interpret CHECK as runtime admission,
evaluate expressions or solicit permission.

On checked/refused sources, response has the actual decoded byte SHA256.
Successful static validation returns work_count only, not AST or source
text. First canonical diagnostic preserves exact code, message and span
without reconstructing coordinates: offsets count bytes from zero; line
and Unicode code-point column count from one; the end is exclusive.
Lexical/structural/semantic phase comes from the exact H61 registry.
One fixed synthetic source label "manuscript" is used instead of a host
file path. On unrecognized errors, unexpected internal panic or invalid
diagnostic metadata, fail as a tool error without echoing internal data;
never falsely classify implementation faults as source refusals.

Unknown protocol version/operation is distinguished from malformed
transport, stale capability commitment, inconsistent source bytes and
actual canonical rejection. Runtime-unsupported source is not a CHECK
classification: a manuscript may CHECK and be unsupported by Runic.
No candidate executor is invoked even on a CHECK success. Existing
Runic remains opt-in and supports the narrower selected INTEGER WORK
subset described in the maintained preview. Examples: CHECK accepts
valid manuscripts with SAY, RAISE OMEN or zero-divisor expressions;
that does not mean execution succeeds. It cannot predict consequences or
confer authorization.

### Threat model and protocol

Single local subprocess, one ASCII JSON object on stdin, EOF required,
strict exact case key set, reject duplicate keys (including escaped
aliases), non-string/nested values, unknown fields, trailing data, stale
baseline/tree/manifest and mismatched source hashes. Canonical padded
base64 preserves malformed UTF-8 as source bytes so the actual checker
can emit its existing C1-L001 diagnostic. Request-byte cap is 6 MiB,
source cap is 4 MiB + 1 byte (one beyond canonical parser's source limit
to preserve its C1-P007 refusal at that boundary). Larger sources
produce a request error, not a language-level diagnostic. Output cap 64
KiB, message cap 4096 bytes; no arbitrary source or request reflection.
No caller-specified path, command, environment, URL, work selection or
execute option. Unrecognized diagnostics are tool errors, not fake
canonical diagnostics. JSON Schema constrains serialized shapes;
raw duplicate keys, canonical base64, byte limits, exact hash verification
and cross-field span ordering are enforced by the tool, not schema alone.

This is not an adversarial multi-tenant sandbox: EOF can be withheld and
the process may allocate memory for accepted input and ASTs; callers
must impose process-level wall-time/memory/CPU limits and own invocation
policy. No proof of safe resource use against all inputs. There is no
authentication, service, remote tool transport or OS confinement. Stdout
write failure is a nonzero exit, but a broken stream cannot guarantee a
complete JSON response. Runtime-fatal faults are outside ordinary panic
handling. Error output has no embedded request data; exact canonical
diagnostic messages are preserved, not silently redacted.

### Diagnostic privacy

Source audit found canonical diagnostic construction uses fixed messages
or expected grammar/token categories, closure owners and semantic domain
names, not arbitrary source identifiers, paths or literals. Eight hostile
source witnesses exercise invalid identifier, named WORK, type mismatch,
malformed header, unterminated text, illegal instruction, invalid escape
and text in comments; neither their private sentinel nor the host path
appears in prototype stdout/stderr. No secret leakage was observed in
these finite cases. Exact canonical message preservation is intentional:
if the underlying implementation changes, this must be re-audited;
the wrapper does not promise to sanitize arbitrary future diagnostic
messages. Digests, classifications, counts and spans can still reveal
source-derived information. Source itself is transmitted to the caller's
chosen process via stdin, not encrypted by base64. Keep sensitive source
and response out of unauthorized tools, models, logs and publications.

## Linux AMD64 Go 1.26.4 qualification

- 31 CHECK registry identities mapped exactly (7 lexical, 7 structural,
  17 semantic); all 29 source fingerprints in pinned H61 registry matched.
  Runtime diagnostic registry identities intentionally excluded.
- 2,106 direct comparisons with actual canonical.Check:
  43 tracked .sic fixtures, 2,048 seeded byte mutations and 15 boundaries;
  218 accepted, 1,888 refused. Exact full diagnostic span/code/message,
  success work counts, status and bound hashes. 18 distinct canonical
  diagnostics observed; registry mapping is not a claim that every code
  is dynamically reachable. Mutation seed fixed at 1729 and generated
  against actual pinned FirstLight. This compares the wrapper to actual
  implementation authority; it is not an independent proof of CHECK.
- 75 real process comparisons with unchanged canonical CLI:
  9 static CHECK passes and 66 canonical refusals (includes 43 historical
  tracked manuscripts and 32 focused specimens, some legacy examples
  correctly refused by canonical mode). Exact start coordinates, codes,
  messages, work counts and SHA256; full end coordinates independently
  compared in direct Go tests. Explicit Unicode/CRLF span expected values.
- 38 process-level malformed/stale/unsupported controls: duplicate
  keys, escaped duplicates, alias case, unsupported version/operations,
  source hash mismatch, strict base64, over-limit request and source,
  non-ASCII including escaped lone surrogate, argv/path injection.
- Read/write failure and bounded response controls; no private error
  message reflected; short stdout writes fail. Static-only division zero,
  SAY and RAISE witnesses establish absence of execution effects.
- JSON Schema 2020-12 self-check and all 113 response rows validated
  with jsonschema 4.26.0 plus six negative shape cases; request fixture
  validated. No runtime dependency on this optional validator.
- Whole Go regression passed, go vet passed, focused Linux race passed.
  No full race run or Android/ARM64 test claimed.
- Independent source authority: pinned canonical tree; reproducible
  runner authenticates every extracted tracked baseline Git blob.
- Process rows preserved deterministic gzip; decoded SHA256
  bda569fc9014880247d7bdb2935fb3c8c495896ab41d04e5d25b79fba055d0d5.
  The direct compare test records counts/codes, not every raw mutation row.

## Remaining gaps and next decision

The manifest is manually bounded and explicitly versioned, not a
generated exhaustive introspection catalog. It has no symbol query,
completion, repair suggestion, multi-error parser, dynamic admission,
coverage guarantee or runtime safety oracle. Some valid old examples
are refused by canonical mode; leave the maintained behavior intact.
The design can support future tool usability studies after separate
review of capability accuracy, protocol compatibility, real model task
results, cold-reader comprehension, privacy and trust boundaries.
No user task was sent to a model by this prototype.
