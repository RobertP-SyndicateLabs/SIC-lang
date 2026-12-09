package compiler

import (
	"fmt"
	"strings"
)

type manuscriptGrammar uint8

const (
	grammarLegacy manuscriptGrammar = iota
	grammarCanonical
)

// selectManuscriptGrammar recognizes an explicit grammar
// declaration in the manuscript preamble.
//
// This is admission, not full manuscript validation.
// The selected parser remains responsible for recognizing
// and validating the complete source.
//
// Existing lexical recognition distinguishes identifiers
// from comments and quoted computational values.
//
// Selection stops at the first WORK definition. No
// computational body is interpreted during admission.
func selectManuscriptGrammar(
	source, name string,
) (manuscriptGrammar, error) {
	lexer := NewLexer(source, name)

	atBoundary := true

	for {
		token := lexer.NextToken()

		switch token.Type {
		case TOK_EOF, TOK_WORK:
			return grammarLegacy, nil

		case TOK_NEWLINE, TOK_DOT:
			atBoundary = true
			continue
		}

		if atBoundary &&
			token.Type == TOK_IDENT &&
			strings.EqualFold(token.Lexeme, "GRAMMAR") {

			value := lexer.NextToken()

			if value.Type != TOK_IDENT {
				return grammarLegacy, fmt.Errorf(
					"%s:%d:%d: expected grammar identifier",
					name, token.Line, token.Column,
				)
			}

			if !strings.EqualFold(
				value.Lexeme, "CANONICAL",
			) {
				return grammarLegacy, fmt.Errorf(
					"%s:%d:%d: unsupported grammar %q",
					name, value.Line, value.Column,
					value.Lexeme,
				)
			}

			// The canonical parser validates the declaration's
			// punctuation, placement and remaining header.
			// Its failure must never select legacy execution.
			return grammarCanonical, nil
		}

		atBoundary = false
	}
}
