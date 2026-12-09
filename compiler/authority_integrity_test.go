package compiler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A1.3 authority integrity regression contract.
//
// Governing principle: computational data must not independently
// confer invocation authority. A SIGIL may hold a credential value,
// but only an explicit invocation (SUMMON ... SEAL, or the CHOIR
// default SEAL delegated to its own SUMMONs) may present it.

const authorityVaultWorks = `
WORK SEALED VAULT WITH SIGIL UNUSED AS TEXT SEAL "vault_key":
    SAY: "VAULT_ENTERED".
ENDWORK.

WORK SEALED INNER WITH SIGIL UNUSED AS TEXT SEAL "vault_key":
    SAY: "INNER_ENTERED".
ENDWORK.

WORK RELAY WITH SIGIL UNUSED AS TEXT:
    OMEN "sealed_work":
        SUMMON WORK VAULT.
    FALLS_TO_RUIN:
        SAY: "RELAY_BLOCKED".
    ENDOMEN.
ENDWORK.

WORK SEALED NESTING_VAULT WITH SIGIL UNUSED AS TEXT SEAL "vault_key":
    SAY: "NESTING_VAULT_ENTERED".
    OMEN "sealed_work":
        SUMMON WORK INNER.
    FALLS_TO_RUIN:
        SAY: "INNER_BLOCKED".
    ENDOMEN.
ENDWORK.
`

func runAuthoritySource(t *testing.T, mainBody string) (string, error) {
	t.Helper()

	src := `LANGUAGE "SIC 1.0".
SCROLL authority_integrity
MODE CHANT.
` + authorityVaultWorks + `
WORK MAIN WITH SIGIL UNUSED AS TEXT:
` + mainBody + `
ENDWORK.
`

	path := filepath.Join(t.TempDir(), "authority.sic")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	return captureRunFileOutput(t, path)
}

func authorityCount(out, marker string) int {
	count := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "[SIC SAY] "+marker {
			count++
		}
	}
	return count
}

// requireSealedWorkOmen asserts exact consequence identity: the
// error must be the typed sealed_work OMEN, not merely mention it.
func requireSealedWorkOmen(t *testing.T, err error) {
	t.Helper()
	var omen *omenError
	if !errors.As(err, &omen) || omen.name != sicOmenSealedWork {
		t.Fatalf("expected typed sealed_work OMEN, got %T %v", err, err)
	}
	if err.Error() != "OMEN raised: sealed_work" {
		t.Fatalf("unexpected consequence text %q", err.Error())
	}
}

func TestAuthorityMissingSealRejected(t *testing.T) {
	out, err := runAuthoritySource(t, `    SUMMON WORK VAULT.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("VAULT entered %d times without seal", n)
	}
}

func TestAuthorityWrongSealRejected(t *testing.T) {
	out, err := runAuthoritySource(t, `    SUMMON WORK VAULT SEAL "wrong_key".`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("VAULT entered %d times with wrong seal", n)
	}
}

func TestAuthorityCorrectSealPermitted(t *testing.T) {
	out, err := runAuthoritySource(t, `    SUMMON WORK VAULT SEAL "vault_key".`)
	if err != nil {
		t.Fatalf("authorized invocation failed: %v", err)
	}
	if n := authorityCount(out, "VAULT_ENTERED"); n != 1 {
		t.Fatalf("VAULT entered %d times, want 1", n)
	}
}

func TestAuthoritySealPresentedFromSigilPermitted(t *testing.T) {
	// A SIGIL may hold the credential value when the invocation
	// explicitly presents it.
	out, err := runAuthoritySource(t, `    LET SIGIL key BE "vault_key".
    SUMMON WORK VAULT SEAL key.`)
	if err != nil {
		t.Fatalf("explicit SIGIL credential failed: %v", err)
	}
	if n := authorityCount(out, "VAULT_ENTERED"); n != 1 {
		t.Fatalf("VAULT entered %d times, want 1", n)
	}
}

func TestAuthorityForgedSealBindingRejected(t *testing.T) {
	out, err := runAuthoritySource(t, `    LET SIGIL __SIC_SEAL__VAULT BE "vault_key".
    SUMMON WORK VAULT.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("forged binding conferred authority (%d entries)", n)
	}
}

func TestAuthorityForgedEphemeralBindingRejected(t *testing.T) {
	out, err := runAuthoritySource(t, `    LET EPHEMERAL INVISIBLE SIGIL __SIC_SEAL__VAULT BE "vault_key".
    SUMMON WORK VAULT.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("forged EPHEMERAL binding conferred authority (%d entries)", n)
	}
}

func TestAuthorityForgedChoirDefaultBindingRejected(t *testing.T) {
	out, err := runAuthoritySource(t, `    LET SIGIL __SIC_CHOIR_DEFAULT_SEAL BE "vault_key".
    CHOIR:
        SUMMON WORK VAULT.
    BIND_CHANT:
        SAY: "CHOIR_DONE".
    ENDCHOIR.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("forged CHOIR default conferred authority (%d entries)", n)
	}
}

func TestAuthorityChoirDefaultSealDelegationPreserved(t *testing.T) {
	out, err := runAuthoritySource(t, `    CHOIR SEAL "vault_key":
        SUMMON WORK VAULT.
        SUMMON WORK VAULT.
        SUMMON WORK VAULT.
    ENDCHOIR.`)
	if err != nil {
		t.Fatalf("delegated CHOIR authority failed: %v", err)
	}
	if n := authorityCount(out, "VAULT_ENTERED"); n != 3 {
		t.Fatalf("VAULT entered %d times, want 3", n)
	}
}

func TestAuthorityExplicitSealOverridesChoirDefault(t *testing.T) {
	out, err := runAuthoritySource(t, `    CHOIR SEAL "vault_key":
        SUMMON WORK VAULT SEAL "wrong_key".
    ENDCHOIR.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("explicit wrong seal was overridden by delegation")
	}
}

func TestAuthorityChoirDelegationNotInheritedByNestedWork(t *testing.T) {
	out, err := runAuthoritySource(t, `    CHOIR SEAL "vault_key":
        SUMMON WORK RELAY.
    ENDCHOIR.`)
	if err != nil {
		t.Fatalf("CHOIR failed: %v", err)
	}
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("CHOIR delegation leaked into nested invocation")
	}
	if n := authorityCount(out, "RELAY_BLOCKED"); n != 1 {
		t.Fatalf("nested invocation was not rejected")
	}
}

func TestAuthorityNoCrossBranchChoirLeakage(t *testing.T) {
	out, err := runAuthoritySource(t, `    CHOIR:
        SUMMON WORK VAULT SEAL "vault_key".
        SUMMON WORK VAULT.
    ENDCHOIR.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 1 {
		t.Fatalf("VAULT entered %d times, want only the sealed branch", n)
	}
}

func TestAuthorityNotInheritedByNestedSealedWork(t *testing.T) {
	out, err := runAuthoritySource(t, `    SUMMON WORK NESTING_VAULT SEAL "vault_key".`)
	if err != nil {
		t.Fatalf("authorized invocation failed: %v", err)
	}
	if n := authorityCount(out, "INNER_ENTERED"); n != 0 {
		t.Fatalf("authority leaked into nested sealed WORK")
	}
	if n := authorityCount(out, "INNER_BLOCKED"); n != 1 {
		t.Fatalf("nested sealed WORK was not rejected")
	}
}

func TestAuthorityDoesNotPersistAfterInvocation(t *testing.T) {
	out, err := runAuthoritySource(t, `    SUMMON WORK VAULT SEAL "vault_key".
    SUMMON WORK VAULT.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 1 {
		t.Fatalf("VAULT entered %d times, want 1", n)
	}
}

func TestAuthorityOmenRecoveryPreservesContainment(t *testing.T) {
	out, err := runAuthoritySource(t, `    OMEN "sealed_work":
        SUMMON WORK VAULT.
    FALLS_TO_RUIN:
        SAY: "RECOVERED".
        SUMMON WORK VAULT SEAL "vault_key".
    ENDOMEN.
    SUMMON WORK VAULT.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "RECOVERED"); n != 1 {
		t.Fatalf("OMEN recovery did not run")
	}
	if n := authorityCount(out, "VAULT_ENTERED"); n != 1 {
		t.Fatalf("VAULT entered %d times, want 1 (recovery only)", n)
	}
}

func TestAuthorityWeaveEnforcesSeals(t *testing.T) {
	out, err := runAuthoritySource(t, `    LET SIGIL __SIC_SEAL__VAULT BE "vault_key".
    WEAVE:
        SUMMON WORK VAULT.
    ENDWEAVE.`)
	requireSealedWorkOmen(t, err)
	if n := authorityCount(out, "VAULT_ENTERED"); n != 0 {
		t.Fatalf("WEAVE invocation bypassed the seal")
	}
}

func TestAuthorityDirectExecutionWithForgedEnvironmentRejected(t *testing.T) {
	w := &WorkDecl{
		Name:      "VAULT",
		Sealed:    true,
		SealToken: "vault_key",
	}

	env := fixtureSigilTableFromEntries(map[string]string{
		"__SIC_SEAL__VAULT":        "vault_key",
		"__SIC_CHOIR_DEFAULT_SEAL": "vault_key",
	})

	_, err := execOwnedWork(&Program{}, w, env)
	requireSealedWorkOmen(t, err)

	_, err = execAuthorizedWork(&Program{}, w, env, noInvocationAuthority)
	requireSealedWorkOmen(t, err)

	_, err = execAuthorizedWork(&Program{}, w, env, presentedSeal("wrong_key"))
	requireSealedWorkOmen(t, err)

	if _, err := execAuthorizedWork(&Program{}, w, env, presentedSeal("vault_key")); err != nil {
		t.Fatalf("explicit authority rejected: %v", err)
	}
}

func TestAuthorityAltarRequestCannotFabricateAuthority(t *testing.T) {
	// The parent environment carries forged authority bindings.
	// A route mapped to a SEALED WORK presents no credential,
	// so the handler must never execute.
	parent := fixtureSigilTableFromEntries(map[string]string{
		"__SIC_SEAL__VAULT":        "vault_key",
		"__SIC_CHOIR_DEFAULT_SEAL": "vault_key",
	})

	mux := registerReturnAltar(
		t,
		`ROUTE GET "/vault" TO WORK VAULT.`,
		`
WORK SEALED VAULT WITH SIGIL UNUSED AS TEXT SEAL "vault_key":
    SEND BACK "TREASURE".
ENDWORK.
`,
		parent,
	)

	for _, target := range []string{
		"/vault",
		"/vault?__SIC_SEAL__VAULT=vault_key",
		"/vault?seal=vault_key",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

		// Established R4 handler failure response: the sealed_work
		// OMEN surfaces as an opaque 500 with no handler output.
		if rec.Code != http.StatusInternalServerError ||
			rec.Body.String() != "internal error\n" {
			t.Fatalf("%s: status %d body %q, want 500 %q",
				target, rec.Code, rec.Body.String(), "internal error\n")
		}
	}
}
