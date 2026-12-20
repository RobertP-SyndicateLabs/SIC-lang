"""Build a disposable local-control proof experiment."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
audit = len(sys.argv)>2 and sys.argv[2]=="audit"

def edit(p, old, new):
    f=root/p
    s=f.read_text()
    if s.count(old)!=1:
        raise RuntimeError((p,old))
    f.write_text(s.replace(old,new))

plan="canonical/guard_plan.go"
edit(plan, "type guardPlan struct{ names []string }", """// DotControlGuardNames is syntax metadata only. Unlike GuardNames, a
// successful view covers every reference, including the last comparison.
func (e *Expression) DotControlGuardNames() (GuardNameView, bool) {
    if e == nil || e.comparisonPlan == nil || !e.comparisonPlan.controlComplete {
        return GuardNameView{}, false
    }
    return GuardNameView{e.comparisonPlan}, true
}

type guardPlan struct {
    names []string
    controlComplete bool
}""")
edit(plan, 'x.comparisonPlan = &guardPlan{names: append([]string(nil), names[:n]...)}', """
        // The prefix plan stays exactly as before. The control shortcut is
        // available only when the final comparison introduces no new names.
        complete := true
        visitGuardComparison(x.Right, func(a *Expression) {
            if a.Kind == IntegerExpression { return }
            for i := 0; i < n; i++ {
                if names[i] == a.Value { return }
            }
            complete = false
        })
        x.comparisonPlan = &guardPlan{names: append([]string(nil), names[:n]...), controlComplete: complete}""")
admission="compiler/canonical_control_admission.go"
edit(admission, 'if canonicalProtectedDependency(expression, frame) {', '''if !(dotRowControlMode && e.dotRowControlOrdinary(expression, frame)) &&
        canonicalProtectedDependency(expression, frame) {''')
helper=(Path(__file__).resolve().parent/"local.go.txt").read_text()
if audit:
    helper=helper.replace('"os"', '"os"\n"sync/atomic"')
    helper=helper.replace("var dotRowControlMode", "var dotRowControlHits atomic.Uint64\n\nvar dotRowControlMode")
    helper=helper.replace("\n\treturn true\n}", "\n\tdotRowControlHits.Add(1)\n\treturn true\n}")
(root/"compiler/dot_local_control.go").write_text(helper)
