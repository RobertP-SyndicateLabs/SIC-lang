package compiler

// bindingLifetime owns predecessor ledgers by storage identity.
// It does not own cancellation, CORE ownership or invocation authority.
// Borrowed passages continue to use the owning scope's ledger.
type bindingLifetime map[sigilTable]ephemeralScope

func (l bindingLifetime) scope(owner sigilTable) ephemeralScope {
	ledger := l[owner]
	if ledger == nil {
		ledger = make(ephemeralScope)
		l[owner] = ledger
	}
	return ledger
}

func (l bindingLifetime) restore() {
	for owner, ledger := range l {
		ledger.restore(owner)
	}
}
