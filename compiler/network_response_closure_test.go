package compiler

import "testing"

func TestAltarResponseClosureMutation(t *testing.T) {
	number, err := parseInteger(
		"18446744073709551617",
	)

	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{
		"RESPONSE_BODY",
		"RESPONSE_STATUS",
		"RESPONSE_CONTENT_TYPE",
		"RESPONSE_HEADER_X_Probe",
	} {
		t.Run(name, func(t *testing.T) {
			env := newSigilTable()

			deliveryControl(
				env, name, "ORIGINAL",
			)

			original, exists := captureSigilEntry(
				env, name,
			)

			if !exists || !original.responseEligible {
				t.Fatal("eligible control missing")
			}

			snapshot := captureSigilBinding(
				env, name,
			)

			writeSigilEntry(env, name, "REPLACED")

			if validateAltarResponseControls(env) {
				t.Fatal("raw replacement inherited authority")
			}

			if !isInvisibleSigil(env, name) {
				t.Fatal("historical protection changed")
			}

			restoreSigilBinding(
				env, name, snapshot,
			)

			if !validateAltarResponseControls(env) {
				t.Fatal("qualified predecessor not restored")
			}

			writeSigilInteger(env, name, number)

			if validateAltarResponseControls(env) {
				t.Fatal("numeric replacement inherited authority")
			}

			numeric, ok := captureSigilEntry(
				env, name,
			)

			if !ok || numeric.canonical == nil {
				t.Fatal("retained numerical value lost")
			}

			if numeric.text() !=
				"18446744073709551617" {
				t.Fatal("exact integer changed")
			}

			restoreSigilBinding(
				env, name, snapshot,
			)

			restored, ok := captureSigilEntry(
				env, name,
			)

			if !ok || restored != original {
				t.Fatal("complete predecessor changed")
			}

			if !validateAltarResponseControls(env) {
				t.Fatal("restored response rejected")
			}

			deliveryControl(
				env, name, "NEW",
			)

			if !validateAltarResponseControls(env) {
				t.Fatal("explicit establishment rejected")
			}

			protected := qualifyResponseAssignment(
				name,
				sigilEntry{raw: "PROTECTED"},
				true,
			)

			storeSigilBinding(
				env, name, protected, true,
			)

			if validateAltarResponseControls(env) {
				t.Fatal("protected replacement accepted")
			}

			if got, ok := lookupSigilEntry(
				env, name,
			); !ok || got != "PROTECTED" {
				t.Fatal("computational value changed")
			}
		})
	}
}

func TestAltarResponseClosureSnapshots(t *testing.T) {
	parent := newSigilTable()

	public := qualifyResponseAssignment(
		"RESPONSE_BODY",
		sigilEntry{raw: "PUBLIC"},
		false,
	)

	storeSigilBinding(
		parent, "RESPONSE_BODY", public, false,
	)

	deliveryControl(
		parent,
		"RESPONSE_HEADER_X_Private",
		"PRIVATE",
	)

	complete := cloneSigils(parent)
	visible := newVisibleSigilSnapshot(parent)

	for _, env := range []sigilTable{
		parent, complete, visible,
	} {
		entry, ok := captureSigilEntry(
			env, "RESPONSE_BODY",
		)

		if !ok || entry != public {
			t.Fatal("visible representation changed")
		}
	}

	protected, exists := captureSigilEntry(
		parent, "RESPONSE_HEADER_X_Private",
	)

	if !exists || !protected.responseEligible {
		t.Fatal("protected predecessor missing")
	}

	copied, exists := captureSigilEntry(
		complete, "RESPONSE_HEADER_X_Private",
	)

	if !exists || copied != protected {
		t.Fatal("complete snapshot lost metadata")
	}

	if _, exists := captureSigilEntry(
		visible, "RESPONSE_HEADER_X_Private",
	); exists {
		t.Fatal("visible snapshot included protected entry")
	}

	writeSigilEntry(
		visible, "RESPONSE_BODY", "INDEPENDENT",
	)

	original, exists := captureSigilEntry(
		parent, "RESPONSE_BODY",
	)

	if !exists || original != public {
		t.Fatal("snapshot mutation changed parent")
	}

	if validateAltarResponseControls(visible) {
		t.Fatal("snapshot replacement retained authority")
	}

	if !validateAltarResponseControls(parent) {
		t.Fatal("parent eligibility changed")
	}

	excludeInheritedResponseControls(complete)

	for _, name := range []string{
		"RESPONSE_BODY",
		"RESPONSE_HEADER_X_Private",
	} {
		if _, exists := captureSigilEntry(
			complete, name,
		); exists {
			t.Fatal("inherited response control retained")
		}

		if _, exists := captureSigilEntry(
			parent, name,
		); !exists {
			t.Fatal("parent control lost")
		}
	}
}

func TestAltarResponseClosureArithmetic(t *testing.T) {
	source := `LANGUAGE "SIC 1.0".
SCROLL response_arithmetic
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    INVISIBLE SIGIL RESPONSE_STATUS BE "200".
    ARCWORK:
        RAISE SIGIL RESPONSE_STATUS BY 1.
    ENDARCWORK.
    SEND BACK "COMPLETE".
ENDWORK.
`

	parser := NewParser(
		NewLexer(source, "response_arithmetic.sic"),
	)

	program := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatal(parser.Errors())
	}

	env := newSigilTable()

	work := findWork(program, "MAIN")

	if work == nil {
		t.Fatal("MAIN missing")
	}

	_, err := execOwnedWork(
		program, work, env,
	)

	if err != nil {
		t.Fatal(err)
	}

	if got, exists := lookupSigilEntry(
		env, "RESPONSE_STATUS",
	); !exists || got != "201" {
		t.Fatalf("arithmetic result: %q", got)
	}

	if validateAltarResponseControls(env) {
		t.Fatal("arithmetic mutation retained authority")
	}

	deliveryControl(
		env, "RESPONSE_STATUS", "201",
	)

	if !validateAltarResponseControls(env) {
		t.Fatal("explicit re-establishment rejected")
	}
}

func TestAltarResponseClosureProduction(t *testing.T) {
	routeLegacyIsolation(t)

	err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/mutation" TO WORK Mutation.
         ROUTE GET "/explicit" TO WORK Explicit.
         ROUTE GET "/health" TO SEND BACK "ALIVE".`,
		`WORK Mutation WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE "200".
             ARCWORK:
                 RAISE SIGIL RESPONSE_STATUS BY 1.
             ENDARCWORK.
             SEND BACK "UNEXPECTED".
         ENDWORK.

         WORK Explicit WITH SIGIL UNUSED AS TEXT:
             INVISIBLE SIGIL RESPONSE_STATUS BE "200".
             ARCWORK:
                 RAISE SIGIL RESPONSE_STATUS BY 1.
             ENDARCWORK.
             INVISIBLE SIGIL RESPONSE_STATUS BE "201".
             SEND BACK "COMPLETE".
         ENDWORK.`,
		newSigilTable(),
	)

	if err != nil {
		t.Fatal(err)
	}

	service := routeLegacyCurrent()

	if service == nil ||
		service.boundAddress() == "" {
		t.Fatal("ALTAR activation missing")
	}

	address := service.boundAddress()

	routeActualHTTP(
		t, address, "GET", "/mutation",
		500, "internal error\n",
	)

	routeActualHTTP(
		t, address, "GET", "/explicit",
		201, "COMPLETE\n",
	)

	routeActualHTTP(
		t, address, "GET", "/health",
		200, "ALIVE\n",
	)
}
