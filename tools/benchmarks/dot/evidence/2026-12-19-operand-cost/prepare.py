from pathlib import Path
import re
import sys

here=Path(__file__).resolve().parent
p=Path(sys.argv[1])/"compiler"
e=here.parent
for folder,name in (("2026-12-19-capacity-profile","dot_capacity_profile_test"),("2026-12-19-policy-row-profile","row_profile_test")):
    (p/(name+".go")).write_bytes((e/folder/(name+".go.txt")).read_bytes())
s=(e/"2026-12-19-small-int-dispatch/small_int_test.go.txt").read_text()
benchmark=s[s.index("func BenchmarkDotSmallIntSentinel"):]
benchmark=benchmark.replace("\ttoggle := dotSmallIntProbe\n\tdotSmallIntProbe = false\n","").replace("\tdotSmallIntProbe = toggle\n","")
(p/"dot_operand_sentinel_test.go").write_text('package compiler\nimport ("bytes";"context";"os";"path/filepath";"testing")\n'+benchmark)
if sys.argv[2]=="clean":sys.exit(0)
if sys.argv[2]!="count":raise SystemExit("invalid lane")
def patch(filepath,name,fn):
    file=p/filepath
    s=file.read_text()
    matches=list(re.finditer(r"(?m)^func (?:\(e \*canonicalExecutor\) )?"+re.escape(name)+r"\(",s))
    if len(matches)!=1:raise SystemExit(f"missing/ambiguous function {name}")
    a=matches[0].start()
    z=s.find("\nfunc ",a+1)
    if z<0:z=len(s)
    file.write_text(s[:a]+fn(s[a:z])+s[z:])
def at(s,a,b):
    if s.count(a)!=1:raise SystemExit(f"missing/ambiguous anchor: {a!r}")
    return s.replace(a,b)
for func,file,field,fraction in [
  ("canonicalFractionDependency","canonical_fraction.go","fractionNodes",True),
  ("canonicalProtectedDependency","canonical_control_admission.go","protectionNodes",False),
  ("canonicalProtectedExtraction","canonical_consequence_admission.go","extractionNodes",None),
  ("canonicalProtectedJSON","canonical_consequence_admission.go","jsonNodes",None),
  ("canonicalProtectedDivisor","canonical_consequence_admission.go","divisorNodes",None),
  ("canonicalUnsupportedProtectedLogical","canonical_consequence_admission.go","logicalNodes",None),
]:
    def modify(s):
        i=s.index("\n\tif expression == nil")
        z=s.index("\n\t}",i)+len("\n\t}")
        s=s[:z]+f"\n\tdotOperands.{field}++"+s[z:]
        if fraction is not None:
            a="case canonical.ReferenceExpression:"
            s=at(s,a,a+"\n\tdotVisitOperand(expression.Value,"+str(fraction).lower()+")")
        return s
    patch(file,func,modify)
patch("canonical_consequence_admission.go","admitCanonicalConsequences",
    lambda s: at(s,"e.checkLifetime(expression.Span)","e.checkLifetime(expression.Span)\n dotBeginPreflight()\n defer dotEndPreflight()"))
patch("canonical_bridge.go","expressionValueCore",
    lambda s: at(at(s,"e.charge(canonicalExpressionCharge, expression.Span)","e.charge(canonicalExpressionCharge, expression.Span)\n dotOperands.expressions++"),
    "case canonical.ReferenceExpression:","case canonical.ReferenceExpression:\n dotOperands.refs++"))
(p/"dot_operand_counts_test.go").write_bytes((here/"counts_test.go.txt").read_bytes())
