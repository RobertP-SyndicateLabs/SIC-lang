# AIC.2e — offline host observation and isolation contracts

**PASS for the bounded synthetic qualification only. HOLD all live trials.**
No host executable, external model, skill installation, activation or
distribution was used. No prior private study material was inspected.
Parent research fbd15dc4a300ba24107913fc83fece91081fba01; maintained
main 4d7748b59a3b36973155a69b9e769979c104ae1c unchanged. The original
AIC.2d files and checksum manifest were checked and remain immutable.

## Correction
The old normalized evaluator accepted OFF with discovery/activation/read
false and metadata name_description. The new version intentionally refuses
to interpret the old ambiguous metadata field. The operator-side mock adapter
distinguishes host inventory, experimental skill UI metadata, actual
model-visible experimental skill metadata, ordinary reference reads, and
unknown. UI evidence is not model context evidence. OFF plus any positive
skill discovery, metadata visibility, activation or skill-content read
rejects as contamination. False inventory discovery plus positive UI or
model metadata also rejects as inconsistent. Positive inventory with omitted
model metadata may be legitimate; do not assume missing model visibility
means absence. Reference reads are allowed in both arms.
 
Unknown/missing critical observations HOLD; do not infer false. Missing token
metrics are reported separately without blocking; successful mock gate is
not a successful task or preference result. A known ON discovery failure
can be a valid measurement, not an automatic experimental exclusion.
All evidence hashes, identity and source tags refer to synthetic records.
Hash binding only detects differences from an independently held expected
commitment, not forged attestations by a malicious collector. No claim
that a self-generated commitment authenticates source provenance.

## Qualification
Run `PYTHONDONTWRITEBYTECODE=1 python3 qualify.py` (Python 3 standard library)
in this directory. Deterministic output is in QUALIFICATION.txt.
12 positive combinations, 36 reference controls, 576 metadata/discovery
cells, 864 activation/discovery/consent/read cells, two explicit GPT
counterexamples (both reject), 60 preflight negatives, 28 critical unknown
controls, six behavior negatives, fourteen malformed/binding negatives and
three strict JSON controls. The 1,601 checks are synthetic observations /
assertions, not independent AI sessions. The metadata matrix oracle
explicitly compares the set of positive metadata witnesses and either
discovery state or OFF, independent of adapter predicate implementation.
The file contains no private prompt, task answer, trial schedule or grader.
The public test may generate a private mock replay file only by specifying
an explicit output argument; not required for reproduction.

No actual host log schema, model visible data, isolation enforcement or
security boundary has been validated by these tests. Model output is not
authoritative evidence of activation or isolation. The preflight harness
validates externally supplied isolation observations, not OS confinement.
No live readiness until the independently authorized next gate validates
the host adapters and actual isolation, amends the frozen protocol
prospectively, and fixes exact host/model/config and artifact digests.
