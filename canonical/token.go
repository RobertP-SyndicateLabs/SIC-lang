package canonical

import "strings"

// Kind identifies a lexical classification.
// Multiword grammar is interpreted by the parser.
type Kind string

const (
	EOF        Kind = "EOF"
	Newline    Kind = "NEWLINE"
	Identifier Kind = "IDENTIFIER"
	Keyword    Kind = "KEYWORD"
	Integer    Kind = "INTEGER_LITERAL"
	Text       Kind = "TEXT_LITERAL"

	Period Kind = "."
	Colon  Kind = ":"
	Comma  Kind = ","
	LParen Kind = "("
	RParen Kind = ")"

	Plus    Kind = "+"
	Minus   Kind = "-"
	Star    Kind = "*"
	Slash   Kind = "/"
	Percent Kind = "%"

	Equal     Kind = "=="
	NotEqual  Kind = "!="
	Greater   Kind = ">"
	Less      Kind = "<"
	GreaterEq Kind = ">="
	LessEq    Kind = "<="
)

// Position uses a zero-based byte offset and
// one-based line and Unicode code-point column.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Span is end-exclusive.
type Span struct {
	Start Position
	End   Position
}

// Token preserves the original source lexeme.
// Value contains normalized keyword spelling,
// decoded TEXT or the original literal/reference.
type Token struct {
	Kind   Kind
	Lexeme string
	Value  string
	Span   Span
}

var keywords = func() map[string]struct{} {
	words := `
        LANGUAGE GRAMMAR CANONICAL SCROLL
        MODE CHANT PROFILE CIVIL

        SIGIL BE AS SET TO INVISIBLE EPHEMERAL

        WORK SUMMON WITH MUST YIELD BESTOW SEALED SEAL BY

        DISCERN OTHERWISE REPEAT WHILE CEASE CHAMBER CLAIM CORE RELEASE

        IS EQUALS DOES NOT EQUAL
        GREATER LESS THAN AT LEAST MOST
        AND OR

        INTEGER TEXT BOOLEAN TRUE FALSE

        SAY RAISE OMEN FALLS RUIN WEAVE CHOIR
        ALTAR ROUTE ANSWER GET POST PUT DELETE SUSTAIN
    `

	result := make(map[string]struct{})

	for _, word := range strings.Fields(words) {
		result[word] = struct{}{}
	}

	return result
}()

// IsKeyword recognizes the bounded C1 vocabulary.
// Identifier identity is not normalized.
func IsKeyword(word string) bool {
	if len(word) == 0 {
		return false
	}

	for i := 0; i < len(word); i++ {
		if word[i] >= 128 {
			return false
		}
	}

	_, ok := keywords[strings.ToUpper(word)]
	return ok
}
