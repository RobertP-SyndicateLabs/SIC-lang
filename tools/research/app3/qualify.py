#!/usr/bin/env python3
"""Independent acceptance oracle + direct CLI controls. No output used as reference."""
import csv, json, pathlib, random, signal, subprocess, sys, time, tempfile
from fractions import Fraction
from collections import Counter

binary=pathlib.Path(sys.argv[1]).resolve()
repo=pathlib.Path(sys.argv[2]).resolve()
data=pathlib.Path(sys.argv[3]).resolve()
source="examples/seismic_catalog_audit.sic"
rows=[json.loads(s) for s in (data/"catalog.jsonl").read_text().splitlines()]
def output_from_pairs(pairs):
    pairs=list(pairs)
    n=len(pairs)
    c=Counter(("lo" if m<5000 else "mid" if m<6000 else "high") for m,d in pairs)
    z=Counter(("shallow" if d<70000 else "intermediate" if d<300000 else "deep") for m,d in pairs)
    # Key order is the source application's documented stable wire order.
    return json.dumps({"events":n,"mag_4_5_to_5":c["lo"],"mag_5_to_6":c["mid"],"mag_6_plus":c["high"],
        "shallow_lt_70km":z["shallow"],"intermediate_70_to_300km":z["intermediate"],"deep_ge_300km":z["deep"],
        "max_magnitude_milli":max(m for m,d in pairs),"depth_sum_m":sum(d for m,d in pairs)},separators=(",",":"))+"\n"
def wire(values):
    return "".join(json.dumps(r,separators=(",",":"),ensure_ascii=False)+"\n" for r in values)
def expected(values):
    return output_from_pairs((v["mag_milli"],v["depth_m"]) for row in values for v in row.values())
def case(label,args,stdin=None,status=0,stdout="",reason=""):
    p=subprocess.run([str(binary),*args],input=stdin,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,cwd=repo,timeout=30)
    assert p.returncode==status,(label,p.returncode,p.stdout,p.stderr)
    assert p.stdout==stdout,(label,p.stdout,stdout,p.stderr)
    if reason: assert reason in p.stderr,(label,p.stderr,reason)
    else: assert p.stderr=="",(label,p.stderr)
    print(json.dumps({"label":label,"status":p.returncode,"stdout":p.stdout,"expected_reason":reason},sort_keys=True))
# Independently compare each normalized row with CSV using rational conversion;
# adapter uses Decimal rather than Fraction. No filtering, reorder or dedup.
with (data/"catalog.csv").open(encoding="utf-8",newline="") as f: raw=list(csv.DictReader(f))
assert len(raw)==len(rows)==178
pairs=[]
for r,n in zip(raw,rows):
    m,d=1000*Fraction(r["mag"]),1000*Fraction(r["depth"])
    assert m.denominator==d.denominator==1
    assert n=={"eq:"+r["id"]:{"mag_milli":m.numerator,"depth_m":d.numerator}}
    pairs.append((m.numerator,d.numerator))
assert len({r["id"] for r in raw})==178
want=output_from_pairs(pairs)
print(json.dumps({"label":"independent-csv-oracle","rows":len(raw),"expected":json.loads(want)},sort_keys=True))
case("native-file",["stream",source,str(data/"catalog.jsonl")],stdout=want)
case("native-stdin",["stream",source],wire(rows),stdout=want)
case("reversed-order",["stream",source],wire(reversed(rows)),stdout=want)
case("default-main",["run",source],stdout="")
def row(k,m=4500,d=0):return {"eq:"+k:{"mag_milli":m,"depth_m":d}}
boundary=[row("a",4500,0),row("b",4999,69999),row("c",5000,70000),row("d",5999,299999),row("e",6000,300000),row("f",10000,1000000)]
case("exact-app-boundaries",["stream",source],wire(boundary),stdout=expected(boundary))
r=random.Random(9906)
for i in range(24):
    selected=[row(f"{i}-{j}",r.randint(4500,10000),r.randint(0,1000000)) for j in range(1+i*8)]
    case("generated-"+str(i),["stream",source],wire(selected),stdout=expected(selected))
cap=[row(str(i),4500+(i%5501),i*5000) for i in range(200)]
case("capacity-200",["stream",source],wire(cap),stdout=expected(cap))
for label,payload,reason in [
    ("capacity-201",wire(cap+[row("extra")]),"catalog_capacity"),
    ("empty","", "empty_or_inconsistent_catalog"),
    ("empty-row","{}\n","expected_one_event"),
    ("extra-row-member",wire([dict(row("a"),**row("b"))]),"expected_one_event"),
    ("invalid-key",wire([{"records":{"mag_milli":4500,"depth_m":0}}]),"invalid_event_key"),
    ("empty-id",wire([row("")]),"invalid_event_key"),
    ("overlong-id",wire([row("x"*62)]),"invalid_event_key"),
    ("duplicate",wire([rows[0],rows[0]]),"duplicate_event"),
    ("late-duplicate",wire(rows+[rows[0]]),"duplicate_event"),
    ("unknown-member",wire([{"eq:a":{"mag_milli":4500,"other":0}}]),"missing_member"),
    ("extra-event-member",wire([{"eq:a":{"mag_milli":4500,"depth_m":0,"unknown":0}}]),"unexpected_event_fields"),
    ("missing-event-member",wire([{"eq:a":{"depth_m":0}}]),"unexpected_event_fields"),
    ("wrong-record-domain",wire([{"eq:a":7}]),"member_domain_mismatch"),
    ("typed-bool",wire([{"eq:a":{"mag_milli":True,"depth_m":0}}]),"member_domain_mismatch"),
    ("typed-text",wire([{"eq:a":{"mag_milli":"4500","depth_m":0}}]),"member_domain_mismatch"),
    ("bad-magnitude-low",wire([row("a",4499,0)]),"outside_catalog_profile"),
    ("bad-magnitude-high",wire([row("a",10001,0)]),"outside_catalog_profile"),
    ("bad-depth-low",wire([row("a",4500,-1)]),"outside_catalog_profile"),
    ("bad-depth-high",wire([row("a",4500,1000001)]),"outside_catalog_profile"),
    ("expanded-integer",wire([row("a",4500,10**100)]),"outside_catalog_profile"),
    ("late-invalid",wire(rows)+wire([row("wrong",0,0)]),"outside_catalog_profile"),
    ("typed-float",'{"eq:a":{"mag_milli":4500.0,"depth_m":0}}\n',"invalid or out-of-domain"),
    ("duplicate-decoded-key",'{"eq:a":{"mag_milli":4500,"mag_milli":4500,"depth_m":0}}\n',"invalid or out-of-domain"),
    ("truncated",wire(rows[:-1])+wire([rows[-1]]).rstrip("\n"),"missing LF"),
]:
    case(label,["stream",source],payload,status=1,reason=reason)
# Actual process signals after known input and before EOF. The child must
# still be alive and blocked; no successful output is possible without EOF.
for label,n,signal_value in [("blocked-sigint-initial",0,signal.SIGINT),("blocked-sigterm-after-rows",10,signal.SIGTERM),("blocked-sigint-before-eof",178,signal.SIGINT)]:
    p=subprocess.Popen([str(binary),"stream",source],cwd=repo,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
    if n: p.stdin.write(wire(rows[:n]));p.stdin.flush()
    time.sleep(.14)
    assert p.poll() is None,label
    p.send_signal(signal_value)
    # communicate would close stdin before the process exits; preserve EOF hold.
    p.wait(timeout=10)
    out,err=p.stdout.read(),p.stderr.read();p.stdin.close()
    assert p.returncode==130 and not out,(label,p.returncode,out,err)
    print(json.dumps({"label":label,"supplied":n,"status":130,"stdout":""},sort_keys=True))
# Existing Runic routes explicitly exclude new collection expressions.
with tempfile.TemporaryDirectory() as td:
    specimen=pathlib.Path(td)/"collection.sic"
    specimen.write_text('LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Probe.\nMODE CHANT.\nPROFILE CIVIL.\nWORK Probe MUST YIELD INTEGER:\nSIGIL c BE MANIFEST "{}" AS JSON TO YIELD CODEX\nBESTOW COUNT c\nCEASE WORK.\nWORK MAIN:\nSUMMON WORK Probe TO YIELD SIGIL result\nSAY: result\nCEASE WORK.\n')
    case("ordinary-collection-works",["run",str(specimen)],stdout="0\n")
    for route in ("runic","runic-nested"):
        case(route+"-collection-excluded",[route,str(specimen),"Probe"],status=1,reason="unsupported")
print("APP3_NATIVE_CATALOG_PASS")
