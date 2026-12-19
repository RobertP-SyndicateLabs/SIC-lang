import json
import sys
from fractions import Fraction

class Refused(Exception):
    pass

def item(values, index, kind):
    if type(values) is not list or index >= len(values) or type(values[index]) is not kind:
        raise Refused("input_shape")
    return values[index]

def eligible_release(capacity, numerator, denominator):
    if not (0 <= capacity <= 512 and 0 <= numerator <= 6144 and 1 <= denominator <= 12):
        raise Refused("row_range")
    requested = Fraction(numerator, denominator)
    if Fraction(capacity) - requested < Fraction(3, 2):
        return Fraction(0)
    return requested

def release(batch):
    count = item(batch, 0, int)
    if not 0 <= count <= 512:
        raise Refused("batch_budget")
    quota, committed = Fraction(320), Fraction(0)
    for i in range(1, count + 1):
        row = item(batch, i, list)
        offered = eligible_release(item(row, 0, int), item(row, 1, int), item(row, 2, int))
        next_total = committed + offered
        if next_total <= quota:
            committed = next_total
    return committed

if __name__ == "__main__":
    try:
        with open(sys.argv[1], encoding="utf-8") as f:
            total = release(json.load(f))
    except (Refused, json.JSONDecodeError) as e:
        print(e if isinstance(e, Refused) else "invalid_json", file=sys.stderr)
        raise SystemExit(1)
    print(f"{total.numerator}/{total.denominator}")
