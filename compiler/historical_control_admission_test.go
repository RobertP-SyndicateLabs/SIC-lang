package compiler

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoricalProtectedControlAdmission(t *testing.T) {
	for _, secret := range []string{"0", "120"} {
		for _, expression := range []string{
			"reserve > 100", "SIGIL reserve > 100", "$reserve > 100",
			"100 / reserve > 1", "LENGTH(reserve) > 1",
		} {
			sigils := newSigilTable()
			storeSigilBinding(sigils, "reserve", sigilEntry{raw: secret}, true)
			before := captureSigilBinding(sigils, "reserve")
			lexer := NewLexer(expression, "control.sic")
			var tokens []Token
			for token := lexer.NextToken(); token.Type != TOK_EOF; token = lexer.NextToken() {
				tokens = append(tokens, token)
			}
			_, err := evalBoolExpr(&Program{}, tokens, sigils)
			if !errors.Is(err, errProtectedHistoricalControl) || captureSigilBinding(sigils, "reserve") != before {
				t.Fatalf("nonuniform historical control admission: %v", err)
			}
		}
	}
}

func TestHistoricalProtectedControlManuscript(t *testing.T) {
	for _, secret := range []string{"0", "120"} {
		for _, control := range []string{
			"IF reserve > 100:\nSAY: \"effect\".\nEND.",
			"WHILE reserve > 100:\nSAY: \"effect\".\nENDWHILE.",
		} {
			source := "LANGUAGE \"SIC 1.0\".\nSCROLL governance\nMODE CHANT.\nWORK MAIN WITH SIGIL UNUSED AS TEXT:\nLET INVISIBLE SIGIL reserve BE " + secret + ".\n" + control + "\nENDWORK.\n"
			path := filepath.Join(t.TempDir(), "control.sic")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			output, err := captureRunFileOutput(t, path)
			if !errors.Is(err, errProtectedHistoricalControl) || output != "" {
				t.Fatalf("historical protected control escaped: %v %q", err, output)
			}
		}
	}
}

func TestHistoricalProtectedControlPublicPreservation(t *testing.T) {
	sigils := newSigilTable()
	storeSigilBinding(sigils, "reserve", sigilEntry{raw: "120"}, false)
	storeSigilBinding(sigils, "other", sigilEntry{raw: "0"}, true)
	for _, expression := range []string{"reserve > 100", "SIGIL reserve > 100", "$reserve > 100", "\"other\" == \"other\""} {
		lexer := NewLexer(expression, "control.sic")
		var tokens []Token
		for token := lexer.NextToken(); token.Type != TOK_EOF; token = lexer.NextToken() {
			tokens = append(tokens, token)
		}
		got, err := evalBoolExpr(&Program{}, tokens, sigils)
		if err != nil || !got {
			t.Fatalf("public historical condition changed: %v %v", got, err)
		}
	}
}
