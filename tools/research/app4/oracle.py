#!/usr/bin/env python3
"""Independent APP.4 output oracle. Does not execute SIC or supply decisions."""
import datetime as dt
import json
import re
import sys

def require(cond, message):
    if not cond:
        raise AssertionError(message)

def integer(n):
    return type(n) is int

def epoch_ns(value):
    """Strict RFC3339Nano (UTC or numeric timezone), exact nanoseconds."""
    require(type(value) is str, "timestamp type")
    m = re.fullmatch(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?(Z|[+-]\d\d:\d\d)",value)
    require(m is not None, "timestamp format")
    base, subsec, zone = m.groups()
    timestamp = dt.datetime.fromisoformat(base + ("+00:00" if zone == "Z" else zone))
    epoch = dt.datetime(1970,1,1,tzinfo=dt.timezone.utc)
    delta = timestamp - epoch
    return (delta.days*86400+delta.seconds)*10**9+int((subsec or "").ljust(9,"0"))

def rec(available, threshold):
    require(integer(available) and 0 <= available, "measured value")
    return "RECOMMEND START (SIMULATED)" if available > threshold else "RECOMMEND DEFER (SIMULATED)"

def check(records, *, cycles, threshold, wait_seconds=0, expected_values=None, completed=True):
    """Validate normalized historical ledger. No claim that actions remain fresh later."""
    require(isinstance(records,list),"record list")
    require(type(cycles) is int and cycles >= 0,"cycles")
    require(type(threshold) is int,"threshold")
    count = len(records)
    wanted = 1 + 2*cycles + (1 if completed else 0)
    require(count == wanted, f"expected {wanted} events, got {count}")
    expected_values = list(expected_values) if expected_values is not None else None
    if expected_values is not None:
        require(len(expected_values)==cycles+1,"expected values count")
    last_ns = None
    measurements = []
    deadlines = {}
    generation_previous = None
    for i,r in enumerate(records):
        require(type(r) is dict and set(r)=={"generation","text","accepted","deadline"},f"record shape {i}")
        g = r["generation"]; t = r["text"]
        require(integer(g) and g>=0 and type(t) is str,f"record domain {i}")
        timestamp = epoch_ns(r["accepted"])
        require(last_ns is None or last_ns<=timestamp,f"event chronology {i}")
        if i == 0 or (i < 1 + 2*cycles and i%2==1):
            sample_index=0 if i==0 else (i+1)//2
            prefix="initial available KiB: " if i==0 else "available KiB: "
            require(t.startswith(prefix),f"reading prefix {i}")
            match=re.fullmatch(r"(?:0|[1-9][0-9]*)",t[len(prefix):])
            require(match is not None,f"integer reading {i}")
            number=int(match[0])
            if expected_values is not None:
                require(number==expected_values[sample_index],f"fixture sample mismatch {sample_index}")
            measurements.append(number)
            require(g==1 if generation_previous is None else g==generation_previous+1,"new generation")
            require(last_ns is None or timestamp-last_ns >= int(wait_seconds*1e9)-1_000_000, "elapsed wait too short")
            if generation_previous is not None:
                if wait_seconds == 6:
                    require(timestamp > deadlines[generation_previous], "six-second case did not cross previous expiry")
                elif wait_seconds == 1:
                    require(timestamp < deadlines[generation_previous], "one-second case did not renew while prior sample fresh")
            generation_previous=g
            deadline=epoch_ns(r["deadline"])
            require(0<=deadline-timestamp<=5_000_000_000,"stale or invalid authority")
            deadlines[g]=deadline
        elif i < 1 + 2*cycles:
            require(g==generation_previous,f"decision generation mismatch {i}")
            require(t==rec(measurements[-1],threshold),f"wrong decision {i}")
            require(epoch_ns(r["deadline"])==deadlines[g] and timestamp<=deadlines[g],"decision stale or deadline changed")
        else:
            require(completed and t=="MONITOR COMPLETE","false completion")
            # Independent completion message has no observation authority. A
            # zero timestamp may be encoded by the candidate for no deadline.
            require(r["deadline"] is None and g==generation_previous,"completion unexpectedly inherits authority or changes generation")
        last_ns=timestamp
    return measurements

def strict_load(file):
    def pairs(p):
        result={}
        for k,v in p:
            require(k not in result,f"duplicate JSON key {k}")
            result[k]=v
        return result
    return json.load(file,object_pairs_hook=pairs,parse_constant=lambda x:(_ for _ in ()).throw(ValueError(x)))

def main():
    with open(sys.argv[1]) as file:
        rows=strict_load(file)
    total=0
    for row in rows:
        source=row["case"]
        result=check(row["records"],cycles=row["cycles"],threshold=row["threshold"],wait_seconds=row["wait_seconds"],expected_values=row.get("expected_values"),completed=row["completed"])
        total+=len(result)
        if "steps" in row:
            # Canonical costs independently derived from source:
            # MAIN1 + threshold2 + counter2 + acquisition2 + display5 + loop1;
            # each iteration guard4 + wait2 + invocation/arg/work/OBSERVE5 +
            # display5 + condition4 + branch SAY2 + mutation4;
            # final false guard4 + completion SAY2.
            expected=19+26*row["cycles"]
            require(row["completed"] and row["steps"]==expected,f"wrong charges in {source}")
        print(f"APP4_ORACLE_CASE {source} measurements={len(result)} events={len(row['records'])}")
    print(f"APP4_ORACLE_PASS cases={len(rows)} measurements={total}")

if __name__=="__main__":
    main()
