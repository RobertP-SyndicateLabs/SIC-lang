#!/usr/bin/env python3
"""Produce bounded variants of the exact APP.4 manuscript."""
from pathlib import Path
import sys

def variant(src, cycles=3, wait="6 SECONDS", threshold=300000):
    edits = {
        "SIGIL threshold BE 300000": f"SIGIL threshold BE {threshold}",
        "completed IS LESS THAN 3": f"completed IS LESS THAN {cycles}",
        "AWAIT 6 SECONDS": f"AWAIT {wait}",
    }
    for old, new in edits.items():
        if src.count(old) != 1:
            raise ValueError(f"expected exactly one {old!r}")
        src = src.replace(old,new,1)
    return src

def main():
    src = Path(__file__).with_name("monitor.sic").read_text()
    out = Path(sys.argv[1]); out.mkdir(parents=True, exist_ok=True)
    specs = {
        "monitor": src,
        "fast": variant(src, wait="1 SECONDS", threshold=10**30),
        "zero": variant(src, cycles=0, wait="0 MILLISECONDS"),
        "cancel": variant(src, cycles=3, wait="6 SECONDS"),
        "stable": variant(src, cycles=70, wait="0 MILLISECONDS"),
        "simulated": variant(src, wait="0 MILLISECONDS"),
        "ordinary": src.replace("            RENEWING OBSERVATIONS\n","",1),
        "retired-ref": src.replace('SAY: "MONITOR COMPLETE"', "SAY: initial",1),
        "dependent-duration": src.replace("AWAIT 6 SECONDS","AWAIT initial SECONDS",1),
        "unbalanced": src.replace('SAY: "RECOMMEND DEFER (SIMULATED)"','SAY: "RECOMMEND DEFER (SIMULATED)"\n        SAY: "EXTRA"',1),
        "zero-divisor": src.replace("DISCERN available > threshold:","DISCERN 10 / available > threshold:",1),
        "non-acquisition":src.replace('SIGIL available BE OBSERVE "memory.available"',"SIGIL available BE 300001",1),
    }
    for name, body in specs.items():
        (out / f"{name}.sic").write_text(body)
    print("APP4_SPECIMENS", len(specs))
if __name__=="__main__":
    main()
