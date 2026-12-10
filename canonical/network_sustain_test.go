package canonical

import (
	"errors"
	"testing"
)

const sustainDeclaration = `ALTAR AT "127.0.0.1:0":
    ROUTE GET "/" TO ANSWER "ALIVE"
CEASE ALTAR`

func TestCanonicalSustainAcceptance(t *testing.T) {
	source := altarTestSource(
		sustainDeclaration+"\nSUSTAIN ALTAR",
		"",
	)

	manuscript, err := Check(
		source, "sustain.sic",
	)

	if err != nil {
		t.Fatal(err)
	}

	body := manuscript.Works[0].Body

	if len(body) != 2 ||
		body[0].Kind != AltarBlock ||
		body[1].Kind != SustainAltar {
		t.Fatal("incorrect SUSTAIN representation")
	}
}

func TestCanonicalSustainRejections(t *testing.T) {
	cases := map[string]string{
		"MissingService": "SUSTAIN ALTAR",

		"BeforeService": "SUSTAIN ALTAR\n" +
			sustainDeclaration,

		"Repeated": sustainDeclaration +
			"\nSUSTAIN ALTAR\nSUSTAIN ALTAR",

		"Nonfinal": sustainDeclaration +
			"\nSUSTAIN ALTAR\nSAY: \"LATE\"",

		"Nested": sustainDeclaration +
			"\nDISCERN TRUE:\nSUSTAIN ALTAR\nCEASE DISCERN",
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			source := altarTestSource(body, "")

			parsed, err := Parse(
				source, name+".sic",
			)

			if err != nil || parsed == nil {
				t.Fatalf(
					"structural fixture: %v", err,
				)
			}

			checked, err := Check(
				source, name+".sic",
			)

			var diagnostic *Diagnostic

			if checked != nil ||
				!errors.As(err, &diagnostic) ||
				diagnostic.Code != InvalidAltar {
				t.Fatalf(
					"unexpected semantic result: %v",
					err,
				)
			}
		})
	}
}
