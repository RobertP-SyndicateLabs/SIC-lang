from pathlib import Path
import sys

p=Path(sys.argv[1])/"compiler"
def replace(file, a, b):
    q=p/file
    s=q.read_text()
    if s.count(a)!=1:
        raise SystemExit(f"unexpected anchor {file}: {a}")
    q.write_text(s.replace(a,b))
replace("canonical_bridge.go", """for current := f; current != nil; current = current.parent {
		entry, exists := captureSigilEntry(""", """depth := 0
	for current := f; current != nil; current = current.parent {
		entry, exists := captureSigilEntry(""")
replace("canonical_bridge.go", """if exists {
			return current, entry, true
		}
	}

	return nil, sigilEntry{}, false""", """if exists {
			dotResolveDepth[min(depth, 3)]++
			return current, entry, true
		}
		depth++
	}
	dotResolveDepth[4]++
	return nil, sigilEntry{}, false""")
replace("canonical_bridge.go", """case canonical.ReferenceExpression:
		for current := frame; current != nil; current = current.parent {
			entry, exists, protected := readSigilBinding(current.sigils, expression.Value)
			if !exists {
				continue
			}
			if entry.canonical == nil {""", """case canonical.ReferenceExpression:
		depth := 0
		for current := frame; current != nil; current = current.parent {
			entry, exists, protected := readSigilBinding(current.sigils, expression.Value)
			if !exists {
				depth++
				continue
			}
			dotExpressionDepth[min(depth, 3)]++
			if entry.canonical == nil {""")
replace("canonical_control_admission.go", """case canonical.ReferenceExpression:
		for current := frame; current != nil; current = current.parent {""", """case canonical.ReferenceExpression:
		depth := 0
		for current := frame; current != nil; current = current.parent {""")
replace("canonical_control_admission.go", """if exists {
				return protected
			}
		}

	case canonical.UnaryExpression,""", """if exists {
				dotProtectionDepth[min(depth, 3)]++
				return protected
			}
			depth++
		}
		dotProtectionDepth[4]++

	case canonical.UnaryExpression,""")
(p/"dot_lexical_count_test.go").write_bytes(Path(__file__).with_name("counts_test.go.txt").read_bytes())
