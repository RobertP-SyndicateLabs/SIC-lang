from pathlib import Path
import json,random,statistics,subprocess,time,sys
n=50000
path=Path("json-decimal-array.sic")
numbers=[1000000000000000+i for i in range(n)]
path.write_text('LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL ManyIntegers.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\nSIGIL row BE "'+json.dumps(numbers,separators=(",",":"))+'"\nSIGIL data AS LITANY BE INTERPRET row AS JSON TO YIELD LITANY\nSAY: EXTRACT 49999 FROM data TO YIELD INTEGER\nCEASE WORK.\n')
rng=random.Random(64155);out=[]
if len(sys.argv) != 3:
    raise SystemExit("usage: json_decimal_trial.py BASELINE_SIC CANDIDATE_SIC")
bins=[str(Path(x).resolve(strict=True)) for x in sys.argv[1:]]
for i in range(-2,31):
    times={}
    order=rng.sample(bins,2)
    for b in order:
        s=time.perf_counter_ns()
        p=subprocess.run([b,"run",str(path)],capture_output=True,timeout=12)
        times[b]=(time.perf_counter_ns()-s)/1e6
        assert (p.returncode,p.stdout,p.stderr)==(0,(str(numbers[-1])+"\n").encode(),b""), p
    if i>=0:out.append({"baseline_ms":times[bins[0]],"candidate_ms":times[bins[1]],"baseline_first":order[0]==bins[0]})
Path('json-decimal-raw.json').write_text(json.dumps(out,indent=1))
d=[100*(x['candidate_ms']/x['baseline_ms']-1) for x in out]
q=statistics.quantiles(d,n=4)
print(f"JSON 50,000 integers: paired median {statistics.median(d):+.2f}%; middle half {q[0]:+.2f}% .. {q[2]:+.2f}%; candidate wins {sum(v<0 for v in d)}/{len(d)}")
