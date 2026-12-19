from pathlib import Path
import subprocess
import sys

here=Path(__file__).resolve().parent
clean=Path(sys.argv[1]).resolve(strict=True)
overlay=Path(sys.argv[2]).resolve(strict=True)
subprocess.run([sys.executable,str(here.parent/"2026-12-19-loop-local-slots/overlay.py"),str(overlay)],check=True)
# Identical test harnesses. The clean tree does not receive any runtime overlay.
for name in ("dot_slots_execution_test.go", "dot_capacity_profile_test.go", "row_profile_test.go"):
    (clean/"compiler"/name).write_bytes((overlay/"compiler"/name).read_bytes())
(clean/"compiler"/"dot_clean_selector_test.go").write_text("package compiler\n\nvar dotSlotProbe bool\n")
for root in (clean,overlay):
    (root/"compiler"/"dot_slots_compare_test.go").write_bytes((here/"compare_test.go.txt").read_bytes())
