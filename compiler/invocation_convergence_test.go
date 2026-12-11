package compiler

import "testing"

func TestInvocationAuthorityConvergence(t *testing.T) {
	cases := []struct {
		name      string
		sealed    bool
		declared  string
		presented invocationAuthority
		expected  bool
	}{
		{"UnsealedAbsent", false, "", noInvocationAuthority, true},
		{"UnsealedPresented", false, "", presentedSeal("x"), true},
		{"Exact", true, "alpha", presentedSeal("alpha"), true},
		{"InteriorSpace", true, "a b", presentedSeal("a b"), true},
		{"Absent", true, "alpha", noInvocationAuthority, false},
		{"EmptyInput", true, "alpha", presentedSeal(""), false},
		{"Wrong", true, "alpha", presentedSeal("beta"), false},
		{"Case", true, "alpha", presentedSeal("Alpha"), false},
		{"PaddedInput", true, "alpha", presentedSeal(" alpha "), false},
		{"EmptyDeclaration", true, "", presentedSeal(""), false},
		{"PaddedDeclaration", true, " alpha ", presentedSeal(" alpha "), false},
		{"BlankDeclaration", true, " ", presentedSeal(" "), false},
		{"NotPresented", true, "alpha", invocationAuthority{seal: "alpha"}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			direct := invocationSealAuthorizes(
				tc.sealed, tc.declared, tc.presented,
			)

			historical := sealAuthorizes(
				&WorkDecl{
					Sealed:    tc.sealed,
					SealToken: tc.declared,
				},
				tc.presented,
			)

			if direct != tc.expected ||
				historical != tc.expected {
				t.Fatalf(
					"expected=%v direct=%v historical=%v",
					tc.expected, direct, historical,
				)
			}
		})
	}

	if !sealAuthorizes(nil, noInvocationAuthority) {
		t.Fatal("historical nil contract changed")
	}
}
