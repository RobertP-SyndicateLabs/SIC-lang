package compiler

import (
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"strings"
	"testing"
)

func TestSemanticDesignProtectedResourceWitness(t *testing.T) {
	large := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(sicIntegerMaxBits)), big.NewInt(1))
	n, err := integerFromBig(large)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct {
		name               string
		low, high, operand sicValue
		operator           string
		boundRefusal       bool
	}{
		{"integer-add", valueFromInt64(7), valueFromInteger(n), valueFromInt64(2), canonical.OpAdd, true},
		{"integer-multiply", valueFromInt64(7), valueFromInteger(n), valueFromInt64(2), canonical.OpMultiply, true},
		{"text-concat", valueFromText("x"), valueFromText(strings.Repeat("x", canonicalMaxTextBytes)), valueFromText("y"), canonical.OpAdd, true},
		{"literal-remainder", valueFromInt64(7), valueFromInteger(n), valueFromInt64(2), canonical.OpRemainder, false},
	} {
		for i, v := range []sicValue{p.low, p.high} {
			frame := q36Frame(v, p.operand)
			storeSigilBinding(frame.sigils, "a", canonicalEntry(v), true)
			x := q36Binary(p.operator)
			if p.name == "literal-remainder" {
				x.Right = protectedProofAtom(canonical.IntegerExpression, "2")
			}
			_, proved := canonicalBoundedExpression(x, frame)
			if proved == p.boundRefusal {
				t.Fatalf("%s bound unexpected", p.name)
			}
			e := &canonicalExecutor{}
			out, fail := q36Run(e, x, frame)
			code := "ok"
			if fail != nil {
				code = fail.Code
			}
			expected := "ok"
			if i == 1 && p.boundRefusal {
				expected = "C1-R001"
			}
			if code != expected {
				t.Fatalf("%s/%d got %s expected %s", p.name, i, code, expected)
			}
			if fail == nil && !out.tainted {
				t.Fatal("protected taint lost")
			}
			t.Logf("SEMANTIC_WITNESS %s variant=%d result=%s steps=%d bounded_proof=%t", p.name, i, code, e.steps, proved)
		}
	}
}
