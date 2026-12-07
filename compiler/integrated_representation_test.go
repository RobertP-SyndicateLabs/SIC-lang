package compiler

import (
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const integratedIncrementWork = `
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    SEND BACK SIGIL ARG.
ENDWORK.
`

func integratedExpected(t *testing.T, raw string, delta int64) string {
	t.Helper()

	n, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		t.Fatal("invalid independent reference integer")
	}

	return n.Add(n, big.NewInt(delta)).String()
}

func integratedAssertCanonical(t *testing.T, sigils sigilTable, name, want string) {
	t.Helper()

	entry, ok := captureSigilEntry(sigils, name)
	if !ok || entry.canonical == nil || entry.raw != "" {
		t.Fatalf("canonical representation missing: %s", name)
	}

	value, ok := lookupRetainedSigilInteger(sigils, name)
	if !ok {
		t.Fatalf("canonical INTEGER missing: %s", name)
	}

	expected := contextualInteger(t, want)

	if value.cmp(expected) != 0 {
		t.Fatalf("exact INTEGER mismatch: %s", name)
	}

	if entry.text() != want {
		t.Fatalf("external realization mismatch: %s", name)
	}
}

func TestIntegratedRepresentationExpressionBoundary(t *testing.T) {
	cases := []struct {
		name   string
		tokens []Token
		want   string
		fails  bool
	}{
		{"Absent", nil, "", false},
		{"Delimiter", []Token{
			{Type: TOK_DOT, Lexeme: "."},
			{Type: TOK_FOR, Lexeme: "FOR"},
		}, "", false},
		{"ForOnly", []Token{
			{Type: TOK_FOR, Lexeme: "FOR"},
		}, "", true},
		{"SecondsOnly", []Token{
			{Type: TOK_SECONDS, Lexeme: "SECONDS"},
		}, "", true},
		{"Both", []Token{
			{Type: TOK_FOR, Lexeme: "FOR"},
			{Type: TOK_SECONDS, Lexeme: "SECONDS"},
		}, "", true},
		{"BeforeDelimiter", []Token{
			{Type: TOK_FOR, Lexeme: "FOR"},
			{Type: TOK_DOT, Lexeme: "."},
		}, "", true},
		{"EmptyLiteral", []Token{
			{Type: TOK_STRING, Lexeme: ""},
		}, "", false},
		{"NormalizedValue", []Token{
			{Type: TOK_FOR, Lexeme: "FOR"},
			{Type: TOK_STRING, Lexeme: "value"},
			{Type: TOK_SECONDS, Lexeme: "SECONDS"},
		}, "value", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := newSigilTable()
			prog := &Program{}

			got, tainted, err := evalStringExprTainted(
				prog, tc.tokens, env,
			)

			raw, rawErr := evalStringExpr(
				prog, tc.tokens, env,
			)

			entry, assignmentTaint, assignmentErr :=
				evalAssignmentInitializer(
					prog, tc.tokens, env,
				)

			if tc.fails {
				for _, failure := range []error{
					err, rawErr, assignmentErr,
				} {
					if failure == nil ||
						failure.Error() != "unexpected end of expression" {
						t.Fatalf("semantic failure lost: %v", failure)
					}
				}
				return
			}

			if err != nil || rawErr != nil || assignmentErr != nil {
				t.Fatalf("valid expression rejected: %v %v %v",
					err, rawErr, assignmentErr)
			}

			if got != tc.want || raw != tc.want ||
				entry.raw != tc.want ||
				entry.canonical != nil ||
				tainted || assignmentTaint {
				t.Fatal("valid expression behavior changed")
			}
		})
	}
}

func TestIntegratedRepresentationFailedBoundaryCommit(t *testing.T) {
	cases := []struct {
		name   string
		prefix []Token
	}{
		{"Let", []Token{
			{Type: TOK_LET, Lexeme: "LET"},
		}},
		{"LetEphemeral", []Token{
			{Type: TOK_LET, Lexeme: "LET"},
			{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
		}},
		{"Ephemeral", []Token{
			{Type: TOK_EPHEMERAL, Lexeme: "EPHEMERAL"},
		}},
		{"Invisible", []Token{
			{Type: TOK_INVISIBLE, Lexeme: "INVISIBLE"},
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, protected := range []bool{false, true} {
				env := newSigilTable()
				original := contextualSeed(
					t, env, "RESULT", "9007199254740993",
				)

				if protected {
					markInvisibleSigil(env, "RESULT")
				}

				marker, markerExists := captureSigilEntry(
					env, sicInvisibleMetaPrefix+"RESULT",
				)

				tokens := assignmentRepresentationTokens(
					tc.prefix,
					[]Token{{Type: TOK_FOR, Lexeme: "FOR"}},
				)

				scope := make(ephemeralScope)
				prog := &Program{}
				var err error

				switch tc.prefix[0].Type {
				case TOK_LET:
					_, err = execLet(
						prog, tokens, 0, env, scope,
					)
				case TOK_EPHEMERAL:
					_, _, err = execEphemeralSigil(
						prog, tokens, 0, env, scope,
					)
				case TOK_INVISIBLE:
					_, _, err = execInvisibleSigil(
						prog, tokens, 0, env,
					)
				}

				if err == nil ||
					err.Error() != "unexpected end of expression" {
					t.Fatalf("invalid assignment accepted: %v", err)
				}

				contextualAssertIdentity(
					t, env, "RESULT", original,
				)

				gotMarker, gotExists := captureSigilEntry(
					env, sicInvisibleMetaPrefix+"RESULT",
				)

				if gotMarker != marker ||
					gotExists != markerExists ||
					isInvisibleSigil(env, "RESULT") != protected {
					t.Fatal("failed assignment altered classification")
				}

				if len(scope) != 0 {
					t.Fatal("failed assignment captured lifetime state")
				}
			}
		})
	}
}

func TestIntegratedRepresentationEvolvingInteger(t *testing.T) {
	for _, raw := range []string{
		"41",
		"9007199254740993",
		"9223372036854775807",
		strings.Repeat("9", 2048),
	} {
		t.Run("Digits"+big.NewInt(int64(len(raw))).String(),
			func(t *testing.T) {
				env := newSigilTable()
				original := contextualSeed(t, env, "VALUE", raw)

				body := `
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
`

				for i := 0; i < 15; i++ {
					body += `
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL RESULT.
`
				}

				body += `
    ARCWORK:
        RAISE SIGIL RESULT BY 1.
    ENDARCWORK.
    SEND BACK SIGIL RESULT.
`

				got, err := runReturnInvocationSource(
					t, body, integratedIncrementWork, env,
				)

				want := integratedExpected(t, raw, 17)

				if err != nil || got != want {
					t.Fatalf("integrated computation failed: %v", err)
				}

				integratedAssertCanonical(
					t, env, "RESULT", want,
				)

				contextualAssertIdentity(
					t, env, "VALUE", original,
				)
			})
	}
}

func TestIntegratedRepresentationConfidentialChain(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, env, "VALUE", raw)

	got, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL PRIVATE BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ARCWORK:
        RAISE SIGIL PRIVATE BY 1.
    ENDARCWORK.
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL PRIVATE.
    SEND BACK SIGIL PRIVATE.
`, integratedIncrementWork, env)

	if err != nil || got != sicRedacted {
		t.Fatalf("confidential execution failed: %v", err)
	}

	integratedAssertCanonical(
		t, env, "PRIVATE", integratedExpected(t, raw, 2),
	)

	if !isInvisibleSigil(env, "PRIVATE") {
		t.Fatal("canonical arithmetic lost classification")
	}

	contextualAssertIdentity(
		t, env, "RESULT", sigilEntry{raw: sicRedacted},
	)

	contextualAssertIdentity(
		t, env, "VALUE", original,
	)
}

func TestIntegratedRepresentationRecoveryChain(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, env, "VALUE", raw)

	got, err := runReturnInvocationSource(t, `
    OMEN "candidate_failure":
        EPHEMERAL SIGIL VALUE BE SUMMON WORK CHILD WITH SIGIL VALUE.
        ARCWORK:
            RAISE SIGIL VALUE BY 1.
        ENDARCWORK.
        LET SIGIL OBSERVED BE SUMMON WORK CHILD WITH SIGIL VALUE.
        RAISE OMEN "candidate_failure".
    FALLS_TO_RUIN:
        LET SIGIL RECOVERED BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ENDOMEN.
    SEND BACK SIGIL RECOVERED.
`, integratedIncrementWork, env)

	want := integratedExpected(t, raw, 1)

	if err != nil || got != want {
		t.Fatalf("integrated recovery failed: %v", err)
	}

	contextualAssertIdentity(t, env, "VALUE", original)

	integratedAssertCanonical(
		t, env, "OBSERVED", integratedExpected(t, raw, 3),
	)

	integratedAssertCanonical(
		t, env, "RECOVERED", want,
	)
}

func TestIntegratedRepresentationChoirChain(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, env, "VALUE", raw)
	predecessor := contextualSeed(t, env, "TARGET", "17")
	writeSigilEntry(env, "CHOIR_WORKERS", "2")

	got, err := runReturnInvocationSource(t, `
    CHOIR:
        SUMMON WORK CHILD WITH SIGIL VALUE.
        SUMMON WORK CHILD WITH SIGIL VALUE.
    BIND_CHANT:
        EPHEMERAL SIGIL TARGET BE SUMMON WORK CHILD WITH SIGIL VALUE.
        ARCWORK:
            RAISE SIGIL TARGET BY 1.
        ENDARCWORK.
    ENDCHOIR.
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL TARGET.
    SEND BACK SIGIL RESULT.
`, integratedIncrementWork, env)

	want := integratedExpected(t, raw, 3)

	if err != nil || got != want {
		t.Fatalf("integrated CHOIR execution failed: %v", err)
	}

	contextualAssertIdentity(t, env, "VALUE", original)
	contextualAssertIdentity(t, env, "TARGET", predecessor)
	integratedAssertCanonical(t, env, "RESULT", want)
}

func TestIntegratedRepresentationFailedInvocation(t *testing.T) {
	env := newSigilTable()
	original := contextualSeed(
		t, env, "RESULT", "9007199254740993",
	)
	input := contextualSeed(
		t, env, "VALUE", strings.Repeat("9", 2048),
	)

	markInvisibleSigil(env, "RESULT")

	marker, _ := captureSigilEntry(
		env, sicInvisibleMetaPrefix+"RESULT",
	)

	_, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    RAISE OMEN "candidate_failure".
    SEND BACK SIGIL ARG.
ENDWORK.
`, env)

	if err == nil {
		t.Fatal("failed invocation succeeded")
	}

	contextualAssertIdentity(t, env, "RESULT", original)
	contextualAssertIdentity(t, env, "VALUE", input)
	contextualAssertIdentity(
		t, env, sicInvisibleMetaPrefix+"RESULT", marker,
	)
}

func TestIntegratedRepresentationAltarChain(t *testing.T) {
	env := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, env, "VALUE", raw)

	mux := registerReturnAltar(t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		integratedIncrementWork+`
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ARCWORK:
        RAISE SIGIL RESULT BY 1.
    ENDARCWORK.
    SEND BACK SIGIL RESULT.
ENDWORK.
`, env)

	want := integratedExpected(t, raw, 2) + "\n"

	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, httptest.NewRequest(
			http.MethodGet, "/probe", nil,
		))

		if rec.Code != 200 || rec.Body.String() != want {
			t.Fatal("integrated HTTP realization failed")
		}

		contextualAssertIdentity(t, env, "VALUE", original)

		if _, ok := captureSigilEntry(env, "RESULT"); ok {
			t.Fatal("request-local result escaped")
		}
	}
}
