package compiler

import (
	"errors"
	"testing"
)

func TestHistoricalProtectedArithmeticAdmission(t *testing.T) {
	for _, secret := range []string{"0", "50", "120"} {
		for _, expression := range []string{
			"100 / (secret - 120)", "100 % (secret - 120)",
			"100 / ($secret - 120)", "100 % (SIGIL secret - 120)",
			"secret / 2", "secret % 2",
		} {
			env := newSigilTable()
			storeSigilBinding(env, "secret", sigilEntry{raw: secret}, true)
			before := captureSigilBinding(env, "secret")
			lexer := NewLexer(expression, "arithmetic.sic")
			var tokens []Token
			for token := lexer.NextToken(); token.Type != TOK_EOF; token = lexer.NextToken() {
				tokens = append(tokens, token)
			}
			for _, policy := range []exprEvalPolicy{exprPolicyLegacy, exprPolicyExactInteger} {
				index := 0
				_, err := parseOrWithPolicy(&Program{}, normalizeExprTokens(tokens), &index, env, policy)
				if !errors.Is(err, errProtectedHistoricalArithmetic) || index != 0 ||
					captureSigilBinding(env, "secret") != before {
					t.Fatalf("nonuniform arithmetic admission: %v", err)
				}
			}
		}
	}
}

func TestHistoricalProtectedArithmeticManuscript(t *testing.T) {
	for _, secret := range []string{"50", "120"} {
		for _, operator := range []string{"/", "%"} {
			env := newSigilTable()
			storeSigilBinding(env, "secret", sigilEntry{raw: secret}, true)
			storeSigilBinding(env, "result", sigilEntry{raw: "previous"}, false)
			before := captureSigilBinding(env, "result")
			source := "LANGUAGE \"SIC 1.0\".\nSCROLL arithmetic_admission\nMODE CHANT.\n" +
				"WORK MAIN WITH SIGIL UNUSED AS TEXT:\n" +
				"LET SIGIL result BE 100 " + operator + " (secret - 120).\n" +
				"SEND BACK result.\nENDWORK.\n"
			parser := NewParser(NewLexer(source, "arithmetic.sic"))
			prog := parser.ParseProgram()
			if len(parser.Errors()) != 0 || len(prog.Works) != 1 || prog.Works[0].Name != "MAIN" {
				t.Fatalf("invalid single-WORK fixture: %v", parser.Errors())
			}
			_, err := execWork(prog, prog.Works[0], env, true)
			if !errors.Is(err, errProtectedHistoricalArithmetic) ||
				captureSigilBinding(env, "result") != before {
				t.Fatalf("arithmetic initializer changed predecessor: %v", err)
			}
		}
	}
}

func TestHistoricalProtectedArithmeticPublicPreservation(t *testing.T) {
	env := newSigilTable()
	storeSigilBinding(env, "secret", sigilEntry{raw: "120"}, true)
	storeSigilBinding(env, "public", sigilEntry{raw: "5"}, false)
	for _, specimen := range []struct{ expression, want string }{
		{"100 / public", "20"},
		{"101 % public", "1"},
		{"secret + 1", "121"},
	} {
		lexer := NewLexer(specimen.expression, "arithmetic.sic")
		var tokens []Token
		for token := lexer.NextToken(); token.Type != TOK_EOF; token = lexer.NextToken() {
			tokens = append(tokens, token)
		}
		got, _, err := evalStringExprTainted(&Program{}, tokens, env)
		if err != nil || got != specimen.want {
			t.Fatalf("existing arithmetic changed: %q %v", got, err)
		}
	}
}
