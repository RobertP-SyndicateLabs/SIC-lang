package compiler

import (
	"context"
	"fmt"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestBroadAdmissionBoundedLookup(t *testing.T) {
	for _, size := range []int{0, 5000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			outer := newCanonicalFrame(nil)
			caller := newCanonicalFrame(outer)
			value := valueFromInteger(integerFromInt64(120))
			storeSigilBinding(outer.sigils, "capacity", sigilEntry{canonical: &value, responseEligible: true}, false)
			for i := 0; i < size; i++ {
				writeSigilEntry(caller.sigils, fmt.Sprintf("extra%d", i), "unused")
			}
			before := captureSigilBinding(outer.sigils, "capacity")
			for _, alter := range []bool{false, true} {
				e := &canonicalExecutor{boundedSteps: true, stepAllowance: 2}
				dst := newCanonicalFrame(nil)
				e.realizeBroadDependencies(dst, caller, []canonical.Parameter{
					{Name: "capacity", Type: "INTEGER", ToAlter: alter},
				}, canonical.Span{})
				got := captureSigilBinding(dst.sigils, "capacity")
				if e.steps != 2 || !got.existed || got.entry.canonical != &value ||
					got.entry.responseEligible || got.hadInvisible || dst.context["capacity"] == alter {
					t.Fatal("lookup accounting, representation or capability mismatch")
				}
				if captureSigilBinding(dst.sigils, "extra0").existed ||
					dst.parent != nil || dst.temporary != nil || dst.coreFrame() != nil {
					t.Fatal("undeclared environment or execution state inherited")
				}
				writeSigilEntry(dst.sigils, "capacity", "local")
				if captureSigilBinding(outer.sigils, "capacity") != before {
					t.Fatal("detached acquisition altered caller")
				}
			}
		})
	}
}

func TestBroadAdmissionRejection(t *testing.T) {
	for _, tc := range []struct {
		name string
		code string
	}{
		{"protected shadow", "C1-R005"},
		{"readonly upgrade", "C1-R005"},
		{"missing", "C1-R005"},
		{"raw", "C1-R005"},
		{"wrong type", "C1-R005"},
		{"reserved", "C1-R005"},
		{"budget", "C1-R001"},
		{"cancelled", "C1-R018"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer := newCanonicalFrame(nil)
			caller := newCanonicalFrame(outer)
			writeSigilInteger(outer.sigils, "capacity", integerFromInt64(120))
			dependency := canonical.Parameter{Name: "capacity", Type: "INTEGER", ToAlter: true}
			e := &canonicalExecutor{boundedSteps: true, stepAllowance: 2}
			switch tc.name {
			case "protected shadow":
				storeSigilBinding(caller.sigils, "capacity", sigilEntry{raw: "protected"}, true)
			case "readonly upgrade":
				outer.context = map[string]bool{"capacity": true}
			case "missing":
				dependency.Name = "absent"
			case "raw":
				writeSigilEntry(caller.sigils, "capacity", "120")
			case "wrong type":
				dependency.Type = "TEXT"
			case "reserved":
				dependency.Name = "__SIC_internal"
			case "budget":
				e.stepAllowance = 1
			case "cancelled":
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				e.lifetime = newExecutionLifetime(ctx)
			}
			dst := newCanonicalFrame(nil)
			defer func() {
				abort, ok := recover().(canonicalAbort)
				if !ok || abort.err.Code != tc.code {
					t.Fatalf("expected %s, got %#v", tc.code, abort)
				}
				if captureSigilBinding(dst.sigils, dependency.Name).existed {
					t.Fatal("rejected dependency acquired")
				}
			}()
			e.realizeBroadDependencies(dst, caller, []canonical.Parameter{dependency}, canonical.Span{})
		})
	}
}
