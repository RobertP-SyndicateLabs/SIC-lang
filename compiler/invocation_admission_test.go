package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func admissionProgram() *Program {
	prog := summonOutcomeProgram(
		summonOutcomeReturnBody("ARG"),
	)
	prog.Works[0].Sealed = true
	prog.Works[0].SealToken = "required"
	return prog
}

func admissionTokens(seal *string) []Token {
	tokens := summonOutcomeTokens()

	if seal != nil {
		tokens = append(
			tokens,
			Token{
				Type:   TOK_SEAL,
				Lexeme: "SEAL",
			},
			Token{
				Type:   TOK_STRING,
				Lexeme: *seal,
			},
		)
	}

	return tokens
}

func TestInvocationAdmissionPrecedence(t *testing.T) {
	correct := "required"
	wrong := "incorrect"
	empty := ""
	padded := " required "

	cases := []struct {
		name      string
		explicit  *string
		delegated invocationAuthority
		permitted bool
	}{
		{
			"Absent",
			nil,
			noInvocationAuthority,
			false,
		},
		{
			"ExplicitCorrect",
			&correct,
			noInvocationAuthority,
			true,
		},
		{
			"ExplicitWrong",
			&wrong,
			noInvocationAuthority,
			false,
		},
		{
			"ExplicitEmpty",
			&empty,
			noInvocationAuthority,
			false,
		},
		{
			"ExplicitPadded",
			&padded,
			noInvocationAuthority,
			false,
		},
		{
			"DelegatedCorrect",
			nil,
			presentedSeal(correct),
			true,
		},
		{
			"DelegatedWrong",
			nil,
			presentedSeal(wrong),
			false,
		},
		{
			"ExplicitOverridesDelegatedDenial",
			&correct,
			presentedSeal(wrong),
			true,
		},
		{
			"ExplicitOverridesDelegatedPermission",
			&wrong,
			presentedSeal(correct),
			false,
		},
		{
			"ExplicitEmptyOverridesDelegation",
			&empty,
			presentedSeal(correct),
			false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newSigilTable()

			writeSigilInteger(
				env,
				"VALUE",
				summonOutcomeInteger(t, "42"),
			)

			before, _ := captureSigilEntry(
				env, "VALUE",
			)

			tokens := admissionTokens(tc.explicit)

			result, consumed, err :=
				evalSummonOutcomeWith(
					admissionProgram(),
					tokens,
					0,
					env,
					tc.delegated,
				)

			if consumed != len(tokens) {
				t.Fatalf(
					"consumed=%d expected=%d",
					consumed,
					len(tokens),
				)
			}

			if tc.permitted {
				if err != nil ||
					!result.returned ||
					result.text() != "42" {

					t.Fatalf(
						"permitted invocation failed: %v",
						err,
					)
				}
			} else {
				omen, ok := err.(*omenError)

				if !ok ||
					omen.name != sicOmenSealedWork {

					t.Fatalf(
						"unexpected refusal: %v",
						err,
					)
				}

				if result.returned {
					t.Fatal(
						"rejected invocation returned a value",
					)
				}
			}

			after, _ := captureSigilEntry(
				env, "VALUE",
			)

			if before != after {
				t.Fatal("caller binding changed")
			}
		})
	}
}

func TestInvocationAdmissionMalformedPrecedence(t *testing.T) {
	cases := []struct {
		name     string
		tokens   []Token
		expected string
	}{
		{
			"MissingArgument",
			summonOutcomeTokens()[:4],
			"missing argument after WITH",
		},
		{
			"MissingSeal",
			append(
				summonOutcomeTokens(),
				Token{Type: TOK_SEAL},
			),
			"missing SEAL value",
		},
		{
			"MissingSealSigil",
			append(
				summonOutcomeTokens(),
				Token{Type: TOK_SEAL},
				Token{Type: TOK_SIGIL},
			),
			"expected SIGIL name after SEAL SIGIL",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, consumed, err :=
				evalSummonOutcomeWith(
					admissionProgram(),
					tc.tokens,
					0,
					newSigilTable(),
					noInvocationAuthority,
				)

			if err == nil ||
				!strings.Contains(
					err.Error(), tc.expected,
				) {
				t.Fatalf(
					"unexpected diagnostic: %v",
					err,
				)
			}

			if consumed != 0 || result.returned {
				t.Fatal(
					"malformed invocation produced an outcome",
				)
			}
		})
	}
}

func BenchmarkInvocationAdmission(b *testing.B) {
	for _, size := range []int{
		0, 16, 256, 4096,
	} {
		for _, allowed := range []bool{
			false, true,
		} {
			b.Run(
				fmt.Sprintf(
					"Bindings%d/Allowed%t",
					size,
					allowed,
				),
				func(b *testing.B) {
					env := newSigilTable()

					for i := 0; i < size; i++ {
						setSigil(
							env,
							fmt.Sprintf("B%d", i),
							"value",
						)
					}

					setSigil(env, "VALUE", "42")

					prog := admissionProgram()

					seal := "incorrect"

					if allowed {
						seal = "required"
					}

					tokens := admissionTokens(&seal)

					b.ReportAllocs()
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						out, consumed, err :=
							evalSummonOutcomeWith(
								prog,
								tokens,
								0,
								env,
								noInvocationAuthority,
							)

						if consumed != len(tokens) {
							b.Fatal(
								"token consumption changed",
							)
						}

						if allowed {
							if err != nil ||
								!out.returned {
								b.Fatal(
									"permitted invocation failed",
								)
							}
						} else {
							omen, ok := err.(*omenError)

							if !ok ||
								omen.name != sicOmenSealedWork ||
								out.returned {

								b.Fatal(
									"invalid refusal",
								)
							}
						}
					}
				},
			)
		}
	}
}
