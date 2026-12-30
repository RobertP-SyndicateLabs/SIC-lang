#!/usr/bin/env python3
"""Format adapter only: faithfully project the original numeric facts to JSONL.
No classification, aggregation, record filtering, or duplicate removal.
"""
import csv, json, sys
from decimal import Decimal
def scale(s):
    d=Decimal(s)*1000
    if not d.is_finite() or d != d.to_integral_value():
        raise ValueError("projection requires exact milli-units")
    return int(d)
with open(sys.argv[1], encoding="utf-8", newline="") as f:
    for r in csv.DictReader(f):
        print(json.dumps({"eq:"+r["id"]: {"mag_milli":scale(r["mag"]), "depth_m":scale(r["depth"])}}, separators=(",",":"), ensure_ascii=False))
