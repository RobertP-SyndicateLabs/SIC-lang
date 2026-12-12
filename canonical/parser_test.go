package canonical

import (
	"errors"
	"strings"
	"testing"
)

const parserHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Fixture.
MODE CHANT.
PROFILE CIVIL.
`

func manuscriptWith(body string) string {
	return parserHeader +
		"WORK MAIN:\n" +
		body +
		"\nCEASE WORK.\n"
}

func mustParse(t *testing.T, source string) *Manuscript {
	t.Helper()

	result, err := Parse(source, "fixture.sic")

	if err != nil {
		t.Fatal(err)
	}

	if result == nil {
		t.Fatal("nil manuscript")
	}

	return result
}

func expressionOf(t *testing.T, source string) *Expression {
	t.Helper()

	manuscript := mustParse(
		t,
		manuscriptWith("SAY: "+source),
	)

	return manuscript.Works[0].Body[0].Expression
}

func TestCanonicalFirstLightStructure(t *testing.T) {
	result := mustParse(t, firstLight)

	if result.Scroll != "FirstLight" ||
		result.Language != "SIC 1.0" ||
		result.Grammar != "CANONICAL" ||
		len(result.Works) != 2 {
		t.Fatal("incorrect manuscript metadata")
	}

	calibrate := result.Works[0]

	if calibrate.Name != "Calibrate" ||
		calibrate.ReturnType != "INTEGER" ||
		len(calibrate.Parameters) != 2 ||
		len(calibrate.Body) != 1 {
		t.Fatalf("incorrect undertaking: %+v", calibrate)
	}

	if calibrate.Body[0].Kind != Return ||
		calibrate.Body[0].Expression.Operator != OpSubtract {
		t.Fatal("incorrect BESTOW structure")
	}

	main := result.Works[1]

	if main.Name != "MAIN" ||
		len(main.Body) != 4 {
		t.Fatalf("incorrect MAIN: %+v", main)
	}

	invoke := main.Body[2]

	if invoke.Kind != Invocation ||
		invoke.Name != "Calibrate" ||
		invoke.Capture != "reserve" ||
		len(invoke.Arguments) != 2 {
		t.Fatalf("incorrect invocation: %+v", invoke)
	}

	discern := main.Body[3]

	if discern.Kind != Conditional ||
		len(discern.Branches) != 2 ||
		discern.Branches[0].Condition.Operator != OpGreaterEqual ||
		discern.Branches[1].Condition != nil {
		t.Fatal("incorrect DISCERN structure")
	}
}

func TestCanonicalTypedEstablishment(t *testing.T) {
	result := mustParse(
		t,
		manuscriptWith(
			"SIGIL power AS INTEGER BE 100\n"+
				"power BECOMES 150",
		),
	)

	body := result.Works[0].Body

	if len(body) != 2 ||
		body[0].Kind != Establishment ||
		body[0].Type != "INTEGER" ||
		body[0].Name != "power" ||
		body[1].Kind != Mutation ||
		body[1].Expression.Value != "150" {
		t.Fatal("incorrect binding structure")
	}
}

func TestCanonicalExpressionPrecedence(t *testing.T) {
	result := expressionOf(t, "2 + 3 * 4 - 5")

	if result.Operator != OpSubtract ||
		result.Left.Operator != OpAdd ||
		result.Left.Right.Operator != OpMultiply {
		t.Fatal("arithmetic precedence changed")
	}

	result = expressionOf(t, "10 - 3 - 2")

	if result.Operator != OpSubtract ||
		result.Left.Operator != OpSubtract {
		t.Fatal("subtraction is not left associative")
	}

	result = expressionOf(t, "NOT 2 < 3 AND TRUE OR FALSE")

	if result.Operator != OpOr ||
		result.Left.Operator != OpAnd ||
		result.Left.Left.Operator != OpNot ||
		result.Left.Left.Right.Operator != OpLess {
		t.Fatal("logical precedence changed")
	}

	result = expressionOf(t, "-(2 + 3) * 4")

	if result.Operator != OpMultiply ||
		result.Left.Operator != OpNegate ||
		result.Left.Right.Operator != OpAdd {
		t.Fatal("unary/grouping precedence changed")
	}
}

func TestCanonicalComparisonEquivalence(t *testing.T) {
	cases := []struct {
		symbol string
		phrase string
		op     string
	}{
		{"==", "EQUALS", OpEqual},
		{"!=", "DOES NOT EQUAL", OpNotEqual},
		{">", "IS GREATER THAN", OpGreater},
		{"<", "IS LESS THAN", OpLess},
		{">=", "IS AT LEAST", OpGreaterEqual},
		{"<=", "IS AT MOST", OpLessEqual},
	}

	for _, tc := range cases {
		t.Run(tc.op, func(t *testing.T) {
			a := expressionOf(t, "reserve "+tc.symbol+" 10")
			b := expressionOf(t, "reserve "+tc.phrase+" 10")

			if a.Operator != tc.op ||
				b.Operator != tc.op ||
				a.Left.Value != b.Left.Value ||
				a.Right.Value != b.Right.Value {
				t.Fatal("comparison normalization differs")
			}
		})
	}
}

func TestCanonicalLogicalContinuations(t *testing.T) {
	source := manuscriptWith(
		"SIGIL x BE 2 +\n" +
			"    3\n" +
			"SIGIL y BE (\n" +
			"    x\n" +
			"    * 4\n" +
			")\n" +
			"SUMMON WORK Calculate\n" +
			"    WITH SIGIL x,\n" +
			"         SIGIL y\n" +
			"    TO YIELD SIGIL result\n" +
			"SAY: result",
	)

	result := mustParse(t, source)

	body := result.Works[0].Body

	if len(body) != 4 ||
		body[0].Expression.Operator != OpAdd ||
		body[1].Expression.Operator != OpMultiply ||
		len(body[2].Arguments) != 2 ||
		body[2].Capture != "result" {
		t.Fatal("incorrect continuation structure")
	}
}

func TestCanonicalNestedPassages(t *testing.T) {
	source := manuscriptWith(`
REPEAT WHILE TRUE:
    DISCERN 1 EQUALS 2:
        SAY: "first"
    OTHERWISE DISCERN 2 EQUALS 2:
        SAY: "second"
    OTHERWISE:
        RAISE OMEN "failed"
    CEASE DISCERN
CEASE REPEAT`)

	result := mustParse(t, source)
	loop := result.Works[0].Body[0]

	if loop.Kind != Iteration ||
		len(loop.Body) != 1 ||
		len(loop.Body[0].Branches) != 3 {
		t.Fatal("incorrect nested passage")
	}
}

func TestCanonicalEmptyTextAndLiteralIntegrity(t *testing.T) {
	result := mustParse(
		t,
		manuscriptWith(
			`SUMMON WORK Greeting WITH "" TO YIELD SIGIL result`,
		),
	)

	argument := result.Works[0].Body[0].Arguments[0]

	if argument.Kind != TextExpression ||
		argument.Value != "" {
		t.Fatal("empty TEXT literal lost")
	}

	literal := strings.Repeat("9", 19729)
	expression := expressionOf(t, literal)

	if expression.Kind != IntegerExpression ||
		expression.Value != literal {
		t.Fatal("expanded INTEGER representation changed")
	}
}

func TestCanonicalParserLineEndingEquivalence(t *testing.T) {
	result := mustParse(
		t,
		strings.ReplaceAll(firstLight, "\n", "\r\n"),
	)

	if len(result.Works) != 2 ||
		result.Works[1].Body[2].Capture != "reserve" {
		t.Fatal("CRLF changed structure")
	}
}

func TestCanonicalCaseHandling(t *testing.T) {
	source := manuscriptWith(
		"sigil Power be 100\n" +
			"Power becomes 150\n" +
			"say: Power",
	)

	result := mustParse(t, source)

	if result.Works[0].Body[0].Name != "Power" ||
		result.Works[0].Body[2].Expression.Value != "Power" {
		t.Fatal("identifier identity changed")
	}
}

func TestCanonicalStructuralRejections(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"legacy LET", "LET SIGIL x BE 10"},
		{"legacy IF", "IF TRUE:\nSAY: 1\nEND"},
		{"missing initializer", "SIGIL x BE"},
		{"missing identifier", "SIGIL BE 10"},
		{"missing BE", "SIGIL x 10"},
		{"invalid type", "SIGIL x AS FLOAT BE 10"},
		{"undeclared grammar word", "UNKNOWN 10"},
		{"trailing expression token", "SAY: 1 nonsense"},
		{"missing expression operand", "SAY: 1 +"},
		{"leading continuation", "SAY: 1\n+ 2"},
		{"unclosed grouping", "SAY: (1 + 2"},
		{"empty grouping", "SAY: ()"},
		{"chained comparison", "SAY: 1 < 2 < 3"},
		{"incomplete literary phrase", "SAY: x IS AT 10"},
		{"invalid NOT placement", "SAY: 1 + NOT TRUE"},
		{"condensed SUMMON", "SUMMON Calculate"},
		{"implicit argument reference", "SUMMON WORK A WITH x"},
		{"trailing argument comma", "SUMMON WORK A WITH 1,"},
		{"missing capture name", "SUMMON WORK A TO YIELD SIGIL"},
		{"missing capture category", "SUMMON WORK A TO YIELD x"},
		{"reordered clauses", "SUMMON WORK A TO YIELD SIGIL x WITH 1"},
		{"orphan OTHERWISE", "OTHERWISE:\nSAY: 1"},
		{"duplicate OTHERWISE", "DISCERN TRUE:\nSAY: 1\nOTHERWISE:\nSAY: 2\nOTHERWISE:\nSAY: 3\nCEASE DISCERN"},
		{"wrong closure", "DISCERN TRUE:\nSAY: 1\nCEASE REPEAT"},
		{"missing closure", "DISCERN TRUE:\nSAY: 1"},
		{"legacy closure", "ENDWORK"},
		{"dead invalid passage", "DISCERN FALSE:\nLET SIGIL x BE 1\nCEASE DISCERN"},
		{"invalid failure operand", "RAISE OMEN 123"},
		{"period on simple instruction", "SAY: 1."},
		{"missing newline boundary", "SIGIL x BE 1 SAY: x"},
		{"unexpected nested WORK", "WORK Other:\nCEASE WORK."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Parse(
				manuscriptWith(tc.body),
				"invalid.sic",
			)

			if result != nil || err == nil {
				t.Fatal("invalid structure accepted")
			}

			var d *Diagnostic

			if !errors.As(err, &d) {
				t.Fatalf("missing diagnostic: %v", err)
			}

			if d.Span.Start.Line < 1 ||
				d.Span.Start.Column < 1 {
				t.Fatal("missing source coordinates")
			}
		})
	}
}

func TestCanonicalHeaderRejections(t *testing.T) {
	good := manuscriptWith("SAY: 1")

	cases := []string{
		strings.Replace(good, "SIC 1.0", "SIC 2.0", 1),
		strings.Replace(good, "GRAMMAR CANONICAL.\n", "", 1),
		strings.Replace(good, "CANONICAL", "LEGACY", 1),
		strings.Replace(good, "CHANT", "OTHER", 1),
		strings.Replace(good, "CIVIL", "OTHER", 1),
		strings.Replace(good, "SCROLL Fixture.", "SCROLL Fixture", 1),
		parserHeader,
		good + "\nUNKNOWN",
		"",
	}

	for _, source := range cases {
		result, err := Parse(source, "header.sic")

		if result != nil || err == nil {
			t.Fatalf("invalid header accepted: %q", source)
		}
	}
}

func TestCanonicalParserDiagnosticLocation(t *testing.T) {
	_, err := Parse(
		manuscriptWith("LET SIGIL x BE 10"),
		"location.sic",
	)

	var d *Diagnostic

	if !errors.As(err, &d) ||
		d.Code != UnexpectedToken ||
		d.Span.Start.Line != 7 ||
		d.Span.Start.Column != 1 {
		t.Fatalf("incorrect diagnostic: %v", err)
	}
}

func TestCanonicalParserLexicalFailure(t *testing.T) {
	result, err := Parse(
		manuscriptWith("SAY: @"),
		"invalid.sic",
	)

	var d *Diagnostic

	if result != nil ||
		!errors.As(err, &d) ||
		d.Code != IllegalCharacter {
		t.Fatalf("lexical failure not preserved: %v", err)
	}
}

func TestCanonicalParserDepthGuard(t *testing.T) {
	source := manuscriptWith(
		"SAY: " +
			strings.Repeat("(", 300) +
			"1" +
			strings.Repeat(")", 300),
	)

	result, err := Parse(source, "depth.sic")

	var d *Diagnostic

	if result != nil ||
		!errors.As(err, &d) ||
		d.Code != ParserLimit {
		t.Fatalf("depth guard failed: %v", err)
	}
}

func TestCanonicalParserSemanticBoundary(t *testing.T) {
	// An unresolved binding is grammatically recognizable.
	// Its rejection belongs to semantic validation.
	result := mustParse(
		t,
		manuscriptWith("undeclared BECOMES 10"),
	)

	if result.Works[0].Body[0].Kind != Mutation {
		t.Fatal("structural mutation was not recognized")
	}
}

func FuzzCanonicalParser(f *testing.F) {
	f.Add(firstLight)
	f.Add(manuscriptWith("SAY: 1"))
	f.Add("")
	f.Add("LET SIGIL x BE 1")
	f.Add("\xff")

	f.Fuzz(func(t *testing.T, source string) {
		result, err := Parse(source, "fuzz.sic")

		if err != nil && result != nil {
			t.Fatal("partial manuscript on failure")
		}

		if err == nil && result == nil {
			t.Fatal("missing manuscript on success")
		}

		if err != nil {
			var d *Diagnostic

			if !errors.As(err, &d) {
				t.Fatalf("unexpected error type: %v", err)
			}
		}
	})
}

func BenchmarkCanonicalFirstLightParser(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(firstLight)))

	for i := 0; i < b.N; i++ {
		if _, err := Parse(firstLight, "FirstLight.sic"); err != nil {
			b.Fatal(err)
		}
	}
}
