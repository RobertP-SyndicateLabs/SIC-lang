from pathlib import Path
import sys

here = Path(__file__).resolve().parent
root = Path(sys.argv[1]) / "compiler"
s = (here.parent/"2026-12-19-small-int-dispatch/small_int_test.go.txt").read_text()
a = s.index("func TestDotSmallIntBoundaries")
b = s.index("type smallExecution", a)
(root/"dot_row_admission_parity_test.go").write_text((s[:a]+s[b:]).replace('\n\t"math"','').replace('\n\t"math/rand"','').replace("dotSmallIntProbe","dotRowAdmission").replace("SIC_SMALL_MODE","SIC_ROW_ADMISSION_MODE").replace("TestDotSmallIntExecutionParity","TestDotRowAdmissionExecutionParity"))
for folder, name in [("2026-12-19-capacity-profile","dot_capacity_profile_test"),("2026-12-19-policy-row-profile","row_profile_test")]:
    (root/(name+".go")).write_bytes((here.parent/folder/(name+".go.txt")).read_bytes())
(root/"dot_row_admission_option_test.go").write_text("package compiler\n\nvar dotRowAdmission bool\n")
if sys.argv[2] == "clean":
    sys.exit(0)
if sys.argv[2] != "overlay":
    raise SystemExit("unexpected build lane")
(root/"dot_row_admission_option_test.go").unlink()
(root/"dot_row_admission.go").write_text("package compiler\n\nvar dotRowAdmission bool\n")
p = root/"canonical_consequence_admission.go"
s = p.read_text()
a = "\n\tif canonicalProtectedJSON(expression, frame) {"
if s.count(a) != 1:
    raise SystemExit("unexpected admission anchor")
p.write_text(s.replace(a, """
	if dotRowAdmission && dotAtomicIndexShape(expression) {
		return
	}
"""+a))
(root/"dot_row_admission_shape.go").write_bytes((here/"extraction.go.txt").read_bytes())
(root/"dot_row_admission_shape_test.go").write_bytes((here/"shape_test.go.txt").read_bytes())
