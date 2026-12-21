import csv, os, random, re, statistics as st, subprocess, sys
from pathlib import Path
w=Path(sys.argv[1]).resolve(strict=True)
cpu=int(sys.argv[2])
os.sched_setaffinity(0,{cpu})
rng=random.Random(7601)
lanes=("base","layout","private")
result={}
with (w/"capture.csv").open("x",newline="") as f:
    writer=csv.writer(f,lineterminator="\n")
    writer.writerow(["block","cpu","lane","n","ns_op","bytes_op","allocs_op"])
    for block in range(-1,13):
        for lane in rng.sample(lanes,len(lanes)):
            out=subprocess.check_output([str(w/f"capture-{lane}.test"),"-test.run=^$",
                "-test.bench=^BenchmarkDotTwoSlotCapture$","-test.benchtime=100ms"],
                env=os.environ|{"GOMAXPROCS":"1"},text=True,timeout=30)
            m=re.search(r"^BenchmarkDotTwoSlotCapture\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$",out,re.M)
            if not m:
                raise RuntimeError(out)
            if block>=0:
                n,ns,b,a=m.groups()
                result[block,lane]=(float(ns),int(b),int(a))
                writer.writerow([block,cpu,lane,n,ns,b,a])
for lane in lanes:
    ns,b,a=(st.median(result[i,lane][j] for i in range(13)) for j in range(3))
    print(f"{lane}: {ns/1e6:.3f} ms, {int(b)} B/op, {int(a)} allocs/op")
    if lane!="base":
        ratios=[100*(result[i,lane][0]/result[i,"base"][0]-1) for i in range(13)]
        ci=sorted(st.median(rng.choices(ratios,k=13)) for _ in range(5000))
        print(f"  vs base: {st.median(ratios):+.2f}% [{ci[125]:+.2f}%, {ci[4874]:+.2f}%]")
