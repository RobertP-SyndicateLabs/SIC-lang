from pathlib import Path
import sys

p = Path(sys.argv[1])/"compiler"
q = p/"canonical_consequence_admission.go"
s = q.read_text()
a = "if dotRowAdmission && dotAtomicIndexShape(expression) {"
if s.count(a) != 1:
    raise SystemExit("expected extraction guard")
q.write_text(s.replace(a,a+"\n\t\tdotExtractionCount++"))
(p/"dot_row_admission_count_test.go").write_text('''package compiler

import (
    "bytes"
    "testing"
)

var dotExtractionCount int

func TestDotRowAdmissionCount(t *testing.T) {
    prior := dotRowAdmission
    defer func() {dotRowAdmission = prior}()
    dotRowAdmission = true
    for _,f := range rowProfileFixtures(t) {
        dotExtractionCount = 0
        var out bytes.Buffer
        err := ExecuteCanonical(f.Source,profileName,&out)
        if out.String() != f.Output || rowProfileStatus(err) != f.Status {
            t.Fatal(f.Limit,err)
        }
        want := 1 + 4*f.Limit
        if dotExtractionCount != want {
            t.Fatalf("allowance %d: got %d want %d",f.Limit,dotExtractionCount,want)
        }
        t.Logf("allowance %d: %d eligible extractions",f.Limit,dotExtractionCount)
    }
}
''')
