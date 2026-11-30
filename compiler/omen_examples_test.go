package compiler

import (
	"strings"
	"testing"
)

func TestOmenExampleRecovery(t *testing.T) {
	out, err := captureRunFileOutput(
		t, "../examples/omen_demo.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"Entering OMEN demo.",
		"Attempting network operation.",
		"Recovered from network failure.",
		"Execution continues after recovery.",
		"OMEN demo complete.",
	}

	remaining := out

	for _, want := range expected {
		pos := strings.Index(remaining, want)
		if pos < 0 {
			t.Fatalf(
				"missing or out-of-order output %q:\n%s",
				want, out,
			)
		}

		remaining = remaining[pos+len(want):]
	}

	if strings.Contains(out, "UNREACHABLE") {
		t.Fatalf("execution continued after RAISE:\n%s", out)
	}
}

func TestOmenExampleStatePreservation(t *testing.T) {
	out, err := captureRunFileOutput(
		t, "../examples/falls_demo.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	recovered := strings.Index(
		out, "An omen struck; completed mutations are preserved.",
	)

	preserved := strings.Index(
		out, "Gold after OMEN is 150.",
	)

	if recovered < 0 || preserved < 0 || preserved <= recovered {
		t.Fatalf(
			"expected recovery followed by preserved state:\n%s",
			out,
		)
	}

	if strings.Contains(out, "rolling back") {
		t.Fatalf("obsolete rollback message:\n%s", out)
	}
}
