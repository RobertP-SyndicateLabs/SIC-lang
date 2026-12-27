# Public package script verification (Linux AMD64)

The exact supplied runner was executed locally from a disposable clean
research commit based on maintained e8c118f2e8ffba2c1f664214bd94b00d08883cb2.
This was a local packaging check, not a public commit or a device run.
Go 1.26.4, Linux AMD64, CGO=0, GOMAXPROCS=2, PGO off. The initial archive
build refused automatic VCS stamping because the enclosing scratch
workspace had an inaccessible VCS marker; the runner now explicitly
uses -buildvcs=false. No SIC source was changed.

Five artifacts reproduced byte-for-byte against linux-reference:
cli-qualification.txt, cli-records.json, attempt-records.json,
malformed-records.json, negative-records.json. They are not duplicated
here. The three shipped manuscripts were independently executed
directly and matched generated source bytes and expected exit, output
and diagnostic. A direct single-field reserve edit to 30,000 cents
produced 69,999 remaining cents, matching the frozen fixture exactly.

Focused governance, full ordinary suite and vet all passed. The
runner concluded SIC_FLEET_E1A_linux_CORRECTNESS_PASS and verified
binary integrity and unchanged research checkout. The new raw logs
include the direct CLI records and test output. Android and race
detection were not run in this packaging stage (original focused
Linux race is separately preserved in linux-reference).

Exact runner SHA256: 75c8d281bc0122c700a63177c5704a6a93a07664838d6b225718abac05ba089b
