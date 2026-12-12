package canonical

import (
	"errors"
	"strings"
	"testing"
)

func TestCanonicalDrawingUponSemanticContracts(t *testing.T) {
	const declaration = "WORK Assess DRAWING UPON SIGIL capacity AS INTEGER:\n"
	const caller = "SIGIL capacity BE 120\n"
	const call = "SUMMON WORK Assess DRAWING UPON SIGIL capacity"
	cases := []struct {
		name    string
		work    string
		main    string
		code    DiagnosticCode
		message string
	}{
		{"Valid", declaration + "SAY: capacity", caller + call, "", ""},
		{"Missing", declaration + "SAY: capacity", caller + "SUMMON WORK Assess", InvalidArity, "context selection count"},
		{"Extra", declaration + "SAY: capacity", caller + "SIGIL other BE 1\n" + call + ", SIGIL other", InvalidArity, "context selection count"},
		{"WrongName", declaration + "SAY: capacity", "SIGIL other BE 1\nSUMMON WORK Assess DRAWING UPON SIGIL other", InvalidSemanticNode, "undeclared or duplicate"},
		{"Unbound", declaration + "SAY: capacity", call, UnboundSigil, "established SIGIL"},
		{"WrongType", declaration + "SAY: capacity", "SIGIL capacity BE \"120\"\n" + call, TypeMismatch, "expected INTEGER"},
		{"Mutation", declaration + "capacity BECOMES 1", caller + call, InvalidSemanticNode, "read-only"},
		{"NestedMutation", declaration + "DISCERN TRUE:\ncapacity BECOMES 1\nCEASE DISCERN", caller + call, InvalidSemanticNode, "read-only"},
		{"TemporaryReplacement", declaration + "EPHEMERAL SIGIL capacity BE 1", caller + call, DuplicateBinding, "cannot be replaced"},
		{"ParameterCollision", "WORK Assess WITH SIGIL capacity AS INTEGER DRAWING UPON SIGIL capacity AS INTEGER:\nSAY: capacity", caller + call, DuplicateBinding, "binding already exists"},
		{"DuplicateDeclaration", "WORK Assess DRAWING UPON SIGIL capacity AS INTEGER, SIGIL capacity AS INTEGER:\nSAY: capacity", caller + call, DuplicateBinding, "binding already exists"},
		{"DuplicateSelection", "WORK Assess DRAWING UPON SIGIL capacity AS INTEGER, SIGIL other AS INTEGER:\nSAY: capacity", caller + call + ", SIGIL capacity", InvalidSemanticNode, "undeclared or duplicate"},
		{"UnrelatedContext", declaration + "SAY: other", caller + "SIGIL other BE 1\n" + call, UnboundSigil, "established SIGIL"},
		{"DerivedLocal", declaration + "SIGIL local BE capacity\nlocal BECOMES local + 1\nSAY: local", caller + call, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := parserHeader + tc.work + "\nCEASE WORK.\nWORK MAIN:\n" + tc.main + "\nCEASE WORK.\n"
			m, err := Check(source, "context-contract.sic")
			if tc.code == "" {
				if err != nil || m == nil {
					t.Fatalf("valid contextual contract rejected: %v", err)
				}
				return
			}
			var diagnostic *Diagnostic
			if m != nil || !errors.As(err, &diagnostic) ||
				diagnostic.Code != tc.code || !strings.Contains(diagnostic.Message, tc.message) {
				t.Fatalf("expected %s / %q, got %v", tc.code, tc.message, err)
			}
		})
	}
}

func TestCanonicalDrawingUponMainRejection(t *testing.T) {
	source := parserHeader + "WORK MAIN DRAWING UPON SIGIL capacity AS INTEGER:\nSAY: capacity\nCEASE WORK.\n"
	m, err := Check(source, "context-main.sic")
	var diagnostic *Diagnostic
	if m != nil || !errors.As(err, &diagnostic) || diagnostic.Code != InvalidEntryPoint {
		t.Fatalf("expected invalid MAIN context, got %v", err)
	}
}
