package compiler

import "testing"

func TestCanonicalBindingOutcomeProtection(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
INVISIBLE SIGIL origin BE 7

SIGIL derived BE origin + 3
SAY: derived

SIGIL ordinary BE 0
ordinary BECOMES origin + 5
SAY: ordinary

ordinary BECOMES 12
SAY: ordinary

derived BECOMES 10
SAY: derived

SIGIL independent BE 12
SAY: independent`),
		sicRedacted+"\n"+
			sicRedacted+"\n"+
			sicRedacted+"\n"+
			sicRedacted+"\n"+
			"12\n",
	)
}

func TestCanonicalBindingOutcomeDomains(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL number BE 18446744073709551617
SIGIL message BE "SIC"
SIGIL state BE TRUE

number BECOMES number + 1
message BECOMES message + " Language"
state BECOMES NOT state

SAY: number
SAY: message
SAY: state`),
		"18446744073709551618\n"+
			"SIC Language\n"+
			"false\n",
	)
}

func TestCanonicalBindingOutcomeIndependence(t *testing.T) {
	canonicalExecuteFixture(
		t,
		canonicalFixture(`
SIGIL original BE 100
SIGIL derived BE original

original BECOMES 200
SAY: derived

derived BECOMES 300
SAY: original
SAY: derived`),
		"100\n200\n300\n",
	)
}
