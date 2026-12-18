package compiler

import (
	"fmt"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Characterize the existing historical policy without changing it.
// Broad visibility and explicit parameter transfer currently differ
// in their treatment of response eligibility.
func TestBroadContextHistoricalCharacterization(t *testing.T) {
	parent := newSigilTable()
	typed := valueFromInteger(summonOutcomeInteger(t, "18446744073709551616"))
	storeSigilBinding(parent, "PUBLIC", sigilEntry{canonical: &typed}, false)
	storeSigilBinding(parent, "EMPTY", sigilEntry{raw: ""}, false)
	storeSigilBinding(parent, "RAW", sigilEntry{raw: " +00042 "}, false)
	storeSigilBinding(parent, "SECRET", sigilEntry{raw: "protected"}, true)
	storeSigilBinding(parent, sicResponseBodySigil, sigilEntry{
		raw:              "response",
		responseEligible: true,
	}, false)

	child := newVisibleSigilSnapshot(parent)
	for _, name := range []string{"PUBLIC", "EMPTY", "RAW", sicResponseBodySigil} {
		before := captureSigilBinding(parent, name)
		after := captureSigilBinding(child, name)
		if !before.existed || before != after {
			t.Fatalf("historical snapshot changed representation: %s", name)
		}
	}
	if _, exists := captureSigilEntry(child, "SECRET"); exists {
		t.Fatal("protected binding inherited")
	}
	if _, exists := captureSigilEntry(child, sicInvisibleMetaPrefix+"SECRET"); exists {
		t.Fatal("protection marker inherited")
	}

	writeSigilEntry(child, "PUBLIC", "replacement")
	if got, _ := captureSigilEntry(parent, "PUBLIC"); got.canonical != &typed {
		t.Fatal("child mutation escaped into caller")
	}
	entry, _ := captureSigilEntry(parent, sicResponseBodySigil)
	bindInvocationParameter(child, sicResponseBodySigil, entry, false)
	if got, _ := captureSigilEntry(child, sicResponseBodySigil); got.responseEligible {
		t.Fatal("explicit transfer retained response eligibility")
	}
	if got, _ := captureSigilEntry(parent, sicResponseBodySigil); !got.responseEligible {
		t.Fatal("explicit transfer changed source metadata")
	}

	routeEnvironment := newVisibleSigilSnapshot(parent)
	excludeInheritedResponseControls(routeEnvironment)
	if _, exists := captureSigilEntry(routeEnvironment, sicResponseBodySigil); exists {
		t.Fatal("request boundary retained inherited response control")
	}
}

// These operations perform different amounts of computational work.
// Compare realization cost, not equivalent end-to-end execution speed.
func BenchmarkContextRealizationScaling(b *testing.B) {
	for _, count := range []int{1, 16, 256, 4096} {
		b.Run(fmt.Sprintf("Bindings%d", count), func(b *testing.B) {
			caller := newCanonicalFrame(nil)
			for i := 0; i < count; i++ {
				writeSigilInteger(caller.sigils, fmt.Sprintf("value%d", i), integerFromInt64(int64(i)))
			}
			work := &canonical.Undertaking{
				Context: []canonical.Parameter{{Name: "value0", Type: "INTEGER"}},
			}
			selections := []canonical.ContextReference{{Name: "value0"}}
			executor := &canonicalExecutor{}
			b.Run("SelectiveOne", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					child := newCanonicalFrame(nil)
					executor.realizeInvocationContext(child, caller, work, selections, canonical.Span{})
				}
			})
			b.Run("BroadWarm", func(b *testing.B) {
				_ = acquireVisibleGeneration(caller.sigils)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = newVisibleSigilSnapshot(caller.sigils)
				}
			})
			b.Run("BroadCold", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					// Exclusive benchmark ownership; isolate generation
					// reconstruction without charging a source mutation.
					caller.sigils.generation.Store(nil)
					_ = newVisibleSigilSnapshot(caller.sigils)
				}
			})
		})
	}
}
