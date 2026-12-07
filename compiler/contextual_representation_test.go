package compiler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const contextualIdentityWork = `
WORK CHILD WITH SIGIL ARG AS TEXT:
    SEND BACK SIGIL ARG.
ENDWORK.
`

func contextualInteger(t *testing.T, raw string) sicInteger {
	t.Helper()
	value, err := parseInteger(raw)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func contextualSeed(t *testing.T, sigils sigilTable, name, raw string) sigilEntry {
	t.Helper()
	writeSigilInteger(sigils, name, contextualInteger(t, raw))
	entry, ok := captureSigilEntry(sigils, name)
	if !ok || entry.canonical == nil {
		t.Fatal("canonical seed missing")
	}
	return entry
}

func contextualAssertIdentity(t *testing.T, sigils sigilTable, name string, want sigilEntry) {
	t.Helper()
	got, ok := captureSigilEntry(sigils, name)
	if !ok || got != want {
		t.Fatalf("representation identity changed: %s", name)
	}
}

func TestContextualRepresentationInvisibleIdentity(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", strings.Repeat("9", 2048))

	result, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL PRIVATE BE SUMMON WORK CHILD WITH SIGIL VALUE.
    SEND BACK SIGIL PRIVATE.
`, contextualIdentityWork, sigils)

	if err != nil {
		t.Fatal(err)
	}
	contextualAssertIdentity(t, sigils, "PRIVATE", original)
	contextualAssertIdentity(t, sigils, "VALUE", original)

	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("INVISIBLE assignment lost classification")
	}
	if result != sicRedacted {
		t.Fatal("protected canonical result was disclosed")
	}
}

func TestContextualRepresentationInvisibleFailure(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "PRIVATE", "9007199254740993")
	markInvisibleSigil(sigils, "PRIVATE")

	_, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL PRIVATE BE SUMMON WORK CHILD WITH SIGIL UNUSED.
`, `
WORK CHILD WITH SIGIL ARG AS TEXT:
    RAISE OMEN "candidate_failure".
ENDWORK.
`, sigils)

	if err == nil {
		t.Fatal("failed initializer succeeded")
	}

	contextualAssertIdentity(t, sigils, "PRIVATE", original)
	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("failed initializer changed classification")
	}
}

func TestContextualRepresentationInvisibleRaw(t *testing.T) {
	sigils := newSigilTable()
	writeSigilEntry(sigils, "VALUE", "+00042")

	_, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL PRIVATE BE SUMMON WORK CHILD WITH SIGIL VALUE.
`, contextualIdentityWork, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "PRIVATE", sigilEntry{raw: "+00042"})
	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("raw assignment lost classification")
	}
}

func TestContextualRepresentationInvisibleCompound(t *testing.T) {
	sigils := newSigilTable()

	_, err := runReturnInvocationSource(t, `
    INVISIBLE SIGIL PRIVATE BE SUMMON WORK CHILD WITH SIGIL "prefix" + "suffix".
`, contextualIdentityWork, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "PRIVATE", sigilEntry{raw: "prefixsuffix"})
	if !isInvisibleSigil(sigils, "PRIVATE") {
		t.Fatal("compound assignment lost classification")
	}
}

func TestContextualRepresentationNestedLifetime(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", "9007199254740993")
	markInvisibleSigil(sigils, "VALUE")
	marker, _ := captureSigilEntry(sigils, sicInvisibleMetaPrefix+"VALUE")

	_, err := runEphemeralLifetimeSource(t, `
    EPHEMERAL:
        EPHEMERAL SIGIL VALUE BE "outer".
        EPHEMERAL:
            EPHEMERAL SIGIL VALUE BE "inner".
        END EPHEMERAL.
        LET SIGIL OBSERVED BE VALUE.
    END EPHEMERAL.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "VALUE", original)
	contextualAssertIdentity(t, sigils, sicInvisibleMetaPrefix+"VALUE", marker)
	contextualAssertIdentity(t, sigils, "OBSERVED", sigilEntry{raw: "outer"})

	if !isInvisibleSigil(sigils, "OBSERVED") {
		t.Fatal("derived confidentiality lost")
	}
}

func TestContextualRepresentationOmenRestore(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", "9223372036854775808")

	_, err := runReturnInvocationSource(t, `
    OMEN "candidate_failure":
        EPHEMERAL SIGIL VALUE BE "temporary".
        RAISE OMEN "candidate_failure".
    FALLS_TO_RUIN:
        LET SIGIL RECOVERED BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ENDOMEN.
`, contextualIdentityWork, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "VALUE", original)
	contextualAssertIdentity(t, sigils, "RECOVERED", original)
}

func TestContextualRepresentationChoirIsolation(t *testing.T) {
	sigils := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, sigils, "VALUE", raw)
	writeSigilEntry(sigils, "CHOIR_WORKERS", "2")

	_, err := runReturnInvocationSource(t, `
    CHOIR:
        SUMMON WORK MUTATOR WITH SIGIL VALUE.
        SUMMON WORK MUTATOR WITH SIGIL VALUE.
    BIND_CHANT:
        LET SIGIL RECOVERED BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ENDCHOIR.
`, contextualIdentityWork+`
WORK MUTATOR WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    LET SIGIL WORKER_ONLY BE "isolated".
    SEND BACK SIGIL ARG.
ENDWORK.
`, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "VALUE", original)
	contextualAssertIdentity(t, sigils, "RECOVERED", original)

	if _, ok := captureSigilEntry(sigils, "WORKER_ONLY"); ok {
		t.Fatal("worker binding escaped")
	}
}

func TestContextualRepresentationChoirLifetime(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", "9007199254740993")
	contextualSeed(t, sigils, "TARGET", "17")
	predecessor, _ := captureSigilEntry(sigils, "TARGET")

	_, err := runReturnInvocationSource(t, `
    CHOIR:
    BIND_CHANT:
        EPHEMERAL SIGIL TARGET BE SUMMON WORK CHILD WITH SIGIL VALUE.
    ENDCHOIR.
    LET SIGIL OBSERVED BE SUMMON WORK CHILD WITH SIGIL TARGET.
`, contextualIdentityWork, sigils)

	if err != nil {
		t.Fatal(err)
	}

	contextualAssertIdentity(t, sigils, "OBSERVED", original)
	contextualAssertIdentity(t, sigils, "TARGET", predecessor)
}

func TestContextualRepresentationDeferredSelection(t *testing.T) {
	cases := []struct {
		name     string
		override bool
		value    string
		want     string
		calls    int
	}{
		{"Absent", false, "", "fallback", 1},
		{"Nonempty", true, "override", "override", 0},
		{"Empty", true, "", "", 0},
		{"Whitespace", true, "   ", "   ", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sigils := newSigilTable()
			if tc.override {
				setSigilInvisible(sigils, "RESPONSE_BODY", tc.value)
			}

			calls := 0
			got := pickResponseBodyDeferred(func() string {
				calls++
				return "fallback"
			}, sigils)

			if got != tc.want || calls != tc.calls {
				t.Fatalf("selection mismatch: body=%q calls=%d", got, calls)
			}
		})
	}
}

func TestContextualRepresentationAltarCanonical(t *testing.T) {
	sigils := newSigilTable()
	raw := strings.Repeat("9", 2048)
	original := contextualSeed(t, sigils, "VALUE", raw)

	mux := registerReturnAltar(t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		`
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    ARCWORK:
        RAISE SIGIL VALUE BY 1.
    ENDARCWORK.
    SEND BACK SIGIL VALUE.
ENDWORK.
`, sigils)

	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/probe", nil))

		want := "1" + strings.Repeat("0", 2048) + "\n"
		if rec.Code != 200 || rec.Body.String() != want {
			t.Fatal("canonical HTTP response mismatch")
		}

		contextualAssertIdentity(t, sigils, "VALUE", original)
	}
}

func TestContextualRepresentationAltarOverride(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", strings.Repeat("9", 2048))

	mux := registerReturnAltar(t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		`
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    INVISIBLE SIGIL RESPONSE_BODY BE "".
    SEND BACK SIGIL VALUE.
ENDWORK.
`, sigils)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/probe", nil))

	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatal("explicit empty override lost precedence")
	}

	contextualAssertIdentity(t, sigils, "VALUE", original)
}

func TestContextualRepresentationAltarFailure(t *testing.T) {
	sigils := newSigilTable()
	original := contextualSeed(t, sigils, "VALUE", "9007199254740993")

	mux := registerReturnAltar(t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		`
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    INVISIBLE SIGIL RESPONSE_BODY BE "rejected".
    RAISE OMEN "candidate_failure".
    SEND BACK SIGIL VALUE.
ENDWORK.
`, sigils)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/probe", nil))

	if rec.Code != 500 || rec.Body.String() != "internal error\n" {
		t.Fatal("response override escaped failed execution")
	}

	contextualAssertIdentity(t, sigils, "VALUE", original)
}
