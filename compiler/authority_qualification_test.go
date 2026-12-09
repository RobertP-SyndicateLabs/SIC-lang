package compiler

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A1.4 refinements: credential semantics, EPHEMERAL restoration,
// HTTP control and canonical authority containment.

func TestAuthorityCredentialComparisonSemantics(t *testing.T) {
	cases := []struct {
		name     string
		declared string
		supplied invocationAuthority
		want     bool
	}{
		{"exact match", "vault_key", presentedSeal("vault_key"), true},
		{"interior whitespace is content", "vault key", presentedSeal("vault key"), true},
		{"case mismatch", "vault_key", presentedSeal("VAULT_KEY"), false},
		{"leading space supplied", "vault_key", presentedSeal(" vault_key"), false},
		{"trailing space supplied", "vault_key", presentedSeal("vault_key "), false},
		{"interior whitespace differs", "vault key", presentedSeal("vault  key"), false},
		{"empty supplied", "vault_key", presentedSeal(""), false},
		{"absent", "vault_key", noInvocationAuthority, false},
		{"absent but matching value", "vault_key", invocationAuthority{seal: "vault_key"}, false},
		{"empty declaration", "", presentedSeal(""), false},
		{"whitespace-only declaration", "   ", presentedSeal("   "), false},
		{"padded declaration fails closed", " vault_key", presentedSeal(" vault_key"), false},
		{"trailing-padded declaration fails closed", "vault_key ", presentedSeal("vault_key "), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &WorkDecl{Name: "VAULT", Sealed: true, SealToken: tc.declared}
			if got := sealAuthorizes(w, tc.supplied); got != tc.want {
				t.Fatalf("sealAuthorizes = %v, want %v", got, tc.want)
			}
		})
	}

	unsealed := &WorkDecl{Name: "OPEN"}
	if !sealAuthorizes(unsealed, noInvocationAuthority) {
		t.Fatal("unsealed WORK must not require authority")
	}
	if !sealAuthorizes(nil, noInvocationAuthority) {
		t.Fatal("nil declaration is treated as unsealed")
	}
}

func TestAuthorityLegacyCredentialVariantsRejected(t *testing.T) {
	for _, seal := range []string{
		`" vault_key"`,
		`"vault_key "`,
		`"VAULT_KEY"`,
		`""`,
	} {
		t.Run(seal, func(t *testing.T) {
			out, err := runAuthoritySource(t,
				`    SUMMON WORK VAULT SEAL `+seal+`.`)
			requireSealedWorkOmen(t, err)
			if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
				t.Fatalf("credential variant %s authorized", seal)
			}
		})
	}
}

func TestAuthorityEphemeralRestorationContainment(t *testing.T) {
	// An EPHEMERAL block shadows a decoy binding with a forged
	// credential-named binding. Neither the temporary binding nor
	// the restored one may confer authority, and restoration must
	// return the original value as ordinary data.
	out, err := runAuthoritySource(t, `    LET SIGIL __SIC_SEAL__VAULT BE "decoy".

    EPHEMERAL:
        EPHEMERAL SIGIL __SIC_SEAL__VAULT BE "vault_key".
        OMEN "sealed_work":
            SUMMON WORK VAULT.
        FALLS_TO_RUIN:
            SAY: "INSIDE_BLOCKED".
        ENDOMEN.
    END EPHEMERAL.

    SAY: __SIC_SEAL__VAULT.

    OMEN "sealed_work":
        SUMMON WORK VAULT.
    FALLS_TO_RUIN:
        SAY: "AFTER_BLOCKED".
    ENDOMEN.

    SUMMON WORK VAULT SEAL "vault_key".
    SUMMON WORK VAULT.`)

	requireSealedWorkOmen(t, err)

	for marker, want := range map[string]int{
		"INSIDE_BLOCKED": 1,
		"decoy":          1,
		"AFTER_BLOCKED":  1,
		"VAULT_ENTERED":  1,
	} {
		if n := authorityCount(out, marker); n != want {
			t.Fatalf("%s seen %d times, want %d\noutput:\n%s",
				marker, n, want, out)
		}
	}
}

func TestAuthorityAltarUnsealedRouteControl(t *testing.T) {
	// Control for the sealed-route test: an identical unsealed
	// route succeeds, so the sealed rejection is attributable to
	// authority rather than to route registration.
	mux := registerReturnAltar(
		t,
		`ROUTE GET "/open" TO WORK OPEN_PROBE.`,
		`
WORK OPEN_PROBE WITH SIGIL UNUSED AS TEXT:
    SEND BACK "OPEN".
ENDWORK.
`,
		newSigilTable(),
	)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/open", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "OPEN\n" {
		t.Fatalf("control route: status %d body %q", rec.Code, rec.Body.String())
	}
}

// ---- Canonical authority containment ----

const canonicalContainmentWorks = `
WORK Vault SEALED BY "vault_key":
    SAY: "vault"
CEASE WORK.
`

func requireCanonicalSealedWork(t *testing.T, err error) {
	t.Helper()
	var omen *CanonicalOmen
	var failure *CanonicalRuntimeError
	if !errors.As(err, &omen) || omen.Name != sicOmenSealedWork ||
		!errors.As(err, &failure) || failure.Code != "C1-R013" {
		t.Fatalf("expected C1-R013 sealed_work, got %v", err)
	}
	if strings.Contains(err.Error(), "vault_key") {
		t.Fatal("credential disclosed by diagnostic")
	}
}

func runCanonicalContainment(t *testing.T, main string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := ExecuteCanonical(
		canonicalTestHeader+canonicalContainmentWorks+main,
		"containment.sic", &out,
	)
	return out.String(), err
}

func TestCanonicalAuthorityReservedNamespaceRejectedStatically(t *testing.T) {
	for _, name := range []string{"__SIC_SEAL__Vault", "__sic_seal__Vault", "__SIC_CHOIR_DEFAULT_SEAL"} {
		out, err := runCanonicalContainment(t, `WORK MAIN:
    SAY: "before"
    SIGIL `+name+` BE "vault_key"
    SUMMON WORK Vault
CEASE WORK.
`)
		if err == nil || !strings.Contains(err.Error(), "C1-P001") ||
			!strings.Contains(err.Error(), "reserved internal namespace") {
			t.Fatalf("%s: expected static C1-P001 rejection, got %v", name, err)
		}
		if out != "" {
			t.Fatalf("%s: effects before rejection: %q", name, out)
		}
	}
}

func TestCanonicalAuthorityLookalikeBindingConfersNothing(t *testing.T) {
	out, err := runCanonicalContainment(t, `WORK MAIN:
    SIGIL SIC_SEAL_Vault BE "vault_key"
    SIGIL credential BE "vault_key"
    SUMMON WORK Vault
CEASE WORK.
`)
	requireCanonicalSealedWork(t, err)
	if out != "" {
		t.Fatalf("Vault executed: %q", out)
	}
}

func TestCanonicalAuthorityDoesNotPersist(t *testing.T) {
	out, err := runCanonicalContainment(t, `WORK MAIN:
    SUMMON WORK Vault WITH SEAL "vault_key"
    SUMMON WORK Vault
CEASE WORK.
`)
	requireCanonicalSealedWork(t, err)
	if out != "vault\n" {
		t.Fatalf("output %q, want single authorized entry", out)
	}
}

func TestCanonicalAuthorityChoirNoCrossBranchLeakage(t *testing.T) {
	out, err := runCanonicalContainment(t, `WORK MAIN:
    CHOIR:
        SUMMON WORK Vault WITH SEAL "vault_key"
        SUMMON WORK Vault
    CEASE CHOIR
CEASE WORK.
`)
	requireCanonicalSealedWork(t, err)
	if strings.Count(out, "vault\n") > 1 {
		t.Fatalf("unsealed CHOIR branch executed: %q", out)
	}
}

func TestCanonicalAuthorityWeaveEnforcesSeals(t *testing.T) {
	out, err := runCanonicalContainment(t, `WORK MAIN:
    WEAVE:
        SUMMON WORK Vault WITH SEAL "vault_key"
        SUMMON WORK Vault
    CEASE WEAVE
CEASE WORK.
`)
	requireCanonicalSealedWork(t, err)
	if out != "vault\n" {
		t.Fatalf("output %q, want only the sealed step", out)
	}
}

func TestCanonicalAuthorityMalformedDeclarationRejected(t *testing.T) {
	var out bytes.Buffer
	err := ExecuteCanonical(canonicalTestHeader+`
WORK Vault SEALED BY " vault_key":
    SAY: "vault"
CEASE WORK.

WORK MAIN:
    SUMMON WORK Vault WITH SEAL " vault_key"
CEASE WORK.
`, "malformed.sic", &out)

	if err == nil || out.String() != "" {
		t.Fatalf("padded seal declaration accepted: %v %q", err, out.String())
	}
}
