package canonical

import (
	"errors"
	"testing"
)

const altarTestHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL NetworkQualification.
MODE CHANT.
PROFILE CIVIL.

`

func altarTestSource(body, additional string) string {
	return altarTestHeader +
		"WORK MAIN:\n" +
		body +
		"\nCEASE WORK.\n" +
		additional
}

const altarTestWorker = `
WORK Observe MUST YIELD TEXT:
    BESTOW "STABLE"
CEASE WORK.
`

func TestCanonicalAltarStructure(t *testing.T) {
	source := altarTestSource(
		`ALTAR AT "127.0.0.1:15080":
    ROUTE GET "/health" TO ANSWER "ALIVE"
    ROUTE GET "/integrity" TO WORK Observe
CEASE ALTAR`,
		altarTestWorker,
	)

	manuscript, err := Parse(
		source, "network.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(manuscript.Works) != 2 {
		t.Fatal("unexpected WORK count")
	}

	body := manuscript.Works[0].Body

	if len(body) != 1 ||
		body[0].Kind != AltarBlock ||
		body[0].Altar == nil {
		t.Fatal("ALTAR representation missing")
	}

	declaration := body[0].Altar

	if declaration.Address != "127.0.0.1:15080" ||
		len(declaration.Routes) != 2 {
		t.Fatal("incorrect service representation")
	}

	first := declaration.Routes[0]
	second := declaration.Routes[1]

	if first.Method != "GET" ||
		first.Path != "/health" ||
		first.Answer == nil ||
		first.Answer.Kind != TextExpression ||
		first.Answer.Value != "ALIVE" ||
		first.Work != "" {
		t.Fatal("incorrect inline ANSWER")
	}

	if second.Method != "GET" ||
		second.Path != "/integrity" ||
		second.Work != "Observe" ||
		second.Answer != nil {
		t.Fatal("incorrect WORK destination")
	}

	if declaration.Span.Start.Line <= 0 ||
		declaration.Span.End.Line <=
			declaration.Span.Start.Line {
		t.Fatal("incorrect service source span")
	}
}

func TestCanonicalAltarGrammarRejections(t *testing.T) {
	cases := map[string]string{
		"MissingAddress": `ALTAR AT:
ROUTE GET "/" TO ANSWER "OK"
CEASE ALTAR`,

		"EmptyService": `ALTAR AT "127.0.0.1:0":
CEASE ALTAR`,

		"UnsupportedMethod": `ALTAR AT "127.0.0.1:0":
ROUTE HEAD "/" TO ANSWER "OK"
CEASE ALTAR`,

		"MissingDestination": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO
CEASE ALTAR`,

		"WrongClosure": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO ANSWER "OK"
CEASE CHAMBER`,

		"HistoricalClosure": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO ANSWER "OK"
ENDALTAR`,

		"LegacyResponse": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO SEND BACK "OK"
CEASE ALTAR`,

		"UnquotedPath": `ALTAR AT "127.0.0.1:0":
ROUTE GET /health TO ANSWER "OK"
CEASE ALTAR`,

		"InstructionPeriod": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO ANSWER "OK".
CEASE ALTAR`,

		"DoubleDestination": `ALTAR AT "127.0.0.1:0":
ROUTE GET "/" TO ANSWER "OK" TO WORK Observe
CEASE ALTAR`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			manuscript, err := Parse(
				altarTestSource(body, altarTestWorker),
				name+".sic",
			)

			if err == nil || manuscript != nil {
				t.Fatal("invalid grammar accepted")
			}
		})
	}
}

func TestCanonicalAltarSemanticAcceptance(t *testing.T) {
	body := `SIGIL reading AS TEXT BE "VISIBLE"

ALTAR AT "127.0.0.1:0":
    ROUTE GET "/health" TO ANSWER reading
    ROUTE GET "/integrity" TO WORK Observe
    ROUTE POST "/integrity" TO ANSWER "ACCEPTED"
    ROUTE PUT "/integrity" TO ANSWER "UPDATED"
    ROUTE DELETE "/integrity" TO ANSWER "REMOVED"
CEASE ALTAR`

	manuscript, err := Check(
		altarTestSource(body, altarTestWorker),
		"valid_altar.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	if manuscript == nil {
		t.Fatal("validated manuscript missing")
	}
}

func TestCanonicalAltarSemanticRejections(t *testing.T) {
	cases := []struct {
		name    string
		address string
		routes  string
		works   string
		code    DiagnosticCode
	}{
		{
			"InvalidPort", "127.0.0.1:65536",
			`ROUTE GET "/" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"NegativePort", "127.0.0.1:-1",
			`ROUTE GET "/" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"MissingPort", "127.0.0.1",
			`ROUTE GET "/" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"MissingHost", ":15080",
			`ROUTE GET "/" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"RelativePath", "127.0.0.1:0",
			`ROUTE GET "health" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"QueryInPath", "127.0.0.1:0",
			`ROUTE GET "/health?x=1" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"PatternPath", "127.0.0.1:0",
			`ROUTE GET "/{name}" TO ANSWER "OK"`,
			"", InvalidAltar,
		},
		{
			"DuplicateRoute", "127.0.0.1:0",
			`ROUTE GET "/" TO ANSWER "A"
ROUTE GET "/" TO ANSWER "B"`,
			"", InvalidAltar,
		},
		{
			"UnknownWork", "127.0.0.1:0",
			`ROUTE GET "/" TO WORK Missing`,
			"", UnknownWork,
		},
		{
			"MainDestination", "127.0.0.1:0",
			`ROUTE GET "/" TO WORK MAIN`,
			"", InvalidAltar,
		},
		{
			"NonTextAnswer", "127.0.0.1:0",
			`ROUTE GET "/" TO ANSWER 42`,
			"", TypeMismatch,
		},
		{
			"UnboundAnswer", "127.0.0.1:0",
			`ROUTE GET "/" TO ANSWER missing`,
			"", UnboundSigil,
		},
		{
			"ParameterizedWork", "127.0.0.1:0",
			`ROUTE GET "/" TO WORK Observe`,
			`WORK Observe WITH SIGIL input AS TEXT MUST YIELD TEXT:
BESTOW input
CEASE WORK.`,
			InvalidAltar,
		},
		{
			"SealedWork", "127.0.0.1:0",
			`ROUTE GET "/" TO WORK Observe`,
			`WORK Observe SEALED BY "authority" MUST YIELD TEXT:
BESTOW "OK"
CEASE WORK.`,
			InvalidAltar,
		},
		{
			"NonTextWork", "127.0.0.1:0",
			`ROUTE GET "/" TO WORK Observe`,
			`WORK Observe MUST YIELD INTEGER:
BESTOW 42
CEASE WORK.`,
			InvalidAltar,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := `ALTAR AT "` + tc.address +
				`":` + "\n" +
				tc.routes + "\nCEASE ALTAR"

			source := altarTestSource(body, tc.works)
			name := tc.name + ".sic"

			// Prove the specimen is structurally valid
			// before attributing rejection to semantics.
			parsed, err := Parse(source, name)

			if err != nil || parsed == nil {
				t.Fatalf(
					"structural fixture failed: %v",
					err,
				)
			}

			checked, err := Check(source, name)

			if err == nil || checked != nil {
				t.Fatal("invalid semantics accepted")
			}

			var diagnostic *Diagnostic

			if !errors.As(err, &diagnostic) {
				t.Fatalf(
					"unexpected error representation: %v",
					err,
				)
			}

			if diagnostic.Code != tc.code {
				t.Fatalf(
					"diagnostic=%s expected=%s",
					diagnostic.Code, tc.code,
				)
			}
		})
	}
}
