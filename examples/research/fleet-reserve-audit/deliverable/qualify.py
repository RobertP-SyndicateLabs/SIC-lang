#!/usr/bin/env python3
"""Fixture-only local qualification; NOT a user-input transport adapter."""
import argparse
import collections
import hashlib
import json
import pathlib
import subprocess

HOME = pathlib.Path(__file__).resolve().parent
DATA = json.loads((HOME / "FIXTURES.json").read_text())
TEMPLATE = (HOME / "FleetReserveAudit.sic.in").read_text()
MAX = 10**12

def sha(b):
    return hashlib.sha256(b).hexdigest()

def render(obj, strict=True):
    # Sealed fixtures only. This routine is not intended for arbitrary user input.
    assert set(obj) == {"budget_cents","reserve_cents","request_cap_cents","row_allowance","requests"}
    if strict:
        assert all(set(row) == {"id","amount_cents","evidence_complete"} for row in obj["requests"])
    s = json.dumps(obj, separators=(",", ":"), ensure_ascii=True)
    literal = '"' + s.replace('\\','\\\\').replace('"','\\"') + '"'
    # Independently decode the one-line authored literal, using only the two
    # escape forms emitted above; no arbitrary code insertion.
    assert json.loads(json.loads(literal)) == obj
    source = TEMPLATE.replace("@AUTHORED_JSON_LITERAL@", literal).replace("@AUTHORED_ROW_COUNT@", str(len(obj["requests"])))
    assert "@AUTHORED" not in source
    return source

def oracle(obj):
    # Mathematical formulation: accepted spending is accumulated as a prefix
    # sum; each row's decision is the first true predicate in a fixed priority
    # table computed against the previous prefix. No SIC implementation calls.
    budget, reserve, cap, allowance = (obj[k] for k in ["budget_cents","reserve_cents","request_cap_cents","row_allowance"])
    rows = obj["requests"]
    if not (0 <= budget <= MAX and 0 <= reserve <= budget and 1 <= cap <= MAX and 0 <= allowance <= 128):
        return "policy_range", 0, "", None, None
    if not (0 <= len(rows) <= 128):
        return "row_count_range", 0, "", None, None
    spent = []
    counts = collections.Counter()
    audit = []
    for index,row in enumerate(rows):
        if index >= allowance:
            return "row_work_budget", index, "", None, None
        fields = [("id",int),("amount_cents",int),("evidence_complete",bool)]
        for field,typ in fields:
            if field not in row:
                return "missing_member", index+1, "", None, None
            if type(row[field]) is not typ:
                return "member_domain_mismatch", index+1, "", None, None
        i,a,e=(row[k] for k,_ in fields)
        if i != index+1:
            return "row_id", index+1, "", None, None
        if not 1 <= a <= MAX:
            return "row_range", index+1, "", None, None
        predicates = (not e, a>cap, sum(spent)+a+reserve>budget, True)
        reasons = ("DEFER_EVIDENCE","REFUSE_LIMIT","REFUSE_RESERVE","SIMULATED_ELIGIBLE")
        reason = reasons[predicates.index(True)]
        spent.append(a if reason==reasons[-1] else 0)
        counts[reason] += 1
        audit.append(dict(id=i,amount_cents=a,evidence_complete=e,reason=reason,remaining_cents=budget-sum(spent)))
    summary=dict(processed=len(rows),eligible=counts["SIMULATED_ELIGIBLE"],deferred=counts["DEFER_EVIDENCE"],limit_refused=counts["REFUSE_LIMIT"],reserve_refused=counts["REFUSE_RESERVE"],debit_cents=sum(spent),end_cents=budget-sum(spent))
    assert sum(counts.values())==len(rows)
    assert reserve<=summary["end_cents"]<=budget
    packet = ["FRA1|SIMULATED|" + "|".join(map(str,(budget,reserve,cap,allowance,len(rows))))]
    for r in audit:
        packet.append("ROW|{}|{}|{}|{}|{}".format(r["id"],r["amount_cents"],str(r["evidence_complete"]).upper(),r["reason"],r["remaining_cents"]))
    packet += ["SUMMARY|"+"|".join(map(str,summary.values())),"END"]
    output="\n".join(packet)+"\n"
    assert len(output.encode("ascii"))<=32768
    return "success",len(rows),output,audit,summary

def expected_refusal_span(source,obj,reason):
    lines=source.splitlines()
    if reason=="policy_range":
        b,r,c,a=[obj[k] for k in ["budget_cents","reserve_cents","request_cap_cents","row_allowance"]]
        n=(not 0<=b<=MAX,not 0<=r<=b,not 1<=c<=MAX,not 0<=a<=128).index(True)
        matches=[i for i,l in enumerate(lines,1) if 'RAISE OMEN "policy_range"' in l]
        line=matches[n]
        return line,lines[line-1].index("RAISE")+1
    if reason in ("missing_member","member_domain_mismatch"):
        for row in obj["requests"]:
            for field,typ in (("id",int),("amount_cents",int),("evidence_complete",bool)):
                if field not in row or type(row[field]) is not typ:
                    matches=[i for i,l in enumerate(lines,1) if f'EXTRACT "{field}" FROM row' in l]
                    assert len(matches)==1
                    line=matches[0]
                    return line,lines[line-1].index("EXTRACT")+1
        raise AssertionError("no expected extraction failure")
    matches=[i for i,l in enumerate(lines,1) if f'RAISE OMEN "{reason}"' in l]
    assert len(matches)==1
    return matches[0],lines[matches[0]-1].index("RAISE")+1

def run(binary,path):
    p=subprocess.run([str(binary),"run",path.name],cwd=path.parent,capture_output=True,timeout=30)
    return p.returncode,p.stdout.decode("utf8"),p.stderr.decode("utf8")

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("--binary",type=pathlib.Path,required=True)
    parser.add_argument("--out",type=pathlib.Path,required=True)
    args=parser.parse_args()
    binary=args.binary.resolve()
    out=args.out.resolve()
    out.mkdir(parents=True,exist_ok=True)
    gen=out/"generated";gen.mkdir(exist_ok=True)
    records=[]
    for c in DATA["cases"]+DATA["native_extraction_cases"]:
        name=c["id"];obj=c["input"];exp=c["expected"]
        source=render(obj,not name.startswith("native-"))
        path=gen/(name+".sic");path.write_text(source,encoding="ascii")
        reason,attempted,packet,rows,summary=oracle(obj)
        if exp["outcome"]=="success":
            assert reason=="success" and packet==exp["stdout"] and rows==exp["rows"] and summary==exp["summary"], name
            expected=(0,packet,"")
        else:
            category=exp["category"].split("/")[-1]
            assert reason==category and attempted==exp.get("logical_app_rows_attempted",exp.get("attempted")), name
            l,col=expected_refusal_span(source,obj,reason)
            expected=(1,"",f"[SIC] runtime error: {path.name}:{l}:{col}: C1-R008: OMEN: {reason}\n")
        actual=run(binary,path)
        assert actual==expected,(name,expected,actual)
        records.append(dict(id=name,source_sha256=sha(path.read_bytes()),expected=list(expected),actual=list(actual),attempted=attempted))
        print("PASS", name, reason, "rows",attempted, "packet_bytes",len(packet))
    # Separately instrument a disposable manuscript, not the shipped template.
    # An explicit marker immediately after the application row debit proves
    # which rows were actually attempted even when the next validation fails.
    # This witness changes output/engine costs and is not a publication claim.
    attempt_records=[]
    for record in records:
        original=gen/(record["id"]+".sic")
        source=original.read_text()
        debit="        rowsLeft BECOMES rowsLeft - 1"
        assert source.count(debit)==1
        source=source.replace(debit,debit+'\n        SAY: "APP_ROW_ATTEMPT"')
        path=gen/("attempt-"+record["id"]+".sic")
        path.write_text(source,encoding="ascii")
        actual=run(binary,path)
        status,packet,diagnostic=record["expected"]
        assert actual[0]==status and actual[1]=="APP_ROW_ATTEMPT\n"*record["attempted"]+packet, (record["id"],actual)
        if status==0:
            assert actual[2]==""
        else:
            assert actual[2].split(": C1-R008: ")[-1]==diagnostic.split(": C1-R008: ")[-1]
        attempt_records.append(dict(id=record["id"],expected_attempts=record["attempted"],observed_attempts=actual[1].count("APP_ROW_ATTEMPT\n"),source_sha256=sha(path.read_bytes()),actual=list(actual)))
    (out/"attempt-records.json").write_text(json.dumps(attempt_records,indent=2)+"\n")
    print("APP_ROW_ATTEMPT_WITNESSES",len(attempt_records))
    source=(gen/"normal.sic").read_text()
    normal_line=next(x for x in source.splitlines() if "SIGIL input AS CODEX BE MANIFEST" in x)
    invalid_json_line='    SIGIL input AS CODEX BE MANIFEST "{" AS JSON TO YIELD CODEX'
    malformed=[
        ("malformed-json",source.replace(normal_line,invalid_json_line),"C1-R008: OMEN: invalid_json"),
        ("malformed-source",source.replace("CEASE WORK.","CEASE.",1),"C1-P"),
    ]
    malformed_records=[]
    for label,src,diagnostic in malformed:
        path=gen/(label+".sic");path.write_text(src,encoding="ascii")
        actual=run(binary,path)
        assert actual[0]==1 and actual[1]=="" and diagnostic in actual[2], (label,actual)
        malformed_records.append(dict(id=label,source_sha256=sha(path.read_bytes()),actual=list(actual)))
        print("MALFORMED_REFUSED",label)
    (out/"malformed-records.json").write_text(json.dumps(malformed_records,indent=2)+"\n")
    # Verify shipped demo bytes exactly match qualifying authored fixtures.
    for name,filename in [("normal","FleetReserveAudit.sic"),("reserve-equality","FleetReserveAuditBoundary.sic"),("late-invalid-zero-amount","FleetReserveAuditLateInvalid.sic")]:
        assert (HOME/filename).read_bytes()==(gen/(name+".sic")).read_bytes()
    (out/"cli-records.json").write_text(json.dumps(records,indent=2)+"\n")
    normal=(gen/"normal.sic").read_text()
    mutations=[
        ("ignore-evidence","normal","DISCERN NOT evidenceComplete:","DISCERN FALSE:"),
        ("ignore-cap","cap-above","DISCERN amount IS GREATER THAN cap:","DISCERN FALSE:"),
        ("reserve-equality-refused","reserve-equality","remaining - amount IS LESS THAN reserve","remaining - amount IS AT MOST reserve"),
        ("ignore-reserve","one-cent-below-reserve","DISCERN remaining - amount IS LESS THAN reserve:","DISCERN FALSE:"),
        ("double-debit","cap-equality","remaining BECOMES remaining - amount","remaining BECOMES remaining - amount - amount"),
        ("premature-publication","late-invalid-zero-amount","processed BECOMES processed + 1","SAY: packet\n        processed BECOMES processed + 1"),
    ]
    negatives=[]
    def challenge(label,fixture,source):
        path=gen/(label+".sic")
        path.write_text(source,encoding="ascii")
        actual=run(binary,path)
        baseline=next(x["expected"] for x in records if x["id"]==fixture)
        # Normalize filename difference when assessing semantic divergence.
        normalized=[actual[0],actual[1],actual[2].replace(path.name,fixture+".sic")]
        assert normalized!=baseline,(label,actual)
        # A runtime failure or successful wrong packet is required, not a parse
        # error caused by a malformed sabotage specimen.
        assert actual[0]==0 or "C1-R008: OMEN:" in actual[2],(label,actual)
        negatives.append(dict(id=label,fixture=fixture,source_sha256=sha(path.read_bytes()),actual=list(actual),baseline=baseline))
        print("NEGATIVE_CAUGHT",label)
    for label,fixture,old,new in mutations:
        source=(gen/(fixture+".sic")).read_text()
        assert source.count(old)==1
        challenge(label,fixture,source.replace(old,new))
    source=(gen/"late-invalid-before-budget.sic").read_text()
    gate='''        DISCERN rowsLeft EQUALS 0:
            RAISE OMEN "row_work_budget"
        CEASE DISCERN
'''
    assert source.count(gate)==1
    source=source.replace(gate,"").replace("        SUMMON WORK ClassifyRequest",gate+"\n        SUMMON WORK ClassifyRequest")
    challenge("validation-before-budget","late-invalid-before-budget",source)
    for fixture in ("ordered-conflict","ordered-conflict-reversed"):
        source=(gen/(fixture+".sic")).read_text()
        source=source.replace("EXTRACT processed FROM requests","EXTRACT (rowCount - processed - 1) FROM requests").replace("id DOES NOT EQUAL processed + 1","id DOES NOT EQUAL rowCount - processed")
        challenge("reverse-order-"+fixture,fixture,source)
    (out/"negative-records.json").write_text(json.dumps(negatives,indent=2)+"\n")
    print("QUALIFIED",len(records),"fixtures;",len(negatives),"deliberate mutations caught;",DATA["unrun_transport_case_count"],"E.1b transport cases not run")
if __name__=="__main__":
    main()
