import collections, json, pathlib, sys
for p in sorted(pathlib.Path(sys.argv[1]).glob("cov3b-*.jsonl")):
    count = 0
    ends = collections.Counter()
    events = collections.Counter()
    for l in p.open():
        r = json.loads(l)
        count += 1
        if "actual" in r:
            assert r["actual"] == r["expected"], r["label"]
            a = r["actual"]
            if a["returned"]:
                category = "success"
                assert not a["code"] and not a["cause"]
            elif a["code"] == "C1-R001":
                assert a["cause"] == "execution step limit exceeded"
                category = "budget"
            elif a["code"] == "C1-R018":
                category = "source_cancel"
            elif a["code"] == "C1-R010":
                category = "zero_divisor"
            elif a["cause"] == "context canceled" and not a["code"]:
                category = "host_cancel"
            else:
                raise AssertionError(a)
            ends[category] += 1
            if "oracle" in r:
                assert (a["value"] if a["returned"] else None) == r["oracle"], r["label"]
        else:
            events.update(e.split("|", 1)[0] for e in (r["trace"] or []))
    print(p.name, count, dict(sorted(ends.items())), dict(sorted(events.items())), sum(events.values()))
