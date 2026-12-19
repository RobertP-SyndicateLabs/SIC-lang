from pathlib import Path
import sys

root = Path(sys.argv[1]) / "compiler"
p = root / "storage_compact.go"
s = p.read_text()
a = "if table.entries != nil || table.compact == nil {"
b = "\n\tfor p := table.compact; p != nil; p = p.next {"
if s.count(a) != 1 or s.count(b) != 1:
    raise SystemExit("missing instrumentation anchor")
p.write_text(s.replace(a, a+"\n\t\tdotCountLookups[0]++").replace(b, "\n\tdotCountLookups[1]++"+b))
(root/"dot_count_test.go").write_bytes(Path(__file__).with_name("count_test.go.txt").read_bytes())
