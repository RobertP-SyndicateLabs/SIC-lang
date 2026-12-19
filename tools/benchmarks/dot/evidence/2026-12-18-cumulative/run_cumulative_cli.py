import json,math,random,statistics as s,subprocess,time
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
def run(v,path):
    before=time.perf_counter_ns()
    p=subprocess.run([f"./sic-{v}","run",path],capture_output=True,timeout=25)
    return time.perf_counter_ns()-before,(p.returncode,p.stdout,p.stderr)
for file in sorted(Path("sentinels/cases").glob("*.sic")):
    old=run("h",str(file))[1]
    new=run("dot",str(file))[1]
    assert old==new,(file,old,new)
print("Sentinel status/stdout/stderr parity:",len(list(Path("sentinels/cases").glob("*.sic"))),flush=True)

out=[]
for i in range(-2,31):
    for case in random_round.sample(list(cases),len(cases)):
        path,want=cases[case]
        for v in random_round.sample(["h","dot"],2):
            ns,result=run(v,path)
            assert result==(0,want.encode(),b""),(case,v,result,want)
            if i>=0:
                out.append(dict(round=i,case=case,variant=v,ns=ns))
Path("cumulative-cli-raw.json").write_text(json.dumps(out,indent=1))
for case in cases:
    a,b=([x["ns"]/1e6 for x in out if x["variant"]==v and x["case"]==case] for v in ["h","dot"])
    diffs=[100*(y/x-1) for x,y in zip(a,b)]
    bs=sorted(s.median(random_ci.choices(diffs,k=len(diffs))) for _ in range(4000))
    print(f"{case}: {s.median(a):.3f} -> {s.median(b):.3f} ms, paired {s.median(diffs):+.2f}% "
          f"(bootstrap 95% {bs[100]:+.2f}% to {bs[3899]:+.2f}%), {sum(x<0 for x in diffs)}/31 candidate wins")
