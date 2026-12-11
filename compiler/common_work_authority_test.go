package compiler

import "testing"

func TestCommonWorkAuthorityBoundary(t *testing.T) {
	work := &WorkDecl{Name: "VAULT", Sealed: true, SealToken: "vault_key"}
	for _, tc := range []struct {
		name      string
		authority invocationAuthority
		allowed   bool
	}{
		{"absent", noInvocationAuthority, false},
		{"wrong", presentedSeal("wrong_key"), false},
		{"matching but absent", invocationAuthority{seal: "vault_key"}, false},
		{"correct", presentedSeal("vault_key"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := fixtureSigilTableFromEntries(map[string]string{
				"__SIC_SEAL__VAULT": "vault_key",
			})
			before := captureSigilBinding(env, "__SIC_SEAL__VAULT")
			for _, execute := range []func() (executionOutcome, error){
				func() (executionOutcome, error) {
					return execOwnedWorkAs(&Program{}, work, env, tc.authority)
				},
				func() (executionOutcome, error) {
					return execWorkBody(&Program{}, work, env, make(ephemeralScope), tc.authority)
				},
			} {
				outcome, err := execute()
				if tc.allowed {
					if err != nil {
						t.Fatalf("explicit authority rejected: %v", err)
					}
				} else {
					requireSealedWorkOmen(t, err)
				}
				if outcome.returned || captureSigilBinding(env, "__SIC_SEAL__VAULT") != before {
					t.Fatal("authority boundary modified computational state")
				}
			}
		})
	}
}

func TestCommonWorkBorrowedAuthorityBoundary(t *testing.T) {
	work := &WorkDecl{Name: "VAULT", Sealed: true, SealToken: "vault_key"}
	env := fixtureSigilTableFromEntries(map[string]string{
		"__SIC_SEAL__VAULT": "vault_key",
	})
	ledger := make(ephemeralScope)
	if _, err := execAuthorizedWork(&Program{}, work, env, presentedSeal("vault_key")); err != nil {
		t.Fatalf("explicit authority rejected: %v", err)
	}
	outcome, err := execWorkInScope(&Program{}, work, env, ledger)
	requireSealedWorkOmen(t, err)
	if outcome.returned || len(ledger) != 0 {
		t.Fatal("borrowed passage inherited authority or modified lifetime")
	}
}
