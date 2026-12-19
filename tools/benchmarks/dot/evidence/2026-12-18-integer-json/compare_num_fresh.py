from pathlib import Path
import argparse,json,math,random,statistics as stats,subprocess,sys,time

P=argparse.ArgumentParser()
P.add_argument("--sic",default="./sic")
P.add_argument("--go",default="./policy-go")
P.add_argument("--rounds",type=int,default=31)
P.add_argument("--qualify-only",action="store_true")
a=P.parse_args()
sic_binary=str(Path(a.sic).resolve(strict=True))
go_binary=str(Path(a.go).resolve(strict=True))
files=Path("fixtures"); files.mkdir(exist_ok=True)
template=Path("policy.sic.in").read_text()
r=random.Random(602617)
unit=27720  # divisible by 1 through 12; independent of fraction implementations

def corpus(n):
    return [n]+[[r.randrange(2,30),r.randrange(0,51),r.randrange(1,13)] for _ in range(n)]

def oracle(batch):
    if type(batch) is not list or not batch or type(batch[0]) is not int:
        return (1,"input_shape")
    count=batch[0]
    if not 0<=count<=512:
        return (1,"batch_budget")
    total=0
    for i in range(1,count+1):
        if len(batch)<=i or type(batch[i]) is not list or len(batch[i])<3 or any(type(x) is not int for x in batch[i][:3]):
            return (1,"input_shape")
        cap,num,den=batch[i][:3]
        if not(0<=cap<=512 and 0<=num<=6144 and 1<=den<=12):
            return (1,"row_range")
        ask = num*(unit//den)
        if cap*unit-ask >= 3*unit//2 and total+ask<=320*unit:
            total+=ask
    g=math.gcd(total,unit)
    return (0,f"{total//g}/{unit//g}\n")

fixtures={
    "empty":[0],
    "small":corpus(8),
    "medium":corpus(128),
    "large":corpus(512),
    "reserve-edge":[2,[3,3,2],[3,8,5]],
    "quota-order":[3,[512,319,1],[5,3,2],[5,1,1]],
    "ordinary-denial":[2,[2,4,1],[4,1,1]],
    "prefix":[1,[4,1,2],[0,0,0]],
    "missing-row-late":[2,[8,3,2]],
    "bad-type-late":[2,[8,3,2],[7,"not an integer",2]],
    "bad-row-late":[2,[8,3,2],None],
    "bad-count":[True],
    "negative-count":[-1],
    "over-cap":[513],
    "bad-range-late":[2,[8,3,2],[7,1,0]],
    "bad-capacity":[1,[513,1,11]],
    "bad-request":[1,[20,6145,12]],
    "bad-denominator":[1,[20,1,13]],
}
for i in range(16):
    fixtures[f"sample-{i:02d}"]=corpus(r.randrange(2,65))
expect={n:oracle(b) for n,b in fixtures.items()}
assert expect["reserve-edge"]==(0,"3/2\n")
assert expect["quota-order"]==(0,"320/1\n")
assert expect["ordinary-denial"]==(0,"1/1\n")
assert expect["bad-range-late"]==(1,"row_range")
raws={n:json.dumps(b,separators=(",",":")) for n,b in fixtures.items()}
raws["invalid-json"]="[1,[8,3,2],"
expect["invalid-json"]=(1,"invalid_json")
for n,b in raws.items():
    (files/(n+".json")).write_text(b+"\n")
    (files/(n+".sic")).write_text(template.replace("@INPUT@",json.dumps(b)))
langs={"SIC baseline":["./sic-base","run"],"SIC candidate":[sic_binary,"run"],"Go":[go_binary],"Python":[sys.executable,"policy.py"]}
def command(l,n):
    return [*langs[l],str(files/(n+(".sic" if l.startswith("SIC") else ".json")))]
def run(l,n):
    t=time.perf_counter_ns()
    v=subprocess.run(command(l,n),capture_output=True,timeout=10)
    ms=(time.perf_counter_ns()-t)/1e6
    return ms,(v.returncode,v.stdout.decode(),v.stderr.decode())
def check(l,n,v):
    status,want=expect[n]
    rc,out,err=v
    assert rc==status,(l,n,v,expect[n])
    if not status:
        assert out==want and not err,(l,n,v,expect[n])
    else:
        assert not out,(l,n,v,"partial release")
        if l.startswith("SIC"):
            if want=="input_shape":
                assert "C1-R008" in err and any(x in err for x in ("index_out_of_range","member_domain_mismatch")),(l,n,v,expect[n])
            else:
                assert "C1-R008" in err and want in err,(l,n,v,expect[n])
        else:
            assert err==want+"\n",(l,n,v,expect[n])
for n in expect:
    for l in langs:
        check(l,n,run(l,n)[1])
    print("PARITY",n,repr(expect[n]),flush=True)
print("TOTAL: ",len(expect),"cases",len(expect)*len(langs),"executions",flush=True)
if a.qualify_only:
    raise SystemExit
tested=["empty","small","medium","large","bad-range-late"]
rows=[]
for i in range(-2,a.rounds):
    for n in r.sample(tested,len(tested)):
        for l in r.sample(list(langs),len(langs)):
            ms,v=run(l,n)
            check(l,n,v)
            if i>=0: rows.append(dict(round=i,case=n,runtime=l,wall_ms=ms))
Path("policy-raw.json").write_text(json.dumps(rows,indent=1))
for n in tested:
    summary=[]
    for l in langs:
        ms=[x["wall_ms"] for x in rows if x["case"]==n and x["runtime"]==l]
        q=stats.quantiles(ms)
        summary.append(f"{l}: {stats.median(ms):.3f} ms (middle half {q[0]:.3f}–{q[2]:.3f})")
    print(n,"; ".join(summary))
