from pathlib import Path
import sys

p = Path(sys.argv[1]) / "compiler/storage_compact.go"
s = p.read_text()
old = """		return entry, ok
	}
	for p := table.compact; p != nil; p = p.next {"""
new = """		return entry, ok
	}
	return lookupCompactPair(table.compact, key)
}

// Keep compact scanning out of the ordinary map lookup's inline budget.
//go:noinline
func lookupCompactPair(head *compactSigilPair, key string) (sigilEntry, bool) {
	for p := head; p != nil; p = p.next {"""
if s.count(old) != 1:
    raise SystemExit("missing lookup anchor")
p.write_text(s.replace(old, new))
