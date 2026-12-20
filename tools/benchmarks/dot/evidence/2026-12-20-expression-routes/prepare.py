from pathlib import Path
import subprocess,sys

here=Path(__file__).resolve().parent
root=Path(sys.argv[1])
lane=sys.argv[2]
subprocess.run([sys.executable,"-B","-O",str(here.parent/"2026-12-20-private-row-reads/prepare.py"),str(root),"overlay"],check=True)
if lane=="baseline":sys.exit()
def replace(file,a,b):
    p=root/file
    s=p.read_text()
    if s.count(a)!=1:raise RuntimeError((file,a,s.count(a)))
    p.write_text(s.replace(a,b))
(root/"canonical/dot_consequence_route.go").write_bytes((here/"route.go.txt").read_bytes())
replace("canonical/ast.go","type Expression struct {","type Expression struct {\n dotRoute uint8")
replace("canonical/validate.go","""func (v *semanticValidator) expression(
	e *Expression,
	scope *bindingScope,
	depth int,
) string {""","""func (v *semanticValidator) expression(e *Expression, scope *bindingScope, depth int) string {
    kind:=v.dotCheckExpression(e,scope,depth)
    if dotRouteEnabled {dotSetConsequenceRoute(e)}
    return kind
}

func (v *semanticValidator) dotCheckExpression(
	e *Expression,
	scope *bindingScope,
	depth int,
) string {""")
x="compiler/canonical_consequence_admission.go"
replace(x,"e.checkLifetime(expression.Span)","e.checkLifetime(expression.Span)\n route:=expression.DotConsequenceRoute()")
for fn,bit in [("canonicalFractionDependency","Fraction"),("canonicalProtectedExtraction","Extraction"),
               ("canonicalProtectedJSON","JSON"),("canonicalProtectedDivisor","Divisor")]:
    replace(x,"if "+fn+"(expression, frame)","if route&canonical.DotRoute"+bit+"!=0 && "+fn+"(expression, frame)")
replace(x,'''if (!planned || dotGuardMode != "plan" || !dotPreparedOrdinary(names,frame)) &&''',
'''if route&canonical.DotRouteLogical!=0 && (!planned || dotGuardMode != "plan" || !dotPreparedOrdinary(names,frame)) &&''')
(root/"compiler/dot_consequence_route_test.go").write_bytes((here/"route_test.go.txt").read_bytes())
if lane=="audit":
    (root/"compiler/dot_consequence_audit.go").write_bytes((here/"audit.go.txt").read_bytes())
    (root/"compiler/dot_consequence_counts_test.go").write_bytes((here/"count_test.go.txt").read_bytes())
    replace(x,"route:=expression.DotConsequenceRoute()","route:=expression.DotConsequenceRoute()\n dotAuditRoute(route, expression, frame)")
