#!/usr/bin/env python3
# Apply after pinned R.3c.1a overlay. Original executor unchanged.
from pathlib import Path
import sys
p=Path(sys.argv[1])/'compiler'
def once(s,a,b):
    if s.count(a)!=1: raise SystemExit('exact overlay mismatch '+a)
    return s.replace(a,b)
f=p/'runic_preview_codec.go'
s=f.read_text()
s=once(s, 'r3c1Specialized bool', 'r3c2Conditional *r3c2Variant // independently checked finite domain\n\tr3c1Specialized bool')
f.write_text(s)
f=p/'canonical_bridge.go'
s=f.read_text()
s=once(s, 'if e.runicPreview.r3c1Specialized {', '''// The original invocation checks and parameter bindings already
			// completed. The private typed arguments are immutable and were
			// copied into this ordinary invocation frame. Select once, before
			// entering the executable WORK body, with no new logical events.
			if v := e.runicPreview.r3c2Conditional; v != nil && v.eligible(arguments) {
				result = v.plan.executeR3c1(e, frame)
			} else if e.runicPreview.r3c1Specialized {''')
f.write_text(s)
