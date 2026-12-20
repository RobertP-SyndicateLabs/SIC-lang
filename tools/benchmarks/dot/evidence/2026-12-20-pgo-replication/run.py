import csv, json, os, random, re, subprocess, sys, time
from pathlib import Path

w = Path(sys.argv[1]).resolve(strict=True)
managed = sys.argv[2:] == ["android-managed"]
cores = [-1] * 3 if managed else [int(arg) for arg in sys.argv[2:]]
if not managed and (len(cores) != 3 or len(set(cores)) not in (1, 3)
                    or not set(cores) <= os.sched_getaffinity(0)):
    raise ValueError("three permitted CPU IDs required: all equal or all distinct")
env = {k:v for k,v in os.environ.items() if not k.startswith("SIC_DOT_")}
env["GOMAXPROCS"] = "1"
lanes = ("base", "pgo")
jobs = {
    "prepared": ("BenchmarkDotRowProfile", "prepared"),
    "full": ("BenchmarkDotRowProfile", "full"),
    "check": ("BenchmarkDotRowProfile", "check"),
    "checksum-25000": ("BenchmarkDotSmallIntSentinel", "full"),
    "governed-12000": ("BenchmarkDotSmallIntSentinel", "full"),
    "exact-12000": ("BenchmarkDotSmallIntSentinel", "full"),
}
fixtures = json.loads((w/"fixtures.json").read_text())
policy, = (q for q in fixtures if q["Limit"] == 512)
path = w/"held-out-512.sic"
path.write_text(policy["Source"])
sentinels = Path(env["SIC_CAPACITY_PROFILE_ROOT"]) / "tools/benchmarks/dot/evidence/2026-12-18-cumulative/sentinels/cases"
fresh = {
    "fresh-policy": (path, policy["Output"].encode()),
    "fresh-launch": (sentinels/"checksum-0.sic", b"37\n"),
}
def prefix(cpu):
    return [] if managed else ["taskset", "-c", str(cpu)]
for lane in lanes:
    text = subprocess.check_output(prefix(cores[0])+[str(w/f"{lane}.test"),"-test.run=^TestH8GSourceFingerprints$","-test.v"],
                                   env=env,text=True,timeout=40)
    exact = [q for q in text.splitlines() if q.startswith("SOURCE_PARITY ")]
    if len(exact) != 36 or lane == "pgo" and exact != expected:
        raise RuntimeError((lane,"fingerprint mismatch",exact))
    expected = exact
print("36 source execution fingerprints match in both builds",flush=True)

def sample(cpu, case, lane):
    if case in fresh:
        source, want = fresh[case]
        start = time.perf_counter_ns()
        p = subprocess.run(prefix(cpu)+[str(w/f"{lane}-cli"),"run",str(source)],
                           env=env,stdin=subprocess.DEVNULL,capture_output=True,timeout=10)
        elapsed = time.perf_counter_ns()-start
        if p.returncode or p.stdout != want or p.stderr:
            raise RuntimeError((case,lane,p.returncode,p.stdout,p.stderr,want))
        return (1,elapsed,"","")
    bench, phase = jobs[case]
    extra = {"SIC_ROW_PROFILE_PHASE":phase,"SIC_ROW_PROFILE_LIMIT":"512","SIC_SMALL_SENTINEL":case}
    result = subprocess.check_output(prefix(cpu)+[str(w/f"{lane}.test"),"-test.run=^$",f"-test.bench=^{bench}$","-test.benchtime=50ms"],
                                     env=env|extra,text=True,timeout=40)
    m = re.search(rf"^{bench}(?:-\d+)?\s+(\d+)\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op$",result,re.M)
    if not m:
        raise RuntimeError((case,lane,result))
    return m.groups()

for session,cpu in enumerate(cores,1):
    if managed:
        print(f"session {session} allowed CPUs before: {sorted(os.sched_getaffinity(0))}", flush=True)
    rng = random.Random(94291+179*session)
    secondary = set(rng.sample(range(21),11))
    with (w/f"session-{session}.csv").open("w",newline="") as f:
        writer = csv.writer(f,lineterminator="\n")
        writer.writerow(("session","cpu","block","workload","lane","iterations","ns/op","B/op","allocs/op"))
        for block in range(-1,21):
            cases = (*jobs,*fresh) if block in secondary or block == -1 else ("prepared",)
            order = [(case,lane) for case in cases for lane in lanes]
            rng.shuffle(order)
            for case,lane in order:
                measurement = sample(cpu,case,lane)
                if block >= 0:
                    writer.writerow((session,cpu,block,case,lane,*measurement))
    if managed:
        print(f"session {session} allowed CPUs after: {sorted(os.sched_getaffinity(0))}", flush=True)
    print(f"session {session}/3 complete ({'Android-managed' if managed else f'CPU {cpu}'})",flush=True)
