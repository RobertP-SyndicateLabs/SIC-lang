"""Derive the four exact Selection diagnostic changes from public PR #3."""
import json, pathlib, sys
p = pathlib.Path(__file__).resolve().parent
names = {"Runic-host-missing-'Missing'", "Runic-host-missing-'compute'",
         "Runic-host-missing-''", "Runic-host-missing-'line\\nbreak'"}
assert len(names) == 4
historical = {}
track = [json.loads(line) for line in (p/"trackd-expected.jsonl").read_text().splitlines()]
for r in track:
    if r["name"] in names:
        assert r["baseline"] == {"status":1,"stderr":"[SIC] Runic preview: R.1 unsupported: WORK signature\n","stdout":""}
        # Go's exact %q diagnostic, based on the actual fixture argument.
        assert r["candidate"] == {"status":1,"stderr":f"[SIC] Runic preview: WORK {json.dumps(r['argv'][2])} not found\n","stdout":""}
        historical[r["name"]] = {k:r["candidate"][k] for k in ("status","stdout","stderr")}
assert set(historical) == names
out=[]
seen=set()
lines=(p/"original-cli-differential.jsonl").read_text().splitlines()
assert len(lines) == 135
for line in lines[:-1]:
    r=json.loads(line)
    if r["name"] in names:
        assert r["baseline"] == r["candidate"]
        r["baseline"]=historical[r["name"]]
        r["candidate"]=historical[r["name"]]
        seen.add(r["name"])
    out.append(json.dumps(r))
assert seen == names
assert lines[-1] == "FR1_CLI_DIFFERENTIAL 134 exact process comparisons: 132 unchanged; 2 intentional TEXT(FRACTION) admissions"
print("\n".join(out+[lines[-1]]))
