package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func TestCollectionContextualCompatibilityExecution(t *testing.T) {
	for _, name := range []string{"count", "keys", "merge", "COUNT", "KEYS", "MERGE", "Count", "Keys", "Merge"} {
		canonicalExecuteFixture(t, canonicalFixture(fmt.Sprintf("SIGIL %[1]s AS INTEGER BE 7\nSIGIL over BE 2\nSAY: TEXT(FRACTION %[1]s OVER over)\nSAY: TEXT(FRACTION -%[1]s OVER 2)", name)), "7/2\n-7/2\n")
		canonicalExecuteFixture(t, canonicalFixture(fmt.Sprintf(`SIGIL %[1]s AS TEXT BE "k"
SIGIL from BE MANIFEST "{\"k\":5}" AS JSON TO YIELD CODEX
SAY: EXTRACT %[1]s FROM from TO YIELD INTEGER`, name)), "5\n")
		canonicalExecuteFixture(t, canonicalFixture(fmt.Sprintf("SIGIL %[1]s BE 0\nAWAIT %[1]s MILLISECONDS\nSAY: \"done\"", name)), "done\n")
	}
	canonicalExecuteFixture(t, canonicalFixture(`SIGIL over BE MANIFEST "{\"x\":0,\"y\":0}" AS JSON TO YIELD CODEX
SIGIL from BE MANIFEST "[0,0]" AS JSON TO YIELD LITANY
SIGIL row BE MANIFEST "[11,22,33]" AS JSON TO YIELD LITANY
SIGIL seconds BE MANIFEST "[]" AS JSON TO YIELD LITANY
SAY: TEXT(FRACTION COUNT over OVER 2)
SAY: TEXT(FRACTION COUNT over OVER -1)
SAY: EXTRACT COUNT from FROM row TO YIELD INTEGER
AWAIT COUNT seconds + 0 SECONDS
SAY: "done"`), "1/1\n-2/1\n33\ndone\n")
}

func TestCollectionContextualCompatibilityRunic(t *testing.T) {
	for _, name := range []string{"count", "keys", "merge", "COUNT", "KEYS", "MERGE"} {
		for _, guard := range []string{"a > 0 OR 1 / b > 0", "a > 0 AND 1 / b > 0"} {
			src := strings.ReplaceAll(cov3bProgram(guard), "SIGIL a", "SIGIL "+name)
			src = strings.ReplaceAll(src, "DISCERN a", "DISCERN "+name)
			p, e := PrepareRunicNested(src, cov2File, "Parent")
			if e != nil {
				t.Fatal(name, guard, e)
			}
			_, w := cov2Checked(t, src)
			for _, a := range []string{"-1", "0", "1"} {
				args := []string{a, "0"}
				got := cov2cRun(t, p.plan, args, 100000, 0)
				ref := cov2Canonical(t, w, "Parent", args, 100000, 0)
				cov2Require(t, got, ref)
			}
		}
	}
}
