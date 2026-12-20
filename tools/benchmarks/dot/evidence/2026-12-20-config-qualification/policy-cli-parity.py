"""Compare the actual CLI against the independently calculated policy fixtures."""
import json
import os
from pathlib import Path
import subprocess
import sys

baseline, overlay, candidate, fixtures, out = map(Path, sys.argv[1:])
modes = {
    "maintained-control": (baseline, {}),
    "hardened-overlay": (overlay, {
        "SIC_DOT_GUARD_PLAN": "plan",
        "SIC_DOT_PRIVATE_READS": "1",
        "SIC_DOT_EXPR_MASK": "1",
    }),
    "maintained-candidate": (candidate, {}),
}
clean = {k: v for k, v in os.environ.items() if not k.startswith("SIC_DOT_")}
specimens = json.loads(fixtures.read_text())
if [f["Limit"] for f in specimens] != [0, 17, 128, 256, 511, 512]:
    raise RuntimeError("wrong fixture inventory")
out.mkdir()
for f in specimens:
    file = out / f'{f["Limit"]}.sic'
    file.write_text(f["Source"])
    reference = None
    for label, (binary, settings) in modes.items():
        result = subprocess.run([str(binary), "run", str(file)],
                                stdin=subprocess.DEVNULL, capture_output=True,
                                env=clean | settings, timeout=30)
        actual = (result.returncode, result.stdout, result.stderr)
        ok = f["Status"] == "ok"
        expected_prefix = result.stdout == f["Output"].encode()
        accepted = (result.returncode == 0 and not result.stderr) if ok else (
            result.returncode == 1 and b"C1-R008" in result.stderr
            and f["Status"].encode() in result.stderr)
        if not (expected_prefix and accepted):
            raise RuntimeError((label, f["Limit"], actual))
        if reference is not None and reference != actual:
            raise RuntimeError((label, f["Limit"], reference, actual))
        reference = actual
print("CLI exact status/stdout/stderr parity: 6 oracle-backed fixtures x 3 lanes")
