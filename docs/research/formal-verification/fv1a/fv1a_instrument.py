"""Disposable observer only; patches exactly three files in pinned copy."""
from pathlib import Path
import sys
root=Path(sys.argv[1])
def replace(file, old, new):
    path=root/file
    s=path.read_text()
    assert s.count(old)==1,(file,old,s.count(old))
    path.write_text(s.replace(old,new))
replace(Path("compiler/canonical_bridge.go"),
"""func (e *canonicalExecutor) checkLifetime(
	span canonical.Span,
) {
	if err := e.lifetime.err(); err != nil {""",
"""func (e *canonicalExecutor) checkLifetime(
	span canonical.Span,
) {
	fv1aEvent("P", span, "")
	if err := e.lifetime.err(); err != nil {""")
replace(Path("compiler/canonical_accounting.go"),
"	e.steps += cost\n}",
"	e.steps += cost\n	fv1aEvent(\"C\", span, \"\")\n}")
replace(Path("compiler/canonical_bridge.go"),
"""func (e *canonicalExecutor) fail(
	code string,
	span canonical.Span,
	cause error,
) {
	dependency""",
"""func (e *canonicalExecutor) fail(
	code string,
	span canonical.Span,
	cause error,
) {
	fv1aEvent("F", span, code+"|"+fmt.Sprint(cause))
	dependency""")
replace(Path("compiler/canonical_bridge.go"),
"""	return valueFromInteger(value)
}

// evaluate preserves computational identity""",
"""	fv1aEvent("M", span, value.String())
	return valueFromInteger(value)
}

// evaluate preserves computational identity""")
replace(Path("compiler/canonical_bridge.go"),
"""		e.checkValueObservationPublication(instruction.Span, value)

		return typedExecutionReturn(value)""",
"""		e.checkValueObservationPublication(instruction.Span, value)
		if n, ok := value.asInteger(); ok { fv1aEvent("R", instruction.Span, n.String()) }
		return typedExecutionReturn(value)""")
(root/"compiler/fv1a_observer.go").write_text('''package compiler

import "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"

var fv1aSink func(string, canonical.Span, string)
func fv1aEvent(k string,s canonical.Span,v string) {
 if fv1aSink != nil { fv1aSink(k,s,v) }
}
''')
