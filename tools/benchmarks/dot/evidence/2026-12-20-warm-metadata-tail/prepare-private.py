"""Scratch-only existence lookup for the already isolated marker-free table."""
import sys
from pathlib import Path

p = Path(sys.argv[1])/"compiler/canonical_control_admission.go"
s = p.read_text()
old = """		for current := frame; current != nil; current = current.parent {
			_, exists, protected := readSigilBinding("""
new = """		for current := frame; current != nil; current = current.parent {
			table := current.sigils
			// The validated synchronous iteration owns this marker-free
			// table. Existence alone suffices; no typed payload is needed.
			// A local miss still searches the parent, and any marker or
			// other storage form restores the existing guarded read.
			if table != nil && table.privateIteration && table.markerFree && table.compact == nil {
				if _, exists := table.entries[expression.Value]; exists {
					return false
				}
				continue
			}
			_, exists, protected := readSigilBinding("""
if s.count(old)!=1:
    raise RuntimeError("expected unique protection lookup")
p.write_text(s.replace(old,new))
