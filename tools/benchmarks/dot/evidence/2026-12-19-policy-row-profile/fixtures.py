from pathlib import Path
import importlib.util
import json
import sys

sys.dont_write_bytecode = True
here = Path(__file__).resolve().parent
base = here.parent / "2026-12-19-policy-contract"
spec = importlib.util.spec_from_file_location("policy_contract", base / "run.py")
p = importlib.util.module_from_spec(spec)
spec.loader.exec_module(p)
raw = p.h.corpus()["large"]
template = (base.parent / "2026-12-19-capacity-policy/scaled.sic.in").read_text()
anchor = "    REPEAT WHILE i <= count:\n"
p.h.require(template.count(anchor) == 1, "expected manuscript loop")
template = template.replace(anchor, anchor + """        DISCERN i > @ROW_LIMIT@:
            RAISE OMEN "row_work_budget"
        CEASE DISCERN
""")
out = []
for n in (0, 17, 128, 256, 511, 512):
    status, output = p.expected(raw, n)
    out.append(dict(Limit=n, Source=template.replace("@ROW_LIMIT@", str(n)).replace("@INPUT@", json.dumps(raw)),
                    Status=status, Output=output))
p.h.require(all(r["Status"] == "row_work_budget" for r in out[:-1]) and
            out[-1]["Status"] == "ok" and bool(out[-1]["Output"]), "unexpected oracle data")
Path(sys.argv[1]).write_text(json.dumps(out, indent=1) + "\n")
