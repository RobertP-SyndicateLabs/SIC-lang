package compiler

import (
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

type ownedArgumentTestWriter func([]byte) (int, error)

func (write ownedArgumentTestWriter) Write(p []byte) (int, error) {
	return write(p)
}

func TestCanonicalCallOwnsRetainedParameterCopies(t *testing.T) {
	manuscript, err := canonical.Check(`LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL ParameterOwnership.
MODE CHANT.
PROFILE CIVIL.
WORK Mix WITH SIGIL left AS INTEGER, SIGIL right AS INTEGER MUST YIELD INTEGER:
    SAY: "ready"
    BESTOW left + right
CEASE WORK.
WORK MAIN:
CEASE WORK.
`, "call-ownership.sic")
	if err != nil {
		t.Fatal(err)
	}
	args := []canonicalArgument{{value: valueFromInt64(10)}, {value: valueFromInt64(7)}}
	writes := 0
	e := &canonicalExecutor{output: ownedArgumentTestWriter(func(p []byte) (int, error) {
		writes++
		// Publication can reenter the host while the call's slots are live.
		// Changing the incoming buffer must not change either retained SIGIL.
		args[0].value = valueFromInt64(60)
		args[1].value = valueFromInt64(30)
		return len(p), nil
	})}
	out := e.invoke(&manuscript.Works[0], args, manuscript.Works[0].Span)
	n, ok := out.typedValue().asInteger()
	if !out.returned || !ok || n.cmp(integerFromInt64(17)) != 0 || writes != 1 {
		t.Fatalf("wrong retained value or publication count: %v, %d", n, writes)
	}
}
