package compiler

import (
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestBroadInvocationLexicalSelection(t *testing.T) {
	outer := newCanonicalFrame(nil)
	inner := newCanonicalFrame(outer)
	writeSigilInteger(outer.sigils, "hidden", integerFromInt64(1))
	storeSigilBinding(inner.sigils, "hidden", sigilEntry{raw: "secret"}, true)
	storeSigilBinding(outer.sigils, "visible", sigilEntry{raw: "secret"}, true)
	writeSigilInteger(inner.sigils, "visible", integerFromInt64(42))
	writeSigilEntry(outer.sigils, "__SIC_internal", "internal")
	writeSigilEntry(outer.sigils, "empty", "")
	outer.context = map[string]bool{"visible": true, "empty": true}
	dst := broadInvocationContext(inner)
	for _, name := range []string{"hidden", "__SIC_internal", sicInvisibleMetaPrefix + "hidden"} {
		if _, exists := captureSigilEntry(dst.sigils, name); exists {
			t.Fatalf("excluded binding acquired: %s", name)
		}
	}
	if got := captureSigilBinding(dst.sigils, "visible"); got != captureSigilBinding(inner.sigils, "visible") || got.hadInvisible {
		t.Fatal("nearer visible representation lost")
	}
	if dst.context["visible"] || !dst.context["empty"] {
		t.Fatal("read-only classification did not follow lexical identity")
	}
	if got, exists := captureSigilEntry(dst.sigils, "empty"); !exists || got.raw != "" {
		t.Fatal("empty binding lost")
	}
}

func TestBroadInvocationMetadataIsolation(t *testing.T) {
	caller := newCanonicalFrame(nil)
	caller.beginLifetime()
	caller.ownedCores = map[string]bool{"core": true}
	value := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
	storeSigilBinding(caller.sigils, "capacity", sigilEntry{canonical: &value, responseEligible: true}, false)
	caller.context = map[string]bool{"capacity": true}
	before := captureSigilBinding(caller.sigils, "capacity")
	first := broadInvocationContext(caller)
	second := broadInvocationContext(caller)
	got := captureSigilBinding(first.sigils, "capacity")
	if !got.existed || got.entry.canonical != &value || got.entry.responseEligible || !first.context["capacity"] {
		t.Fatal("representation or governing metadata changed incorrectly")
	}
	if first.parent != nil || first.coreFrame() != nil || first.temporary != nil {
		t.Fatal("caller execution state inherited")
	}
	writeSigilEntry(first.sigils, "capacity", "local")
	delete(first.context, "capacity")
	if captureSigilBinding(caller.sigils, "capacity") != before ||
		captureSigilBinding(second.sigils, "capacity") != got ||
		!caller.context["capacity"] || !second.context["capacity"] {
		t.Fatal("independent environments alias")
	}
}

func TestBroadInvocationDependencies(t *testing.T) {
	caller := newCanonicalFrame(nil)
	writeSigilInteger(caller.sigils, "capacity", integerFromInt64(120))
	writeSigilEntry(caller.sigils, "raw", "120")
	storeSigilBinding(caller.sigils, "secret", sigilEntry{raw: "hidden"}, true)
	dst := broadInvocationContext(caller)
	for _, tc := range []struct {
		name     string
		required []canonical.Parameter
		valid    bool
	}{
		{"valid", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}}, true},
		{"missing", []canonical.Parameter{{Name: "absent", Type: "INTEGER"}}, false},
		{"raw", []canonical.Parameter{{Name: "raw", Type: "INTEGER"}}, false},
		{"protected", []canonical.Parameter{{Name: "secret", Type: "TEXT"}}, false},
		{"wrong type", []canonical.Parameter{{Name: "capacity", Type: "TEXT"}}, false},
		{"duplicate", []canonical.Parameter{{Name: "capacity", Type: "INTEGER"}, {Name: "capacity", Type: "INTEGER"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateBroadDependencies(dst, tc.required); (err == nil) != tc.valid {
				t.Fatalf("unexpected dependency validation: %v", err)
			}
		})
	}
}
