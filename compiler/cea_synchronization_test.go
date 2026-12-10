package compiler

import (
	"fmt"
	"sync"
	"testing"
)

// One mutation owner alternates complete public and protected
// states. Concurrent observers must never acquire an
// intermediate payload/visibility combination.
func TestCEASynchronizationBinding(t *testing.T) {
	parent := newSigilTable()

	storeSigilBinding(
		parent, "value", sigilEntry{raw: "PUBLIC"}, false,
	)

	public := captureSigilBinding(parent, "value")

	number, err := parseInteger("18446744073709551617")
	if err != nil {
		t.Fatal(err)
	}

	retained := valueFromInteger(number)
	protected := sigilEntry{canonical: &retained}

	const readers = 8
	const iterations = 2000

	start := make(chan struct{})
	failures := make(chan error, readers)
	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		<-start

		for i := 0; i < iterations; i++ {
			storeSigilBinding(
				parent, "value", protected, true,
			)

			restoreSigilBinding(
				parent, "value", public,
			)
		}
	}()

	for worker := 0; worker < readers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			<-start

			for i := 0; i < iterations; i++ {
				binding := captureSigilBinding(
					parent, "value",
				)

				if !binding.existed {
					failures <- fmt.Errorf("binding disappeared")
					return
				}

				if binding.hadInvisible {
					if binding.entry.canonical != protected.canonical ||
						binding.marker.raw != "1" {
						failures <- fmt.Errorf("incoherent protected capture")
						return
					}
				} else if binding.entry.raw != "PUBLIC" ||
					binding.entry.canonical != nil {
					failures <- fmt.Errorf("incoherent public capture")
					return
				}

				full := snapshotSigilEntries(parent)
				backing := fixtureBacking(full)

				entry, exists := backing["value"]

				if !exists {
					failures <- fmt.Errorf("complete snapshot lost binding")
					return
				}

				marker, invisible := backing[sicInvisibleMetaPrefix+"value"]

				if invisible {
					if entry != protected ||
						marker != (sigilEntry{raw: "1"}) {
						failures <- fmt.Errorf("incoherent complete snapshot")
						return
					}
				} else if entry != (sigilEntry{raw: "PUBLIC"}) {
					failures <- fmt.Errorf("invalid public snapshot")
					return
				}

				child := newVisibleSigilSnapshot(parent)
				entries := fixtureBacking(child)

				if entry, exists := entries["value"]; exists &&
					entry != (sigilEntry{raw: "PUBLIC"}) {
					failures <- fmt.Errorf("visible snapshot inconsistent")
					return
				}

				if _, exists := entries[sicInvisibleMetaPrefix+"value"]; exists {
					failures <- fmt.Errorf("unexpected inherited metadata")
					return
				}

				writeSigilEntry(child, "value", "LOCAL")
			}
		}()
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	final := fixtureBacking(parent)["value"]

	if final != (sigilEntry{raw: "PUBLIC"}) {
		t.Fatal("final completed parent state incorrect")
	}

	if _, exists := fixtureBacking(parent)[sicInvisibleMetaPrefix+"value"]; exists {
		t.Fatal("final predecessor restoration incomplete")
	}
}

// Exercise real request-environment acquisition while the
// parent computational owner changes its bindings.
func TestCEASynchronizationRequestBoundary(t *testing.T) {
	parent := newSigilTable()

	storeSigilBinding(
		parent, "reading", sigilEntry{raw: "INITIAL"}, false,
	)

	initial := captureSigilBinding(parent, "reading")

	const readers = 8
	const iterations = 1000

	start := make(chan struct{})
	failures := make(chan error, readers)
	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		<-start

		for i := 0; i < iterations; i++ {
			storeSigilBinding(
				parent, "reading",
				sigilEntry{raw: "TEMPORARY"}, true,
			)

			restoreSigilBinding(
				parent, "reading", initial,
			)
		}

		writeSigilEntry(parent, "reading", "COMPLETED")
	}()

	for worker := 0; worker < readers; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			<-start

			for i := 0; i < iterations; i++ {
				child := newAltarRequestEnvironment(
					parent, nil,
				)

				value, exists := fixtureLookupSigilEntry(
					child, "reading",
				)

				if exists && value != "INITIAL" &&
					value != "COMPLETED" {
					failures <- fmt.Errorf("request snapshot inconsistent")
					return
				}

				writeSigilEntry(child, "reading", "LOCAL")
			}
		}()
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	for i := 0; i < 32; i++ {
		child := newAltarRequestEnvironment(parent, nil)

		value, exists := fixtureLookupSigilEntry(
			child, "reading",
		)

		if !exists || value != "COMPLETED" {
			t.Fatal("completed parent update not observed")
		}
	}
}

// The live traversal owner can mutate without recursive
// locking while other goroutines acquire read-only snapshots.
func TestCEASynchronizationLiveOwner(t *testing.T) {
	parent := newSigilTable()

	for i := 0; i < 256; i++ {
		writeSigilEntry(
			parent, fmt.Sprintf("value_%d", i), "1",
		)
	}

	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < 4; worker++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			<-start

			for i := 0; i < 500; i++ {
				_ = newVisibleSigilSnapshot(parent)
			}
		}()
	}

	close(start)

	visits := 0

	rangeSigilEntries(parent, func(name, value string) {
		if value != "1" {
			t.Error("unexpected traversal payload")
		}

		deleteSigilEntry(parent, name)
		visits++
	})

	wg.Wait()

	if visits != 256 || countSigilEntries(parent) != 0 {
		t.Fatal("live owner deletion semantics changed")
	}
}

// Source capture and destination commit must not introduce
// a lock-order cycle between independent environments.
func TestCEASynchronizationCrossCopy(t *testing.T) {
	a := newSigilTable()
	b := newSigilTable()

	writeSigilEntry(a, "A", "one")
	writeSigilEntry(b, "B", "two")

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		for i := 0; i < 1000; i++ {
			copySigilEntries(a, b)
		}
	}()

	go func() {
		defer wg.Done()

		for i := 0; i < 1000; i++ {
			copySigilEntries(b, a)
		}
	}()

	wg.Wait()

	for _, env := range []sigilTable{a, b} {
		if got, _ := fixtureLookupSigilEntry(
			env, "A",
		); got != "one" {
			t.Fatal("A missing after merge")
		}

		if got, _ := fixtureLookupSigilEntry(
			env, "B",
		); got != "two" {
			t.Fatal("B missing after merge")
		}

		copySigilEntries(env, env)
		cloneVisibleSigils(env, env)
	}
}
