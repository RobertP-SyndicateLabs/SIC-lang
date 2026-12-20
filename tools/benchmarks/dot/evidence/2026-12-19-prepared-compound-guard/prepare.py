from pathlib import Path
import subprocess,sys
here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
lane=sys.argv[2]
subprocess.run([sys.executable,"-B","-O",str(here.parent/"2026-12-19-compound-guard"/"prepare.py"),
                str(root),lane],check=True)
if lane=="clean": sys.exit()
def replace(path,a,b):
    p=root/path
    s=p.read_text()
    if s.count(a)!=1: raise RuntimeError((path,a,s.count(a)))
    p.write_text(s.replace(a,b))
replace("canonical/ast.go","type Expression struct {","type Expression struct {\n dotGuard *dotGuardPlan")
replace("canonical/validate.go",'''case OpAnd, OpOr:
			v.requireType(left, "BOOLEAN", e.Left.Span)
			v.requireType(right, "BOOLEAN", e.Right.Span)''','''case OpAnd, OpOr:
			v.requireType(left, "BOOLEAN", e.Left.Span)
			v.requireType(right, "BOOLEAN", e.Right.Span)
            if dotPrepareGuard && depth == 0 { dotGuardPrepare(e) }''')
(root/"canonical/dot_guard_plan.go").write_bytes((here/"plan.go.txt").read_bytes())
replace("compiler/dot_compound_guard.go",'var dotCompoundMode = os.Getenv("SIC_DOT_COMPOUND") == "1"', '''var dotGuardMode = os.Getenv("SIC_DOT_GUARD_PLAN")
var dotCompoundMode = dotGuardMode == "walk"

func dotPreparedOrdinary(names []string,f *canonicalFrame) bool {
    for _, name := range names {
        for c:=f; c!=nil; c=c.parent {
            _, exists, protected := readSigilBinding(c.sigils,name)
            if exists {
                if protected { return false }
                break
            }
        }
    }
    return true
}''')
replace("compiler/canonical_consequence_admission.go",'''if canonicalProtectedExtraction(expression, frame) {''','''names, planned := expression.DotGuardNames()
    if planned && dotGuardMode == "fused" {
        // Shape contains no extraction, JSON or divisor. Keep the earlier
        // lifetime/fraction gate and the original logical refusal.
        if dotPreparedOrdinary(names,frame) { return }
        if canonicalUnsupportedProtectedLogical(expression,frame) {
            e.fail("C1-R021", expression.Span, fmt.Errorf("protected short circuit requires governed admission"))
        }
        return
    }
    if canonicalProtectedExtraction(expression, frame) {''')
replace("compiler/canonical_consequence_admission.go",
'''if (!dotCompoundMode || !dotOrdinaryCompoundGuard(expression, frame)) && canonicalUnsupportedProtectedLogical(expression, frame) {''',
'''if (!planned || dotGuardMode != "plan" || !dotPreparedOrdinary(names,frame)) &&
        (!dotCompoundMode || !dotOrdinaryCompoundGuard(expression, frame)) &&
        canonicalUnsupportedProtectedLogical(expression, frame) {''')
(root/"compiler/dot_prepared_guard_test.go").write_bytes((here/"guard_plan_test.go.txt").read_bytes())
