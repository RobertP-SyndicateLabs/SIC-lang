import argparse,csv,random,statistics as s,subprocess,time
from pathlib import Path

random_round=random.Random(701965)
random_ci=random.Random(134893)
def checksum(alternates):
    x=37
    for i in range(25000):
        x=(x*(13 if alternates and i%2 else 17)+i)%1000003
    return str(x)+"\n"

cases = {
    "launch+print": ("sentinels/cases/checksum-0.sic", "37\n"),
    "checksum25k": ("sentinels/cases/checksum-25000.sic",checksum(False)),
    "branch+call25k": ("sentinels/cases/decision-25000.sic",checksum(True)),
    "exact12k": ("sentinels/cases/exact-12000.sic","12001/3\n"),
    "governed12k": ("sentinels/cases/governed-12000.sic","[REDACTED]\n12000\n"),
    "governed-spill": ("sentinels/cases/governed-spill.sic","[REDACTED]\n[REDACTED]\n8000\n"),
    "json8k": ("sentinels/cases/json-8000.sic","56000\n"),
    "wide128": ("combined/wide-128.sic","12000\n"),
    "wide1024": ("combined/wide-1024.sic","12000\n"),
    "wide4096": ("combined/wide-4096.sic","12000\n"),
}
def require(condition,message):
    if not condition:
        raise RuntimeError(message)

parser=argparse.ArgumentParser()
parser.add_argument("--gate-h",required=True,type=Path)
parser.add_argument("--candidate",required=True,type=Path)
parser.add_argument("--rounds",type=int,default=31)
parser.add_argument("--qualify-only",action="store_true")
args=parser.parse_args()
require(args.qualify_only or args.rounds>0,"rounds must be positive")
binaries={"h":args.gate_h.resolve(strict=True),"dot":args.candidate.resolve(strict=True)}
root=Path(__file__).resolve().parent.parent/"2026-12-18-cumulative"

def run(v,path):
    before=time.perf_counter_ns()
    p=subprocess.run([str(binaries[v]),"run",str(root/path)],
                     stdin=subprocess.DEVNULL,capture_output=True,timeout=25)
    return time.perf_counter_ns()-before,(p.returncode,p.stdout,p.stderr)

files=sorted(root.glob("sentinels/cases/*.sic"))+sorted(root.glob("fixtures/*.sic"))+sorted(root.glob("combined/wide-*.sic"))
require(len(files)==56,("fixture inventory",len(files)))
ok=fail=prior=0
for file in files:
    rel=file.relative_to(root)
    old=run("h",rel)[1]
    new=run("dot",rel)[1]
    require(old==new,(str(rel),"status/stdout/stderr mismatch",old,new))
    if old[0]==0:
        require(not old[2],(str(rel),"unexpected success diagnostic",old))
        ok+=1
    else:
        expected_prefix = b"before\n" if rel.as_posix()=="sentinels/cases/protected-denial.sic" else b""
        require(old[0]==1 and old[1]==expected_prefix and old[2],(str(rel),"unrecognized refusal",old))
        prior+=bool(expected_prefix)
        fail+=1
require(ok>0 and fail>0 and prior==1,("expected success, refusal, and preserved prior output",ok,fail,prior))
print(f"CLI exact status/stdout/stderr parity: {len(files)} ({ok} successes; {fail} refusals, {prior} with authorized prior output)",flush=True)
if args.qualify_only:
    raise SystemExit(0)

out=[]
for i in range(-2,args.rounds):
    for case in random_round.sample(list(cases),len(cases)):
        path,want=cases[case]
        for v in random_round.sample(["h","dot"],2):
            ns,result=run(v,path)
            require(result==(0,want.encode(),b""),(case,v,result,want))
            if i>=0:
                out.append(dict(round=i,case=case,variant=v,ns=ns))
with Path("runtime-raw.csv").open("w",newline="") as f:
    writer=csv.DictWriter(f,fieldnames=["round","case","variant","ns"],lineterminator="\n")
    writer.writeheader()
    writer.writerows(out)
for case in cases:
    a,b=([x["ns"]/1e6 for x in out if x["variant"]==v and x["case"]==case] for v in ["h","dot"])
    diffs=[100*(y/x-1) for x,y in zip(a,b)]
    bs=sorted(s.median(random_ci.choices(diffs,k=len(diffs))) for _ in range(4000))
    print(f"{case}: {s.median(a):.3f} -> {s.median(b):.3f} ms, paired {s.median(diffs):+.2f}% "
          f"(bootstrap 95% {bs[100]:+.2f}% to {bs[3899]:+.2f}%), {sum(x<0 for x in diffs)}/{args.rounds} candidate wins")
