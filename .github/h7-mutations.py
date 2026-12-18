"""Temporary edits confined to the CI worktree. Require specific test failures."""
import pathlib
import subprocess
cases = [
    ("canonical_bridge", "e.retainExpressionConsequence(expression, e.expressionObservation)", "", "ResourceContinuationSuccess", "provenance lost"),
    ("observation_publication", "e.reachabilityObservation,", "nil,", "ResourceContinuationPublication", "continuation publication not rejected"),
    ("observation_generation", "s.observation.memoryFailure != nil {", "false {", "MigrationGroupFailureMatrix", "Q38B_GROUP_FAILURE_REPLACED"),
    ("observation_generation", "s.observation.thermalFailure != nil {", "false {", "MigrationGroupFailureMatrix", "Q38B_GROUP_FAILURE_REPLACED"),
]
for name, old, new, test, marker in cases:
    path = pathlib.Path("compiler") / (name + ".go")
    src = path.read_bytes()
    if src.count(old.encode()) != 1:
        raise SystemExit("anchor drift: " + old)
    args = ["go","test","./compiler","-count=1","-run","^TestMetadata"+test+"$"]
    try:
        path.write_bytes(src.replace(old.encode(),new.encode()))
        run = subprocess.run(args, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if run.returncode != 1 or marker not in run.stdout or "--- FAIL: TestMetadata"+test+" " not in run.stdout:
            raise SystemExit("unexpected result: "+run.stdout[-1500:])
    finally:
        path.write_bytes(src)
    subprocess.run(args, check=True)
    print("DETECTED_AND_RESTORED", old, flush=True)
