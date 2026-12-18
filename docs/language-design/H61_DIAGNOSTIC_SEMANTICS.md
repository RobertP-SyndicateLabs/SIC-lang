# H.6a-II - Existing diagnostic semantic contract

Candidate semantic reconciliation of the 53 authenticated source
identities: 7 lexical, 7 structural, 17 semantic, 22 runtime.

H61_DIAGNOSTIC_SEMANTICS.json is a machine-consumable reviewed
catalog of existing diagnostic responsibilities, representation,
named declarations, source reference counts and recovery eligibility.
H60 remains the separate literal-source inventory.

The catalog fingerprints the H60 registry plus all its direct reference
sources and the non-test canonical Go source set. The permanent test
requires exact identity coverage and detects content or source-set drift.
Intentional source evolution requires explicit review of affected
mappings and refresh of affected fingerprints; fingerprints are not
a permanent prohibition on compiler development.

## Boundary rules

Frontend diagnostics retain code, source and span prior to manuscript
effects. Runtime errors retain code, source, span and underlying cause.
Existing associated observation metadata remains intact.

R008 and R013 are the only codes admitted to matching OMEN recovery,
and only with the matching CanonicalOmen cause. Other errors, raw host
failures and unexpected implementation panics are not implicitly caught.
R022 is an existing accounting diagnostic, not a general panic adapter.

CHOIR selection after worker completion retains unexpected panics first,
then parent host lifetime, then source-ordered R018 failures, then
source-ordered R001 failures, then remaining source-ordered language
failures. This is not a global ordering across unrelated operations.

ALTAR error delivery retains host termination first and then generic
HTTP internal error disclosure. CLI and ordinary API error rendering
are distinct contracts. Some host errors occur outside the canonical
runtime wrapper, including cancellation before manuscript admission.

## Qualification boundary

The catalog is not a change to production error emission, message text,
grammar, recovery, precedence, source coordinates or public disclosure.
The coverage check audits all 53 source identities; representative
execution fixtures test frontend admission, runtime rejection, named
consequence, writer cause, pre-entry cancellation and in-execution
cancellation. It does not claim dynamic reachability or exhaustive
end-to-end emission tests for every identity. Existing specific
compiler tests remain required.

Nonliteral or computed code creation, complete legacy diagnostic
equivalence, arbitrary host failure mappings, complete transport
disclosure policy and target-independent normative adoption remain
separate obligations. Existing historical publication safeguards
and conservative reachability are retained.
