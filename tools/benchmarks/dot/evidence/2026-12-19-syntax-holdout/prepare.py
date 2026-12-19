import subprocess
import sys
from pathlib import Path

d = Path(__file__).resolve().parent
root = Path(sys.argv[1]).resolve(strict=True)
mode = sys.argv[2]
if mode not in {"timing", "counts"}:
    raise SystemExit("expected timing or counts")
subprocess.run([sys.executable, str(d.parent / "2026-12-19-delayed-syntax/prepare_delayed.py"), str(root)], check=True)

def replace(path, old, new):
    text = path.read_text()
    if text.count(old) != 1:
        raise SystemExit(f"unexpected source anchor in {path}: {old!r}")
    path.write_text(text.replace(old, new))

c = root / "compiler"
probe = c / "delayed_syntax_probe_test.go"
replace(probe, 'f, ok := fixtures[os.Getenv("SIC_DOT_SYNTAX_CASE")]', '''for name, f := range syntaxHoldoutFixtures() {
        var want bytes.Buffer
        refusal := executeCanonicalWithShapeProbe(context.Background(), f.source, profileName, &want, nil, 0)
        if want.String() != f.output || (refusal != nil) != (name == "edge-late-refusal") {
            b.Fatalf("unexpected control %s: %q %v", name, want.String(), refusal)
        }
        if refusal != nil {
            f.diagnostic = refusal.Error()
        }
        fixtures[name] = f
    }
    f, ok := fixtures[os.Getenv("SIC_DOT_SYNTAX_CASE")]''')
source = (d / "holdout_probe_test.go.txt").read_text()
bridge = c / "canonical_bridge.go"
if mode == "counts":
    replace(bridge, "type canonicalExecutor struct {", "type canonicalExecutor struct {\n\tdotShapeLookups, dotShapeHits int")
    for path in c.glob("*.go"):
        if "func (e *canonicalExecutor) consequenceShape(" in path.read_text():
            replace(path, "return classifyConsequenceShape(e.syntaxShapes, x)", """e.dotShapeLookups++
    if _, ok := e.syntaxShapes[x]; ok { e.dotShapeHits++ }
    return classifyConsequenceShape(e.syntaxShapes, x)""")
            break
    else:
        raise SystemExit("shape source not found")
else:
    source = source.split("func TestDotHoldoutCacheStats(", 1)[0]
    source = source.replace('\n    "github.com/RobertP-SyndicateLabs/SIC-lang/canonical"\n', "")
(c / "holdout_probe_test.go").write_text(source)
