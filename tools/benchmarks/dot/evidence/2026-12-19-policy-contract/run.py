import argparse
import json
import math
from pathlib import Path
import random
from statistics import median
import sys
import time

sys.dont_write_bytecode = True
D = Path(__file__).resolve().parent
base = D.parent / "2026-12-19-capacity-policy"
sys.path.insert(0, str(base))
import run_capacity as h

MODES = ("sic-scaled", "go-scaled", "py-scaled")
LIMITS = (0, 1, 17, 511, 512)

def expected(raw, limit):
    # Validate the original JSON before considering the budget, just as the
    # contract says. To check an affordable prefix, reuse the independent
    # rational oracle on a shortened declaration, not the timed algorithm.
    try:
        data = h.parse(raw)
    except ValueError:
        return "invalid_json", ""
    if type(data) is not list or not data or type(data[0]) is not int or not 0 <= data[0] <= 512 or data[0] <= limit:
        return h.oracle(raw)
    prefix = json.dumps([limit, *data[1:limit + 1]], separators=(",", ":"))
    status, output = h.oracle(prefix)
    return ("row_work_budget", "") if status == "ok" else (status, output)

def python_lane(raw, limit):
    try:
        batch = h.parse(raw)
    except ValueError:
        return "invalid_json", ""
    if not h.ints(batch, 1):
        return "input_shape", ""
    count = batch[0]
    if not 0 <= count <= 512:
        return "batch_budget", ""
    committed = 0
    for i in range(1, count + 1):
        if i > limit:
            return "row_work_budget", ""
        if i >= len(batch) or not h.ints(batch[i], 3):
            return "input_shape", ""
        c, n, d = batch[i][:3]
        if not (0 <= c <= 512 and 0 <= n <= 6144 and 1 <= d <= 12):
            return "row_range", ""
        ask = n * (27720 // d)
        if c * 27720 - ask >= 41580 and committed + ask <= 8870400:
            committed += ask
    g = math.gcd(committed, 27720)
    return "ok", f"{committed//g}/{27720//g}\n"

def main():
    cli = argparse.ArgumentParser()
    cli.add_argument("probe")
    cli.add_argument("--blocks", type=int, default=15)
    cli.add_argument("--qualify-only", action="store_true")
    args = cli.parse_args()
    probe = str(Path(args.probe).resolve(strict=True))
    raws = h.corpus()
    h.require(len(raws) == 106, "expected original reviewed corpus")
    raws.update({
        "empty-at-zero": "[0]",
        "reserve-under": "[1,[3,19,12]]",
        "order-a": "[3,[512,180,1],[512,175,1],[512,100,1]]",
        "order-b": "[3,[512,175,1],[512,180,1],[512,100,1]]",
        "early-range": "[2,[7,1,0],[9,1,2]]",
        "missing-before-limit": "[3,[9,1,2]]",
    })
    template = (base / "scaled.sic.in").read_text()
    anchor = "    REPEAT WHILE i <= count:\n"
    h.require(template.count(anchor) == 1, "expected manuscript loop")
    template = template.replace(anchor, anchor + """        DISCERN i > @ROW_LIMIT@:
            RAISE OMEN "row_work_budget"
        CEASE DISCERN
""")
    def case(name, limit):
        raw = raws[name]
        return dict(Name=f"{name}-{limit}", Raw=raw, RowLimit=limit,
                    Source=template.replace("@ROW_LIMIT@", str(limit)).replace("@INPUT@", json.dumps(raw)))
    controls = {
        ("empty-at-zero", 0): ("ok", "0/1\n"),
        ("order-a", 512): ("ok", "280/1\n"),
        ("order-b", 512): ("ok", "275/1\n"),
        ("early-range", 0): ("row_work_budget", ""),
        ("early-range", 1): ("row_range", ""),
        ("missing-before-limit", 1): ("row_work_budget", ""),
        ("missing-before-limit", 17): ("input_shape", ""),
        ("reserve-exact", 1): ("ok", "3/2\n"),
        ("reserve-under", 1): ("ok", "0/1\n"),
        ("late-wide-denial", 511): ("row_work_budget", ""),
        ("late-wide-denial", 512): ("row_range", ""),
        ("decimal-token", 0): ("invalid_json", ""),
    }
    pairs = [(name, limit) for name in raws for limit in LIMITS]
    oracle = {key: expected(raws[key[0]], key[1]) for key in pairs}
    for k, v in controls.items():
        h.require(oracle[k] == v, (k, "independent oracle control", oracle[k], v))

    def check(key, mode, got):
        h.require(got == oracle[key], (key, mode, got, oracle[key]))

    cases = [case(*key) for key in pairs]
    for mode in MODES:
        if mode == "py-scaled":
            for name, limit in pairs:
                check((name, limit), mode, python_lane(raws[name], limit))
            continue
        results = h.go_call(probe, mode, cases)
        for key, result in zip(pairs, results):
            check(key, mode, (result["Status"], result["Output"]))
            if mode == "sic-scaled":
                diag = result["Diagnostic"]
                h.require(bool(diag) == (result["Status"] != "ok"), (key, mode, diag))
    print(f"PASS {len(pairs)} exact cases x {len(MODES)} lanes; {len(controls)} independent sentinel outcomes", flush=True)
    if args.qualify_only:
        return

    jobs = (("small", 512), ("large", 512), ("large", 17),
            ("large", 511), ("late-wide-denial", 512), ("late-wide-denial", 511))
    h.require(args.blocks > 0, "positive blocks required")
    raw_timing = []
    rng = random.Random(123881)
    for block in range(args.blocks):
        order = [(k, m) for k in jobs for m in MODES]
        rng.shuffle(order)
        for (name, limit), mode in order:
            if mode == "py-scaled":
                ns = []
                for i in range(9):
                    start = time.perf_counter_ns()
                    got = python_lane(raws[name], limit)
                    elapsed = time.perf_counter_ns() - start
                    check((name, limit), mode, got)
                    if i >= 2:
                        ns.append(elapsed)
            else:
                got = h.go_call(probe, mode, [case(name, limit)], 7)[0]
                check((name, limit), mode, (got["Status"], got["Output"]))
                ns = got.get("Ns")
            h.require(type(ns) is list and len(ns) == 7 and all(type(t) is int and t > 0 for t in ns),
                      (name, limit, mode, "invalid timing data"))
            raw_timing.extend((block, name, limit, mode, t) for t in ns)
    packed = dict(columns=["block", "case_index", "mode_index", "ns"],
                  cases=jobs, modes=MODES,
                  rows=[(b, jobs.index((n, l)), MODES.index(m), t) for b, n, l, m, t in raw_timing])
    Path("policy-raw.json").write_text(json.dumps(packed, separators=(",", ":")) + "\n")
    for name, limit in jobs:
        ns = {m: median(t for _, n, l, mode, t in raw_timing if (n,l,mode) == (name,limit,m)) for m in MODES}
        print(f"{name} limit={limit} status={oracle[name,limit][0]}: " +
              "; ".join(f"{m} {ns[m]/1e6:.3f} ms" for m in MODES))

if __name__ == "__main__":
    main()
