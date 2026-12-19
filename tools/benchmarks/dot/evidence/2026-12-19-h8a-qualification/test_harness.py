import importlib.util
import os
from pathlib import Path
import stat
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parent.parent
CAP = ROOT / "2026-12-19-capacity-policy"
REUSE = ROOT / "2026-12-19-capacity-profile"
sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("capacity_harness", CAP / "run_capacity.py")
harness = importlib.util.module_from_spec(spec)
spec.loader.exec_module(harness)

class QualificationTests(unittest.TestCase):
    def test_scaled_arithmetic_defect_cannot_move_oracle(self):
        data = '[3,[512,319,1],[8,3,2],[8,2,2]]'
        self.assertEqual(harness.oracle(data), ("ok", "320/1\n"))
        with patch.object(harness, "policy_units", return_value=0):
            actual = harness.python_result("py-scaled", data)
            self.assertEqual(actual, ("ok", "0/1\n"))
            self.assertNotEqual(harness.oracle(data), actual)

    def test_oracle_checks_reserve_shape_and_late_refusal(self):
        for raw, expected in (
            ('[1,[3,3,2]]', ("ok", "3/2\n")),
            ('[1,[3,8,5]]', ("ok", "0/1\n")),
            ('[2,[8,3,2],[8,3,0]]', ("row_range", "")),
            ('[2,[8,3,2]]', ("input_shape", "")),
            ('[1,[8,1.0,3]]', ("invalid_json", "")),
        ):
            with self.subTest(raw=raw):
                self.assertEqual(harness.oracle(raw), expected)

    def test_missing_historical_fixture_is_not_qualified(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(harness, "OLD", Path(tmp)):
            with self.assertRaisesRegex(harness.QualificationError,"historical fixture count"):
                harness.corpus()

    def test_bad_probe_is_rejected_even_under_python_optimize(self):
        scripts = (
            [str(CAP / "run_capacity.py")],
            [str(REUSE / "run_reused.py"), "--reuse-template", str(REUSE / "reused.sic.in")],
        )
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp)
            probe = work / "bad-probe"
            probe.write_text("#!" + sys.executable + "\n"
                + "import json,sys\nrequest=json.load(sys.stdin)\n"
                + "print(json.dumps([dict(Status='row_range', Output='999/1\\n', "
                + "Diagnostic='fabricated refusal', Ns=None) for _ in request['Cases']]))\n")
            probe.chmod(stat.S_IRUSR | stat.S_IWUSR | stat.S_IXUSR)
            env = os.environ.copy()
            env.pop("PYTHONOPTIMIZE", None)
            for args in scripts:
                for optimization in ([], ["-O"]):
                    with self.subTest(script=args[0],opt=optimization):
                        p = subprocess.run([sys.executable, *optimization, *args,
                                            "--exe", str(probe), "--qualify-only"],
                                           cwd=work, env=env, capture_output=True,
                                           text=True, timeout=30)
                        self.assertNotEqual(p.returncode, 0)
                        self.assertNotIn("PASS", p.stdout)
                        self.assertIn("unexpected policy outcome", p.stderr)
                        self.assertFalse((work / "capacity-diagnostics.json").exists())

if __name__ == "__main__":
    unittest.main(verbosity=2)
