from pathlib import Path
import subprocess,sys

here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
lane=sys.argv[2]
env=here.parent/"2026-12-20-expression-routes"
subprocess.run([sys.executable,"-B","-O",str(env/"prepare.py"),str(root),"overlay"],check=True)
if lane=="prior":sys.exit()
def edit(path,a,b,count=1):
    p=root/path
    s=p.read_text()
    if s.count(a)!=count:raise RuntimeError((path,a,s.count(a)))
    p.write_text(s.replace(a,b))
guard="canonical/dot_guard_plan.go"
s=(root/guard).read_text()
i=s.index("// Guard plan describes")
j=s.index("type dotGuardPlan",i)
(root/guard).write_text(s[:i]+'''// DotGuardNames returns a read-only handle; no backing slice escapes.
type DotGuardNameView struct{ plan *dotGuardPlan }
func (v DotGuardNameView) Len() int { if v.plan==nil {return 0}; return len(v.plan.names) }
func (v DotGuardNameView) At(i int) string { return v.plan.names[i] }
func (e *Expression) DotGuardNames() (DotGuardNameView,bool) {
    return DotGuardNameView{e.dotGuard},e.dotGuard!=nil
}

'''+s[j:])
edit("compiler/dot_compound_guard.go","func dotPreparedOrdinary(names []string,f *canonicalFrame) bool {\n    for _, name := range names {",
'''func dotPreparedOrdinary(names canonical.DotGuardNameView,f *canonicalFrame) bool {
    for i:=0; i<names.Len(); i++ {
        name:=names.At(i)''')
x="compiler/canonical_consequence_admission.go"
p=root/x
s=p.read_text()
i=s.index('    if planned && dotGuardMode == "fused" {')
j=s.index("    if route&canonical.DotRouteExtraction",i)
p.write_text(s[:i]+s[j:])
edit(x,"route:=expression.DotConsequenceRoute()",'''route:=e.ownedConsequenceRoute(expression)''')
edit(x,"names, planned := expression.DotGuardNames()",
     "names, planned := expression.DotGuardNames()\n    planned = planned && e.ownsCheckedTree")
edit(x,'''if route&canonical.DotRouteLogical!=0 && (!planned || dotGuardMode != "plan" || !dotPreparedOrdinary(names,frame)) &&
        (!dotCompoundMode || !dotOrdinaryCompoundGuard(expression, frame)) &&''',
'''if route&canonical.DotRouteLogical!=0 && (!planned || dotGuardMode != "plan" || !dotPreparedOrdinary(names,frame)) &&''')
edit("compiler/canonical_bridge.go","type canonicalExecutor struct {","type canonicalExecutor struct {\n ownsCheckedTree bool")
edit("compiler/canonical_bridge.go","executor := &canonicalExecutor{\n\t\taltarOwner: owner,","executor := &canonicalExecutor{\n        ownsCheckedTree: true, // Check above returns a fresh tree, never exposed by this entry point.\n\t\taltarOwner: owner,")
# Warm benchmark harnesses own their checked fixture. The explicit flag
# is test-only and does not expose entry from caller-supplied ASTs.
edit("compiler/dot_capacity_profile_test.go","e := &canonicalExecutor{lifetime: life,",
     "e := &canonicalExecutor{ownsCheckedTree:true,lifetime: life,")
edit("compiler/dot_prepared_guard_test.go","plans = append(plans, names)",
'''v:=make([]string,names.Len())
            for i:=range v {v[i]=names.At(i)}
            plans = append(plans, v)''')
edit("compiler/dot_prepared_guard_test.go","e := &canonicalExecutor{name: profileName, lifetime: newExecutionLifetime(ctx), output: &bytes.Buffer{}}",
     "e := &canonicalExecutor{ownsCheckedTree:true,name: profileName, lifetime: newExecutionLifetime(ctx), output: &bytes.Buffer{}}")
# Historical overlay tests still exercise eligibility, oracle, live ownership and
# plan mode. The retired fused/walk options are not used in the candidate.
for name in ("ownership","ownership_test"):
    (root/"compiler"/("dot_plan_"+name+".go")).write_bytes((here/(name+".go.txt")).read_bytes())
