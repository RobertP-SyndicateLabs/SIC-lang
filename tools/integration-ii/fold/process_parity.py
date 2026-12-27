"""Independent exact process parity against pinned base for synthetic cases only."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile

base = Path(sys.argv[1]).resolve(strict=True)
candidate = Path(sys.argv[2]).resolve(strict=True)
evidence = Path(sys.argv[3])
corpus = json.loads(Path("docs/language-design/H62_DOMAIN_CONTRACT.json").read_text())
rows = corpus["cases"]
if len(rows) != 48 or len({r["id"] for r in rows}) != 48:
    raise SystemExit("H62 inventory drift")

def run(binpath, args, cwd):
    result = subprocess.run([str(binpath), *args], cwd=cwd,
                            stdin=subprocess.DEVNULL, capture_output=True, timeout=30)
    return result.returncode, result.stdout, result.stderr

def jsonable(result):
    # All successful fixtures are text. Hex preserves exact process bytes.
    return {"status": result[0], "stdout_hex": result[1].hex(), "stderr_hex": result[2].hex()}

with tempfile.TemporaryDirectory() as t, evidence.open("x", encoding="utf-8") as log:
    cwd = Path(t)
    path = cwd / "shared source.sic"
    counts = {"same": 0, "changed": 0}
    def pair(label, args, want=None, previous=None):
        a = run(base, args, cwd)
        b = run(candidate, args, cwd)
        record = dict(label=label, base=jsonable(a), candidate=jsonable(b))
        log.write(json.dumps(record, sort_keys=True) + "\n")
        log.flush()
        if previous is None:
            if a != b:
                raise SystemExit(f"{label}: unexpected process divergence")
            counts["same"] += 1
        else:
            if a != previous or b != want or a == b:
                raise SystemExit(f"{label}: expected exact changed selection diagnostic")
            counts["changed"] += 1
        if want is not None and b != want:
            raise SystemExit(f"{label}: expected output mismatch")

    for row in rows:
        source = (corpus["manuscript_header"] + row["body"] + corpus["manuscript_footer"]).encode("utf-8")
        path.write_bytes(source)
        pair("h62/analyze/" + row["id"], ["analyze", "--canonical", str(path)])
        pair("h62/run/" + row["id"], ["run", str(path)])
        if path.read_bytes() != source:
            raise SystemExit("source changed")
    if counts != {"same": 96, "changed": 0}:
        raise SystemExit("H62 parity count drift")
    print("H62_EXACT_PROCESS_PARITY_PASS=96")

    # Exact source fixture combines an ordinary named WORK, an unsupported
    # text signature, and visible canonical MAIN output.
    path.write_text('''LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Preview.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
    BESTOW a + b
CEASE WORK.
WORK Textual MUST YIELD TEXT:
    BESTOW "value"
CEASE WORK.
WORK MAIN:
    SAY: "main-default"
CEASE WORK.
''', encoding="utf-8")
    pair("canonical/default", ["run", str(path)], (0, b"main-default\n", b""))
    for args, value in [(["1","2"], "3"), (["-3","2"],"-1"),
                        (["9223372036854775807","1"], "9223372036854775808")]:
        pair("runic/valid/" + args[0], ["runic", str(path), "Compute", *args],
             (0, (value+"\n").encode(), b""))
    unsupported = (1, b"", b"[SIC] Runic preview: R.1 unsupported: WORK signature\n")
    for name in ("MAIN", "Textual"):
        pair("runic/unsupported/" + name, ["runic",str(path),name], unsupported)
    for name, escaped in [("Missing",'"Missing"'), ("compute",'"compute"'),
                          ("",'""'), ("line\nbreak",'"line\\nbreak"')]:
        changed = (1, b"", f"[SIC] Runic preview: WORK {escaped} not found\n".encode())
        pair("runic/missing/" + repr(name), ["runic",str(path),name], changed, unsupported)
    # Source CHECK must precede host lookup; both candidates reject the same
    # invalid manuscript even if the requested named WORK does not exist.
    path.write_text(path.read_text().replace('SAY: "main-default"', "SUMMON WORK Ghost"))
    pair("runic/check-precedes-lookup", ["runic",str(path),"Missing"])
    # Assert this last comparison was an actual refusal, not a success.
    if run(candidate, ["runic",str(path),"Missing"], cwd)[0] != 1:
        raise SystemExit("invalid source not refused")
    if counts != {"same": 103, "changed": 4}:
        raise SystemExit(f"process parity count drift {counts}")
    print("CLI_BASE_CANDIDATE_PROCESS_PARITY_PASS pairs=107 identical=103 intended_changes=4")
