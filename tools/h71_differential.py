"""Compare paired manuscripts through the built executable."""
import json
import pathlib
import copy
import subprocess
import sys
import tempfile

binary = pathlib.Path(sys.argv[1]).resolve(strict=True)
data = json.loads(pathlib.Path("docs/language-design/H71_DIFFERENTIAL.json").read_text())
pairs = data["pairs"]
ids = "redaction protected-divisor exact fraction skipped-failure prior-output authority restoration"
if data["schema"] != 1 or [p["id"] for p in pairs] != ids.split():
    raise SystemExit("H71 inventory drift")
header = 'LANGUAGE "SIC 1.0".\nGRAMMAR CANONICAL.\nSCROLL Integrated.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n'


def verify(pair, result):
    code = pair["code"]
    if result.returncode != int(bool(code)) or result.stdout != pair["out"].encode():
        raise ValueError(pair["id"] + " status/output mismatch")
    if code:
        causes = {"C1-R021": "protected divisor requires governed admission",
                  "C1-R010": "INTEGER division by zero",
                  "C1-R020": "observation not authorized"}
        expected = f"[SIC] runtime error: {path}:8:6: {code}: {causes[code]}\n"
        if result.stderr != expected.encode():
            raise ValueError(pair["id"] + " diagnostic mismatch")
    elif result.stderr:
        raise ValueError(pair["id"] + " unexpected diagnostic")
    if b"PRIVATE_" in result.stdout + result.stderr:
        raise ValueError(pair["id"] + " private marker disclosed")


with tempfile.TemporaryDirectory() as root:
    path = pathlib.Path(root) / "paired.sic"
    for pair in pairs:
        a, b = pair["variants"]
        if a == b or pair["body"].count("@") != 1:
            raise SystemExit("invalid pair")
        results = []
        for variant in (a, b):
            source = (header + pair["body"].replace("@", variant) + "\nCEASE WORK.\n").encode()
            path.write_bytes(source)
            result = subprocess.run([str(binary), "run", str(path)], cwd=root,
                                    stdin=subprocess.DEVNULL, capture_output=True, timeout=10)
            if path.read_bytes() != source:
                raise SystemExit("source modified")
            verify(pair, result)
            if pair["code"]:
                altered = copy.copy(result)
                altered.stderr += b"unexpected suffix"
                try:
                    verify(pair, altered)
                except ValueError as exc:
                    if "diagnostic mismatch" not in str(exc):
                        raise
                else:
                    raise SystemExit("diagnostic suffix escaped")
            results.append((result.returncode, result.stdout, result.stderr))
        if results[0] != results[1]:
            raise SystemExit(pair["id"] + " unequal process observations")
        print("H71_PAIR_PASS", pair["id"])
    try:
        verify(dict(pair, out="wrong"), result)
    except ValueError as exc:
        if "status/output mismatch" not in str(exc):
            raise
        print("H71_OUTPUT_DRIFT_DETECTED")
    else:
        raise SystemExit("negative control failed")
