# H.4d.2 Diagnostic convergence candidate

SCRIBE is the canonical diagnostic instruction. Its contextual grammar is
SCRIBE: expression. Historical LOG and SCRIBE share the same historical
adapter and the same diagnostic publication function as canonical SCRIBE.

SAY remains ordinary communication; INSCRIBE remains serialization, not
publication. Canonical SCRIBE uses native rendering for public values and
does not render a protected payload. It checks observation admission before
evaluation and again before publication. Historical string conversion and
redaction remain compatibility behavior, not canonical coercion.

The shared publication function checks the execution lifetime and emits
the existing [SIC SCRIBE] prefix to the adapter's output writer. It
propagates writer errors. No persistent sink, network authority, or
additional publication capability is introduced. Cancellation cannot
retract output already accepted by a writer.

Native qualification remains pending. This is not a comprehensive
information-flow security or timing noninterference claim.
