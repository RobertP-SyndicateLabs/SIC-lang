package compiler

import (
	"testing"
)

func TestBindingLifetimeMultipleEnvironments(t *testing.T) {
	first := newSigilTable()
	second := newSigilTable()
	writeSigilInteger(first, "VALUE", integerFromInt64(42))
	storeSigilBinding(second, "VALUE", sigilEntry{raw: ""}, true)
	originalFirst := captureSigilBinding(first, "VALUE")
	originalSecond := captureSigilBinding(second, "VALUE")
	lifetime := make(bindingLifetime)
	for _, owner := range []sigilTable{first, second} {
		ledger := lifetime.scope(owner)
		ledger.capture(owner, "VALUE")
		storeSigilBinding(owner, "VALUE", sigilEntry{raw: "temporary"}, true)
		lifetime.scope(owner).capture(owner, "VALUE")
		writeSigilEntry(owner, "VALUE", "replacement")
		ledger.capture(owner, "ABSENT")
		storeSigilBinding(owner, "ABSENT", sigilEntry{raw: "new"}, true)
	}
	lifetime.restore()
	if captureSigilBinding(first, "VALUE") != originalFirst ||
		captureSigilBinding(second, "VALUE") != originalSecond {
		t.Fatal("exact predecessor restoration failed")
	}
	for _, owner := range []sigilTable{first, second} {
		if captureSigilBinding(owner, "ABSENT") != (bindingSnapshot{}) {
			t.Fatal("temporary binding or marker survived")
		}
	}
}

func TestBindingLifetimeNestedAndBorrowed(t *testing.T) {
	owner := newSigilTable()
	storeSigilBinding(owner, "VALUE", sigilEntry{raw: "original", responseEligible: true}, false)
	original := captureSigilBinding(owner, "VALUE")
	outer := make(bindingLifetime)
	borrowed := outer.scope(owner)
	borrowed.capture(owner, "VALUE")
	storeSigilBinding(owner, "VALUE", sigilEntry{raw: "outer"}, true)
	outerValue := captureSigilBinding(owner, "VALUE")
	inner := make(bindingLifetime)
	inner.scope(owner).capture(owner, "VALUE")
	writeSigilEntry(owner, "VALUE", "inner")
	inner.restore()
	if captureSigilBinding(owner, "VALUE") != outerValue {
		t.Fatal("inner lifetime failed to restore outer predecessor")
	}
	borrowed.capture(owner, "VALUE")
	writeSigilEntry(owner, "VALUE", "borrowed")
	outer.restore()
	if captureSigilBinding(owner, "VALUE") != original {
		t.Fatal("borrowed scope replaced original predecessor")
	}
}

func TestBindingLifetimeCanonicalStorageIdentity(t *testing.T) {
	first := newCanonicalFrame(nil)
	alias := newCanonicalFrame(nil)
	alias.sigils = first.sigils
	scope := newCanonicalFrame(nil)
	scope.beginLifetime()
	writeSigilInteger(first.sigils, "VALUE", integerFromInt64(17))
	original := captureSigilBinding(first.sigils, "VALUE")
	scope.captureTemporary(first, "VALUE")
	writeSigilEntry(first.sigils, "VALUE", "temporary")
	scope.captureTemporary(alias, "VALUE")
	writeSigilEntry(alias.sigils, "VALUE", "replacement")
	if len(scope.temporary) != 1 {
		t.Fatal("same storage identity acquired distinct ledgers")
	}
	scope.restoreLifetime()
	if captureSigilBinding(first.sigils, "VALUE") != original {
		t.Fatal("storage alias changed first predecessor")
	}
}

func TestBindingLifetimeUnwind(t *testing.T) {
	owner := newSigilTable()
	writeSigilEntry(owner, "VALUE", "original")
	original := captureSigilBinding(owner, "VALUE")
	marker := new(int)
	func() {
		defer func() {
			if recover() != marker {
				t.Fatal("unexpected unwind identity")
			}
			if captureSigilBinding(owner, "VALUE") != original {
				t.Fatal("recovery preceded binding restoration")
			}
		}()
		lifetime := make(bindingLifetime)
		defer lifetime.restore()
		lifetime.scope(owner).capture(owner, "VALUE")
		storeSigilBinding(owner, "VALUE", sigilEntry{raw: "temporary"}, true)
		panic(marker)
	}()
}
