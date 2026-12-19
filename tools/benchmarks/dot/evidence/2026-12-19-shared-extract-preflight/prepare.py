from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
p=Path(sys.argv[1])/"compiler"
lane=sys.argv[2]
subprocess.run([sys.executable,str(here.parent/"2026-12-19-row-extraction-admission/prepare.py"),
                sys.argv[1],"clean"],check=True)
s=(p/"dot_row_admission_parity_test.go").read_text().replace('dotRowAdmission = true','dotBatchMode = 2').replace(
    'case "fast":', 'case "syntax":\n        dotBatchMode = 1\n    case "fast":').replace(
    'dotRowAdmission = fast','dotBatchMode = 0\n if fast {dotBatchMode=2}').replace('last := dotRowAdmission','last := dotBatchMode').replace(
    'dotRowAdmission = last','dotBatchMode = last').replace("dotRowAdmission = false","dotBatchMode = 0").replace("dotRowAdmission","dotBatchMode")
(p/"dot_row_admission_parity_test.go").write_text(s)
(p/"dot_row_admission_option_test.go").write_text("package compiler\n var dotBatchMode uint8\n")
if lane=="clean":sys.exit(0)
if lane!="overlay":raise SystemExit("unexpected build lane")
(p/"dot_row_admission_option_test.go").unlink()
(p/"dot_batch_preflight.go").write_bytes((here/"preflight.go.txt").read_bytes())
(p/"dot_batch_shape.go").write_bytes((here.parent/"2026-12-19-row-extraction-admission/extraction.go.txt").read_bytes())
q=p/"canonical_consequence_admission.go"
s=q.read_text()
def at(x,y):
    global s
    if s.count(x)!=1:raise SystemExit(f"unexpected anchor: {x!r}")
    s=s.replace(x,y)
at("e.checkLifetime(expression.Span)","""e.checkLifetime(expression.Span)
    if expression.Kind==canonical.StructuredExtractionExpression && dotBatchMode==2 && dotAtomicIndexShape(expression) {
        e.dotSharedExtractPreflight(expression,frame)
        return
    }""")
at("if canonicalProtectedJSON(expression, frame) {","""if expression.Kind==canonical.StructuredExtractionExpression && dotBatchMode==1 && dotAtomicIndexShape(expression) {
        return
    }
    if canonicalProtectedJSON(expression, frame) {""")
q.write_text(s)
