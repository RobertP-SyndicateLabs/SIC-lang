package compiler

import (
	"strings"
	"testing"
)

func TestInvocationRepresentationVisibleInheritance(t *testing.T) {
	parent := fixtureNewSigilTable()

	raw := strings.Repeat("9", 256)
	setSigilInt(
		parent, "PUBLIC",
		representationInteger(t, raw),
	)
	setSigilInt(
		parent, "PRIVATE",
		integerFromInt64(42),
	)

	fixtureWriteSigilEntry(
		parent, sicInvisibleMetaPrefix+"PRIVATE", "",
	)
	fixtureWriteSigilEntry(
		parent, sicInvisibleMetaPrefix+"ORPHAN", "custom",
	)
	fixtureWriteSigilEntry(parent, "RAW", "00042")
	fixtureWriteSigilEntry(parent, "EMPTY", "")

	original := fixtureBacking(parent)["PUBLIC"]
	if original.canonical == nil {
		t.Fatal("fixture lacks canonical representation")
	}

	child := fixtureNewSigilTable()
	cloneVisibleSigils(child, parent)

	inherited, exists := fixtureBacking(child)["PUBLIC"]
	if !exists || inherited != original {
		t.Fatal("visible inheritance lost retained identity")
	}

	if inherited.raw != "" {
		t.Fatal("inheritance eagerly realized text")
	}

	if got, ok := fixtureLookupSigilEntry(
		child, "PUBLIC",
	); !ok || got != raw {
		t.Fatal("inherited numerical payload changed")
	}

	if got, ok := fixtureLookupSigilEntry(
		child, "RAW",
	); !ok || got != "00042" {
		t.Fatal("raw spelling changed")
	}

	if got, ok := fixtureLookupSigilEntry(
		child, "EMPTY",
	); !ok || got != "" {
		t.Fatal("empty binding lost presence")
	}

	for _, name := range []string{
		"PRIVATE",
		sicInvisibleMetaPrefix + "PRIVATE",
		sicInvisibleMetaPrefix + "ORPHAN",
	} {
		if _, exists := fixtureBacking(child)[name]; exists {
			t.Fatal("ineligible entry inherited:", name)
		}
	}

	setSigilInt(child, "PUBLIC", integerFromInt64(7))
	fixtureDeleteSigilEntry(child, "RAW")

	if fixtureBacking(parent)["PUBLIC"] != original {
		t.Fatal("child replacement changed parent")
	}

	if got, ok := fixtureLookupSigilEntry(
		parent, "RAW",
	); !ok || got != "00042" {
		t.Fatal("child deletion changed parent")
	}
}

func TestInvocationRepresentationDirectTransfer(t *testing.T) {
	parent := fixtureNewSigilTable()
	child := fixtureNewSigilTable()

	setSigilInt(
		parent, "VALUE",
		representationInteger(t, "9007199254740993"),
	)

	original := fixtureBacking(parent)["VALUE"]
	entry, exists := captureSigilEntry(parent, "VALUE")

	if !exists || entry != original ||
		entry.canonical == nil {
		t.Fatal("canonical capture failed")
	}

	transferSigilEntry(child, "ARG", entry)

	if fixtureBacking(child)["ARG"] != original {
		t.Fatal("argument transfer lost representation")
	}

	if fixtureBacking(child)["ARG"].raw != "" {
		t.Fatal("argument was eagerly rendered")
	}

	value, ok := lookupRetainedSigilInteger(child, "ARG")
	if !ok || value.String() != "9007199254740993" {
		t.Fatal("transferred INTEGER identity changed")
	}

	writeSigilEntry(child, "ARG", "00042")

	if fixtureBacking(child)["ARG"].canonical != nil {
		t.Fatal("replacement retained obsolete identity")
	}

	if fixtureBacking(parent)["VALUE"] != original {
		t.Fatal("parameter replacement affected caller")
	}

	fixtureWriteSigilEntry(parent, "RAW", "+00042")
	raw, exists := captureSigilEntry(parent, "RAW")
	if !exists {
		t.Fatal("raw capture lost presence")
	}

	transferSigilEntry(child, "ARG", raw)

	if fixtureBacking(child)["ARG"].canonical != nil ||
		fixtureBacking(child)["ARG"].raw != "+00042" {
		t.Fatal("raw argument changed representation")
	}

	if _, exists := captureSigilEntry(
		parent, "ABSENT",
	); exists {
		t.Fatal("absent argument reported present")
	}
}

func TestInvocationRepresentationExactArgument(t *testing.T) {
	sigils := fixtureNewSigilTable()

	raw := strings.Repeat("9", 32)
	setSigilInt(
		sigils, "VALUE",
		representationInteger(t, raw),
	)

	original := fixtureBacking(sigils)["VALUE"]

	got, err := runReturnInvocationSource(
		t,
		`
    SEND BACK SUMMON WORK CHILD WITH SIGIL VALUE.
`,
		`
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    SEND BACK SIGIL ARG.
ENDWORK.
`,
		sigils,
	)

	if err != nil {
		t.Fatal(err)
	}

	if got != "100000000000000000000000000000000" {
		t.Fatal("incorrect exact argument result:", got)
	}

	if fixtureBacking(sigils)["VALUE"] != original {
		t.Fatal("callee changed caller representation")
	}

	if _, exists := fixtureBacking(sigils)["ARG"]; exists {
		t.Fatal("child parameter escaped invocation")
	}
}

func TestInvocationRepresentationInheritedArithmetic(t *testing.T) {
	sigils := fixtureNewSigilTable()

	setSigilInt(
		sigils, "SHARED",
		representationInteger(t, "9007199254740993"),
	)

	original := fixtureBacking(sigils)["SHARED"]

	got, err := runReturnInvocationSource(
		t,
		`
    SEND BACK SUMMON WORK CHILD WITH SIGIL UNUSED.
`,
		`
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL SHARED BY 2.
    ENDARCWORK.
    SEND BACK SIGIL SHARED.
ENDWORK.
`,
		sigils,
	)

	if err != nil {
		t.Fatal(err)
	}

	if got != "9007199254740995" {
		t.Fatal("inherited arithmetic lost exactness:", got)
	}

	if fixtureBacking(sigils)["SHARED"] != original {
		t.Fatal("inherited mutation escaped invocation")
	}
}

func TestInvocationRepresentationProtectedArgument(t *testing.T) {
	sigils := fixtureNewSigilTable()

	setSigilInt(
		sigils, "SECRET",
		representationInteger(t, "9007199254740993"),
	)
	fixtureWriteSigilEntry(
		sigils, sicInvisibleMetaPrefix+"SECRET", "",
	)

	original := fixtureBacking(sigils)["SECRET"]

	got, err := runReturnInvocationSource(
		t,
		`
    SEND BACK SUMMON WORK CHILD WITH SIGIL SECRET.
`,
		`
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    SEND BACK SIGIL ARG.
ENDWORK.
`,
		sigils,
	)

	if err != nil {
		t.Fatal(err)
	}

	if got != "[REDACTED]" {
		t.Fatal("protected return was not redacted")
	}

	if fixtureBacking(sigils)["SECRET"] != original {
		t.Fatal("protected caller representation changed")
	}

	if marker, ok := fixtureLookupSigilEntry(
		sigils, sicInvisibleMetaPrefix+"SECRET",
	); !ok || marker != "" {
		t.Fatal("caller visibility metadata changed")
	}
}

func TestInvocationRepresentationProtectedExclusion(t *testing.T) {
	sigils := fixtureNewSigilTable()

	setSigilInt(
		sigils, "SECRET",
		integerFromInt64(42),
	)
	markInvisibleSigil(sigils, "SECRET")

	original := fixtureBacking(sigils)["SECRET"]

	got, err := runReturnInvocationSource(
		t,
		`
    SEND BACK SUMMON WORK CHILD WITH SIGIL UNUSED.
`,
		`
WORK CHILD WITH SIGIL ARG AS TEXT:
    SEND BACK SIGIL SECRET.
ENDWORK.
`,
		sigils,
	)

	if err == nil || got != "" {
		t.Fatal("protected default inheritance succeeded")
	}

	if fixtureBacking(sigils)["SECRET"] != original {
		t.Fatal("failed invocation changed caller identity")
	}
}

func TestInvocationRepresentationRawArgument(t *testing.T) {
	cases := []struct {
		name     string
		argument string
		want     string
	}{
		{"RawReference", "VALUE", "00042"},
		{"Literal", `"00042"`, "00042"},
		{"Missing", "ABSENT", ""},
		{"Empty", "EMPTY", ""},
		{"Unused", "UNUSED", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sigils := fixtureNewSigilTable()
			fixtureWriteSigilEntry(sigils, "VALUE", "00042")
			fixtureWriteSigilEntry(sigils, "EMPTY", "")

			got, err := runReturnInvocationSource(
				t,
				"SEND BACK SUMMON WORK CHILD WITH SIGIL "+
					tc.argument+".",
				`
WORK CHILD WITH SIGIL ARG AS TEXT:
    SEND BACK SIGIL ARG.
ENDWORK.
`,
				sigils,
			)

			if err != nil {
				t.Fatal(err)
			}

			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			if fixtureBacking(sigils)["VALUE"].canonical != nil ||
				fixtureBacking(sigils)["VALUE"].raw != "00042" {
				t.Fatal("caller raw representation changed")
			}
		})
	}
}

func TestInvocationRepresentationFailureIsolation(t *testing.T) {
	sigils := fixtureNewSigilTable()

	setSigilInt(
		sigils, "VALUE",
		representationInteger(t, "9007199254740993"),
	)

	original := fixtureBacking(sigils)["VALUE"]

	got, err := runReturnInvocationSource(
		t,
		`
    LET SIGIL RESULT BE SUMMON WORK CHILD WITH SIGIL VALUE.
    SEND BACK SIGIL RESULT.
`,
		`
WORK CHILD WITH SIGIL ARG AS TEXT:
    ARCWORK:
        RAISE SIGIL ARG BY 1.
    ENDARCWORK.
    RAISE OMEN "candidate_failure".
ENDWORK.
`,
		sigils,
	)

	if err == nil || got != "" {
		t.Fatal("failed invocation produced a result")
	}

	if fixtureBacking(sigils)["VALUE"] != original {
		t.Fatal("failed invocation changed caller identity")
	}

	if _, exists := fixtureBacking(sigils)["RESULT"]; exists {
		t.Fatal("failed initializer committed")
	}
}
