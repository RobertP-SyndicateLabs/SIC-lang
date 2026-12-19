"""Apply the old scratch patch and add a benchmark-only A/B switch."""
from pathlib import Path
import subprocess
import sys

d=Path(__file__).resolve().parent
root=Path(sys.argv[1]).resolve(strict=True)
def require(condition,why):
    if not condition:
        raise SystemExit(why)
require(not subprocess.check_output(["git","status","--porcelain"],cwd=root),
        "Use a clean disposable checkout.")
subprocess.run(["git","apply","--unidiff-zero",str(d.parent/"2026-12-19-syntax-shape"/"syntax-shape.patch")],cwd=root,check=True)
p=root/"compiler/canonical_bridge.go"
s=p.read_text()
original="\towner *CanonicalAltarService,\n) (err error) {\n\tlifetime := newExecutionLifetime(ctx)"
require(s.count(original)==1,"unexpected executor signature")
s=s.replace(original,'''	owner *CanonicalAltarService,
) error {
	return executeCanonicalWithShapeProbe(ctx, source, name, output, owner, true)
}

func executeCanonicalWithShapeProbe(ctx context.Context, source, name string, output io.Writer,
	owner *CanonicalAltarService, memo bool,
) (err error) {
	lifetime := newExecutionLifetime(ctx)''')
line="syntaxShapes: make(map[*canonical.Expression]consequenceShape),"
require(line in s,"unexpected memo construction")
s="\n".join(l for l in s.split("\n") if line not in l)
key="\n\tfor i := range manuscript.Works {"
require(s.count(key)==1,"unexpected manuscript loop")
s=s.replace(key,'''
	if memo {
		executor.syntaxShapes = make(map[*canonical.Expression]consequenceShape)
	}
'''+key)
p.write_text(s)
for src,name in (
    (d/"same_binary_probe_test.go.txt","same_binary_probe_test.go"),
    (d.parent/"2026-12-19-capacity-profile"/"dot_capacity_profile_test.go.txt","dot_capacity_profile_test.go"),
):
    (root/"compiler"/name).write_bytes(src.read_bytes())
