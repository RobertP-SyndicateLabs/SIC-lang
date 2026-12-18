package compiler

import (
	"testing"
	"time"
)

func TestAssociatedMetadataStorageAndRestoration(t *testing.T) {
	value := valueFromInt64(42)
	value.observation = newObservationMetadata("MEASURED", time.Unix(1000, 0), time.Second, true)
	env := newSigilTable()
	entry := canonicalEntry(value)
	storeSigilBinding(env, "sample", entry, false)
	before := captureSigilBinding(env, "sample")
	visible := newVisibleSigilSnapshot(env)
	copied, ok := captureSigilEntry(visible, "sample")
	if !ok || copied.canonical != entry.canonical || copied.canonical.observation != value.observation {
		t.Fatal("visible snapshot lost associated metadata")
	}
	storeSigilBinding(env, "sample", canonicalEntry(valueFromInt64(7)), true)
	if !captureSigilBinding(env, "sample").hadInvisible {
		t.Fatal("protection marker lost")
	}
	storeSigilBinding(env, "sample", canonicalEntry(valueFromInt64(8)), false)
	if !captureSigilBinding(env, "sample").hadInvisible {
		t.Fatal("ordinary replacement downgraded protection")
	}
	restoreSigilBinding(env, "sample", before)
	if captureSigilBinding(env, "sample") != before {
		t.Fatal("restoration changed predecessor metadata")
	}
}

func TestAssociatedMetadataParameterAuthority(t *testing.T) {
	value := valueFromInt64(42)
	value.observation = newObservationMetadata("MEASURED", time.Unix(1000, 0), time.Second, true)
	entry := canonicalEntry(value)
	entry.responseEligible = true
	dst := newSigilTable()
	bindInvocationParameter(dst, "argument", entry, true)
	binding := captureSigilBinding(dst, "argument")
	if !binding.hadInvisible || binding.entry.responseEligible || binding.entry.canonical.observation != value.observation {
		t.Fatal("parameter metadata or authority changed")
	}
}
