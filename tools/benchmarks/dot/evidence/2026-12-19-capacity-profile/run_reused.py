"""Compatibility entry point for the row-reuse capacity benchmark."""
from pathlib import Path
from runpy import run_path

# Keep one validator and oracle for both public reproduction commands.
main = Path(__file__).resolve().parent.parent / "2026-12-19-capacity-policy" / "run_capacity.py"
run_path(str(main), run_name="__main__")
