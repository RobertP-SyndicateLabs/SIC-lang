package canonical

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func mustLex(t *testing.T, source string) []Token {
	t.Helper()

	tokens, err := Lex(source, "fixture.sic")

	if err != nil {
		t.Fatal(err)
	}

	return tokens
}

func TestCanonicalVocabulary(t *testing.T) {
	source := "sigil capacity Be 120"
	tokens := mustLex(t, source)

	expected := []Kind{
		Keyword,
		Identifier,
		Keyword,
		Integer,
		EOF,
	}

	var actual []Kind

	for _, token := range tokens {
		actual = append(actual, token.Kind)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected kinds: %v", actual)
	}

	if tokens[0].Lexeme != "sigil" ||
		tokens[0].Value != "SIGIL" ||
		tokens[2].Value != "BE" {

		t.Fatal("keyword normalization failed")
	}
}

func TestCanonicalIdentifierIdentity(t *testing.T) {
	tokens := mustLex(
		t,
		"capacity Capacity CAPACITY _core core_2",
	)

	expected := []string{
		"capacity",
		"Capacity",
		"CAPACITY",
		"_core",
		"core_2",
	}

	for i, value := range expected {
		if tokens[i].Kind != Identifier ||
			tokens[i].Value != value {

			t.Fatalf(
				"identifier changed: %+v",
				tokens[i],
			)
		}
	}
}

func TestCanonicalLegacyVocabularyBoundary(
	t *testing.T,
) {
	source := "LET IF ELSE ENDWORK ENTANGLE"
	tokens := mustLex(t, source)

	for _, token := range tokens[:len(tokens)-1] {
		if token.Kind != Identifier {
			t.Fatalf(
				"legacy word promoted to keyword: %v",
				token,
			)
		}
	}

	// Rejection as instructions belongs to parser
	// qualification, not lexical qualification.
}

func TestCanonicalLiteraryComparison(t *testing.T) {
	tokens := mustLex(
		t,
		"DISCERN reserve IS AT LEAST 10:",
	)

	expected := []string{
		"DISCERN", "reserve", "IS",
		"AT", "LEAST", "10", ":", "",
	}

	for i, value := range expected {
		if tokens[i].Value != value {
			t.Fatalf("token %d: %+v", i, tokens[i])
		}
	}

	if len(tokens) != len(expected) {
		t.Fatalf("unexpected token count: %d", len(tokens))
	}
}

func TestCanonicalOperators(t *testing.T) {
	tokens := mustLex(
		t,
		"+ - * / % == != > < >= <= ( ) : , .",
	)

	expected := []Kind{
		Plus, Minus, Star, Slash, Percent,
		Equal, NotEqual, Greater, Less,
		GreaterEq, LessEq,
		LParen, RParen, Colon, Comma,
		Period, EOF,
	}

	var actual []Kind

	for _, token := range tokens {
		actual = append(actual, token.Kind)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected operators: %v", actual)
	}
}

func TestCanonicalUnicodeText(t *testing.T) {
	source := `SAY: "SIC — λ 世界"`
	tokens := mustLex(t, source)

	if tokens[2].Kind != Text ||
		tokens[2].Value != "SIC — λ 世界" {

		t.Fatalf("TEXT changed: %+v", tokens[2])
	}

	if tokens[2].Lexeme != `"SIC — λ 世界"` {
		t.Fatal("source spelling lost")
	}
}

func TestCanonicalEscapes(t *testing.T) {
	tokens := mustLex(
		t,
		`"\n\r\t\"\\",
`,
	)

	if tokens[0].Value != "\n\r\t\"\\" {
		t.Fatalf(
			"escape result: %q",
			tokens[0].Value,
		)
	}
}

func TestCanonicalExpandedIntegerLexeme(t *testing.T) {
	literal := strings.Repeat("9", 19729)

	tokens := mustLex(t, literal)

	if tokens[0].Kind != Integer ||
		tokens[0].Value != literal {

		t.Fatal("expanded integer lexeme changed")
	}
}

func TestCanonicalUnaryMinus(t *testing.T) {
	tokens := mustLex(t, "-120")

	if tokens[0].Kind != Minus ||
		tokens[1].Kind != Integer ||
		tokens[1].Value != "120" {

		t.Fatal("unary token boundary failed")
	}
}

func TestCanonicalCommentAndDivision(t *testing.T) {
	tokens := mustLex(
		t,
		"120 / 3 // explanation\nSAY: 40",
	)

	expected := []Kind{
		Integer, Slash, Integer, Newline,
		Keyword, Colon, Integer, EOF,
	}

	var actual []Kind

	for _, token := range tokens {
		actual = append(actual, token.Kind)
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected tokens: %v", actual)
	}
}

func TestCanonicalNewlineNormalization(t *testing.T) {
	lf := mustLex(t, "SIGIL x BE 1\nSAY: x\n")
	crlf := mustLex(t, "SIGIL x BE 1\r\nSAY: x\r\n")

	if len(lf) != len(crlf) {
		t.Fatal("newline token count differs")
	}

	for i := range lf {
		if lf[i].Kind != crlf[i].Kind ||
			lf[i].Value != crlf[i].Value ||
			lf[i].Span.Start.Line !=
				crlf[i].Span.Start.Line ||
			lf[i].Span.Start.Column !=
				crlf[i].Span.Start.Column {

			t.Fatalf("newline difference at %d", i)
		}
	}

	if crlf[4].Lexeme != "\r\n" {
		t.Fatal("original CRLF spelling lost")
	}
}

func TestCanonicalUnicodeSourceSpans(t *testing.T) {
	tokens := mustLex(t, `"λ" x`)

	want := Span{
		Start: Position{
			Offset: 5,
			Line:   1,
			Column: 5,
		},
		End: Position{
			Offset: 6,
			Line:   1,
			Column: 6,
		},
	}

	if tokens[1].Span != want {
		t.Fatalf(
			"span: %+v; expected %+v",
			tokens[1].Span,
			want,
		)
	}
}

func TestCanonicalEOF(t *testing.T) {
	tokens := mustLex(t, "")

	if len(tokens) != 1 ||
		tokens[0].Kind != EOF ||
		tokens[0].Span.Start != initialPosition() {

		t.Fatal("empty-source EOF incorrect")
	}

	tokens = mustLex(t, "// comment at EOF")

	if len(tokens) != 1 || tokens[0].Kind != EOF {
		t.Fatal("comment-at-EOF incorrect")
	}
}

func TestCanonicalLexicalRejections(t *testing.T) {
	cases := []struct {
		name   string
		source string
		code   DiagnosticCode
	}{
		{"invalid UTF8", "\xff", InvalidUTF8},
		{"UTF8 in comment", "// \xff", InvalidUTF8},
		{"embedded NUL", "a\x00b", EmbeddedNUL},
		{"NUL in comment", "//\x00", EmbeddedNUL},
		{"NUL in TEXT", "\"\x00\"", EmbeddedNUL},
		{"bare CR", "a\rb", InvalidNewline},
		{"CR in comment", "// a\r", InvalidNewline},
		{"control character", "\x01", InvalidControl},
		{"illegal symbol", "@", IllegalCharacter},
		{"legacy assignment", "=", IllegalCharacter},
		{"standalone bang", "!", IllegalCharacter},
		{"Unicode identifier", "λ", IllegalCharacter},
		{"Unicode digit", "١", IllegalCharacter},
		{"unterminated TEXT", `"abc`, UnterminatedText},
		{"TEXT newline", "\"a\nb\"", UnterminatedText},
		{"unknown escape", `"\q"`, InvalidEscape},
		{"escaped newline", "\"a\\\nb\"", InvalidEscape},
		{"UTF8 BOM", "\uFEFF", IllegalCharacter},
		{"legacy reference", "$name", IllegalCharacter},
		{"semicolon", ";", IllegalCharacter},
		{"braces", "{}", IllegalCharacter},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := Lex(
				tc.source,
				"invalid.sic",
			)

			if err == nil || tokens != nil {
				t.Fatal("invalid source accepted")
			}

			var d *Diagnostic

			if !errors.As(err, &d) {
				t.Fatalf("wrong error type: %v", err)
			}

			if d.Code != tc.code {
				t.Fatalf(
					"code %s; expected %s",
					d.Code,
					tc.code,
				)
			}
		})
	}
}

func TestCanonicalDiagnosticPosition(t *testing.T) {
	tokens, err := Lex(
		"SAY: \"λ\"\n  @",
		"position.sic",
	)

	if err == nil || tokens != nil {
		t.Fatal("invalid character accepted")
	}

	var d *Diagnostic

	if !errors.As(err, &d) {
		t.Fatal("missing structured diagnostic")
	}

	if d.Span.Start.Line != 2 ||
		d.Span.Start.Column != 3 ||
		d.Span.Start.Offset != 12 {

		t.Fatalf("wrong location: %+v", d.Span)
	}
}

const firstLight = `
LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL FirstLight.
MODE CHANT.
PROFILE CIVIL.

// Determine the available reserve.

WORK Calibrate
    WITH SIGIL capacity AS INTEGER,
         SIGIL demand AS INTEGER
    MUST YIELD INTEGER:

    BESTOW capacity - demand

CEASE WORK.

WORK MAIN:

    SIGIL capacity BE 120
    SIGIL demand BE 85

    SUMMON WORK Calibrate
        WITH SIGIL capacity, SIGIL demand
        TO YIELD SIGIL reserve

    DISCERN reserve IS AT LEAST 10:

        SAY: "The core is stable."
        SAY: reserve

    OTHERWISE:

        RAISE OMEN "insufficient_capacity"

    CEASE DISCERN

CEASE WORK.
`

func TestCanonicalFirstLightLexical(t *testing.T) {
	tokens := mustLex(t, firstLight)

	if tokens[len(tokens)-1].Kind != EOF {
		t.Fatal("missing EOF")
	}

	for _, token := range tokens {
		start := token.Span.Start.Offset
		end := token.Span.End.Offset

		if firstLight[start:end] != token.Lexeme {
			t.Fatal("source span fidelity failure")
		}
	}
}

func FuzzCanonicalLexer(f *testing.F) {
	f.Add(firstLight)
	f.Add("")
	f.Add("\xff")
	f.Add("SIGIL x BE 120")
	f.Add(`SAY: "λ"`)

	f.Fuzz(func(t *testing.T, source string) {
		tokens, err := Lex(source, "fuzz.sic")

		if err != nil {
			if tokens != nil {
				t.Fatal("partial token stream on error")
			}
			return
		}

		if len(tokens) == 0 ||
			tokens[len(tokens)-1].Kind != EOF {

			t.Fatal("missing EOF")
		}

		previousEnd := 0

		for _, token := range tokens {
			a := token.Span.Start.Offset
			b := token.Span.End.Offset

			if a < previousEnd ||
				b < a ||
				b > len(source) {

				t.Fatalf("invalid span: %+v", token)
			}

			if source[a:b] != token.Lexeme {
				t.Fatal("lexeme fidelity failure")
			}

			if token.Kind != EOF && a == b {
				t.Fatal("empty non-EOF token")
			}

			previousEnd = b
		}
	})
}

func BenchmarkCanonicalFirstLightLexer(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(firstLight)))

	for i := 0; i < b.N; i++ {
		if _, err := Lex(
			firstLight,
			"FirstLight.sic",
		); err != nil {

			b.Fatal(err)
		}
	}
}
