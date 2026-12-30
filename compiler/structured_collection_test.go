package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestAPP3CollectionSyntaxAndOracle(t *testing.T) {
	// Contextual identifiers remain legal, including immediately before
	// predicates and in the WITH position of MERGE.
	canonicalExecuteFixture(t, canonicalFixture(`
SIGIL count BE "counter"
SIGIL keys BE "keyset"
SIGIL merge BE MANIFEST "{\"x\":1}" AS JSON TO YIELD CODEX
SIGIL patch BE MANIFEST "{\"x\":2,\"y\":3}" AS JSON TO YIELD CODEX
SAY: count CONTAINS "count"
SAY: keys BEGINS WITH "key"
SAY: COUNT merge
SAY: COUNT (KEYS patch)
SAY: INSCRIBE (MERGE merge WITH patch) AS JSON
SAY: INSCRIBE merge AS JSON
SAY: COUNT (MANIFEST "[]" AS JSON TO YIELD LITANY)
SAY: INSCRIBE (KEYS (MANIFEST "{\"é\":0,\"é\":0,\"\":0,\"z\":0}" AS JSON TO YIELD CODEX)) AS JSON
`), "true\ntrue\n1\n2\n{\"x\":2,\"y\":3}\n{\"x\":1}\n0\n[\"\",\"é\",\"z\",\"é\"]\n")

	rng := rand.New(rand.NewSource(7441))
	jsonString := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for seed := 0; seed < 160; seed++ {
		// Independent standard-library map overwrites; native implementation
		// uses a sorted two-way immutable union, not maps/JSON.
		left, right, expected := map[string]any{}, map[string]any{}, map[string]any{}
		for _, m := range []map[string]any{left, right} {
			for j := rng.Intn(25); j > 0; j-- {
				key := fmt.Sprintf("k%d", rng.Intn(35))
				n := rng.Int63()
				m[key] = []any{n, map[string]any{"ok": j%2 == 0, "s": "sample"}, nil}
			}
			for k, v := range m {
				expected[k] = v
			}
		}
		keys := make([]string, 0, len(expected))
		for k := range expected {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		body := fmt.Sprintf("SIGIL a BE MANIFEST %s AS JSON TO YIELD CODEX\nSIGIL b BE MANIFEST %s AS JSON TO YIELD CODEX\nSIGIL c BE MERGE a WITH b\nSAY: COUNT c\nSAY: INSCRIBE (KEYS c) AS JSON\nSAY: INSCRIBE c AS JSON\nSAY: INSCRIBE a AS JSON\nSAY: INSCRIBE b AS JSON", strconv.Quote(jsonString(left)), strconv.Quote(jsonString(right)))
		// json.Marshal and canonical inscription agree on this ASCII specimen.
		want := fmt.Sprintf("%d\n%s\n%s\n%s\n%s\n", len(expected), jsonString(keys), jsonString(expected), jsonString(left), jsonString(right))
		canonicalExecuteFixture(t, canonicalFixture(body), want)
	}
	t.Log("APP3_COLLECTION_ORACLE 160 generated immutable unions and exact nested keys/values")
}

func TestAPP3CollectionProtectionAndDomains(t *testing.T) {
	for _, body := range []string{
		"SAY: COUNT (\"abc\")", "SAY: KEYS (MANIFEST \"[]\" AS JSON TO YIELD LITANY)",
		"SAY: MERGE (MANIFEST \"{}\" AS JSON TO YIELD CODEX) WITH (MANIFEST \"[]\" AS JSON TO YIELD LITANY)",
		"SAY: MERGE (MANIFEST \"[]\" AS JSON TO YIELD LITANY) WITH (MANIFEST \"{}\" AS JSON TO YIELD CODEX)",
	} {
		var b bytes.Buffer
		src := canonicalFixture(body)
		if _, err := canonical.Check(src, "domains.sic"); err == nil {
			t.Fatalf("admitted %s", body)
		}
		if err := ExecuteCanonical(src, "domains.sic", &b); err == nil || b.Len() != 0 {
			t.Fatalf("executed %s: %v", body, err)
		}
	}
	for _, raw := range []string{`{}`, `{"a":1}`, `{"a":{"n":true}}`} {
		for _, expr := range []string{"COUNT secret", "KEYS secret", "MERGE ordinary WITH secret", "MERGE secret WITH ordinary", `MERGE (MANIFEST "invalid" AS JSON TO YIELD CODEX) WITH secret`} {
			var b bytes.Buffer
			body := fmt.Sprintf("INVISIBLE SIGIL secret BE MANIFEST %s AS JSON TO YIELD CODEX\nSIGIL ordinary BE MANIFEST \"{}\" AS JSON TO YIELD CODEX\nSIGIL result BE %s\nSAY: \"leak\"", strconv.Quote(raw), expr)
			err := ExecuteCanonical(canonicalFixture(body), "protected.sic", &b)
			var failure *CanonicalRuntimeError
			if !errors.As(err, &failure) || failure.Code != "C1-R021" || b.Len() != 0 {
				t.Fatalf("protected %s: %v", expr, err)
			}
		}
	}
	t.Log("APP3_COLLECTION_GATES 4 wrong domains, 15 protected payload-independent refusals")
}

func TestAPP3CollectionLimitsAndOwnership(t *testing.T) {
	noop := func() {}
	build := func(start, n int) sicValue {
		f := make([]structuredField, n)
		for i := range f {
			f[i] = structuredField{fmt.Sprintf("k%05d", start+i), valueFromInt64(0)}
		}
		v, err := valueFromCodex(f)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	a := build(0, 32768)
	b := build(32768, 32767)
	v, err := mergeCollections(a, b, noop)
	if err != nil || v.structured.nodes != structuredMaxNodes {
		t.Fatalf("exact nodes: %v", err)
	}
	keys, err := collectionKeys(v, noop)
	if err != nil || keys.structured.nodes != structuredMaxNodes {
		t.Fatal("keys boundary", err)
	}
	too := build(32768, 32768)
	if _, err := mergeCollections(a, too, noop); !errors.Is(err, errStructuredLimit) {
		t.Fatalf("overflow: %v", err)
	}
	// Overlapping members are not charged as retained twice; a large
	// fully overlapping input remains inside the exact output ceiling.
	over, err := mergeCollections(v, v, noop)
	if err != nil || !over.identical(v) {
		t.Fatal("overlap incorrectly bounded", err)
	}
	large := q36JSON(t, `{"a":"`+strings.Repeat("x", 2097150)+`"}`)
	large2 := q36JSON(t, `{"b":"`+strings.Repeat("y", 2097152)+`"}`)
	if _, err := mergeCollections(large, large2, noop); err != nil {
		t.Fatal("exact byte boundary", err)
	}
	large3 := q36JSON(t, `{"b":"`+strings.Repeat("y", 2097153)+`"}`)
	if _, err := mergeCollections(large, large3, noop); !errors.Is(err, errStructuredLimit) {
		t.Fatal("byte overflow", err)
	}
	orig := q36JSON(t, `{"x":{"a":[1,true,null]},"z":2}`)
	patch := q36JSON(t, `{"x":{"b":3}}`)
	want := q36JSON(t, `{"x":{"b":3},"z":2}`)
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := mergeCollections(orig, patch, noop)
			if err != nil || !result.identical(want) || result.structured == orig.structured || result.structured == patch.structured {
				t.Error("immutable union ownership", err)
			}
			// Borrowing an immutable nested field is allowed; replacement of
			// an owning binding cannot mutate any previous collection.
			result2, err := mergeCollections(result, orig, noop)
			if err != nil || !result2.identical(orig) {
				t.Error("nested retention", err)
			}
		}()
	}
	wg.Wait()
	if !orig.identical(q36JSON(t, `{"x":{"a":[1,true,null]},"z":2}`)) || !patch.identical(q36JSON(t, `{"x":{"b":3}}`)) {
		t.Fatal("input mutation")
	}
	t.Log("APP3_COLLECTION_LIMITS node/byte exact and excess boundaries; 64 concurrent immutable unions")
}

type app3PollingContext struct {
	context.Context
	cancel    context.CancelFunc
	at, calls int
}

func (c *app3PollingContext) Err() error {
	c.calls++
	if c.calls == c.at {
		c.cancel()
	}
	return c.Context.Err()
}
func TestAPP3CollectionChargesAndCancellation(t *testing.T) {
	a := q36JSON(t, `{"a":[1,2],"b":5,"c":null}`)
	b := q36JSON(t, `{"b":9,"d":true,"e":{"x":"y"}}`)
	for _, tc := range []struct {
		x       *canonical.Expression
		second  sicValue
		charges int
	}{
		{q36Unary(canonical.CollectionCountExpression, "", ""), sicValue{}, 2},
		{q36Unary(canonical.CollectionKeysExpression, "", ""), sicValue{}, 2},
		{&canonical.Expression{Kind: canonical.CollectionMergeExpression, Left: q36Ref("a"), Right: q36Ref("b")}, b, 3},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		p := &app3PollingContext{Context: ctx, cancel: cancel}
		e := &canonicalExecutor{lifetime: newExecutionLifetime(p), boundedSteps: true, stepAllowance: tc.charges}
		result, err := q36Run(e, tc.x, q36Frame(a, tc.second))
		cancel()
		if err != nil || result.value.kind == valueInvalid || e.steps != tc.charges {
			t.Fatal("exact charges", err, e.steps)
		}
		for lim := 0; lim < tc.charges; lim++ {
			e := &canonicalExecutor{boundedSteps: true, stepAllowance: lim}
			out, fail := q36Run(e, tc.x, q36Frame(a, tc.second))
			if fail == nil || fail.Code != "C1-R001" || out.value.kind != valueInvalid || e.steps != lim {
				t.Fatal("budget prefix", lim, fail, e.steps)
			}
		}
		for at := 1; at <= p.calls; at++ {
			ctx, cancel := context.WithCancel(context.Background())
			p := &app3PollingContext{Context: ctx, cancel: cancel, at: at}
			e := &canonicalExecutor{lifetime: newExecutionLifetime(p), boundedSteps: true, stepAllowance: tc.charges}
			out, fail := q36Run(e, tc.x, q36Frame(a, tc.second))
			cancel()
			if fail == nil || fail.Code != "C1-R018" || out.value.kind != valueInvalid {
				t.Fatal("cancellation prefix", at, fail)
			}
		}
		t.Logf("APP3_COLLECTION_PREFIX %s charges=%d polls=%d", tc.x.Kind, tc.charges, p.calls)
	}
}
