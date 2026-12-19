from collections import Counter
import json
from pathlib import Path
import statistics
import sys

CASES = ("balanced-serial", "balanced-parallel", "ledger-heavy", "matrix-heavy")
MODES = ("reserved", "prefix", "ledger-only", "shape")
PICKS = (("prefix","reserved"), ("ledger-only","reserved"), ("shape","reserved"), ("shape","prefix"), ("shape","ledger-only"))
def main(paths):
    combined = []
    for s, filename in enumerate(paths,1):
        runs = Path(filename).read_text().splitlines()
        data = json.loads(next(x[6:] for x in runs if x.startswith("TIMED=")))
        assert len(data)==len(CASES)*len(MODES)*16*3
        grid=Counter((r["case"],r["mode"],r["block"]) for r in data)
        assert all(grid[c,m,b]==3 for c in CASES for m in MODES for b in range(16))
        assert all(r["ns"]>0 for r in data)
        combined += [dict(row, session=s) for row in data]
    fields=("session","case","mode","block","ns")
    raw={"columns": fields, "rows":[[r[k] for k in fields] for r in combined]}
    Path("mixed-raw.json").write_text(json.dumps(raw,separators=(",",":"))+"\n")
    for c in CASES:
        rows = [r for r in combined if r["case"]==c]
        def median(m,s=None,b=None):
            return statistics.median(r["ns"] for r in rows if r["mode"]==m and
                                     (s is None or r["session"]==s) and (b is None or r["block"]==b))
        print(c)
        print("  " + "; ".join(f"{m} {median(m)/1e6:.3f} ms" for m in MODES))
        for m, base in PICKS:
            by_session = [[100*(median(m,s,b)/median(base,s,b)-1) for b in range(16)]
                          for s in range(1,len(paths)+1)]
            all_d = [d for a in by_session for d in a]
            totals = f"{statistics.median(all_d):+.2f}% ({sum(d<0 for d in all_d)}/{len(all_d)} wins)"
            sessions = "; ".join(f"{statistics.median(a):+.2f}% {sum(d<0 for d in a)}/16" for a in by_session)
            print(f"  {m} vs {base}: {totals}; sessions {sessions}")
if __name__=="__main__":
    main(sys.argv[1:])
