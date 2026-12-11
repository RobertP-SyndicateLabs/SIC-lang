package compiler

import (
	"errors"
	"testing"
)

func TestOwnedWorkExecutionRestoration(t *testing.T) {
	for _, mode := range []string{"success", "error", "panic"} {
		t.Run(mode, func(t *testing.T) {
			owner := newSigilTable()
			storeSigilBinding(owner, "VALUE", sigilEntry{raw: "original", responseEligible: true}, false)
			before := captureSigilBinding(owner, "VALUE")
			failure := errors.New("execution failure")
			marker := new(int)
			execute := func(lifetime bindingLifetime) (executionOutcome, error) {
				ledger := lifetime.scope(owner)
				ledger.capture(owner, "VALUE")
				ledger.capture(owner, "ABSENT")
				storeSigilBinding(owner, "VALUE", sigilEntry{raw: "temporary"}, true)
				storeSigilBinding(owner, "ABSENT", sigilEntry{raw: "temporary"}, true)
				switch mode {
				case "error":
					return executionOutcome{}, failure
				case "panic":
					panic(marker)
				default:
					return typedExecutionReturn(valueFromInteger(integerFromInt64(42))), nil
				}
			}
			checkRestored := func() {
				if captureSigilBinding(owner, "VALUE") != before ||
					captureSigilBinding(owner, "ABSENT") != (bindingSnapshot{}) {
					t.Fatal("owned WORK escaped before exact restoration")
				}
			}
			if mode == "panic" {
				func() {
					defer func() {
						if recover() != marker {
							t.Fatal("unwind identity changed")
						}
						checkRestored()
					}()
					_, _ = executeOwnedWork(execute)
				}()
				return
			}
			outcome, err := executeOwnedWork(execute)
			checkRestored()
			if mode == "error" {
				if err != failure || outcome.returned {
					t.Fatal("failure propagation changed")
				}
			} else if err != nil || !outcome.returned || outcome.text() != "42" {
				t.Fatalf("outcome propagation changed: %v", err)
			}
		})
	}
}

func TestOwnedWorkExecutionNestedLifetime(t *testing.T) {
	owner := newSigilTable()
	writeSigilEntry(owner, "VALUE", "original")
	original := captureSigilBinding(owner, "VALUE")
	_, err := executeOwnedWork(func(outer bindingLifetime) (executionOutcome, error) {
		outer.scope(owner).capture(owner, "VALUE")
		writeSigilEntry(owner, "VALUE", "outer")
		predecessor := captureSigilBinding(owner, "VALUE")
		_, err := executeOwnedWork(func(inner bindingLifetime) (executionOutcome, error) {
			inner.scope(owner).capture(owner, "VALUE")
			storeSigilBinding(owner, "VALUE", sigilEntry{raw: "inner"}, true)
			return executionOutcome{}, nil
		})
		if err != nil || captureSigilBinding(owner, "VALUE") != predecessor {
			t.Fatal("inner WORK did not restore outer state")
		}
		return executionOutcome{}, nil
	})
	if err != nil || captureSigilBinding(owner, "VALUE") != original {
		t.Fatal("outer WORK did not restore original state")
	}
}
