package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"testing"
	"time"
)

type h64Contract struct {
	Schema int
	Logic  []struct{ ID, Expression, Historical, Canonical string }
	JSON   []struct{ ID, Raw, Refined, Domain, Typed string }
	Time   []struct {
		ID, Unit      string
		Seconds       float64
		Amount, Nanos int64
	}
}

func h64Read(t *testing.T) h64Contract {
	t.Helper()
	raw, err := os.ReadFile("../docs/language-design/H64_COMPATIBILITY.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var c h64Contract
	if err := d.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if d.Decode(new(any)) != io.EOF || c.Schema != 1 || len(c.Logic) != 8 || len(c.JSON) != 8 || len(c.Time) != 6 {
		t.Fatal("compatibility inventory drift")
	}
	seen := map[string]bool{}
	check := func(id string) {
		if id == "" || seen[id] {
			t.Fatalf("invalid case ID %q", id)
		}
		seen[id] = true
	}
	for _, v := range c.Logic {
		check(v.ID)
	}
	for _, v := range c.JSON {
		check(v.ID)
	}
	for _, v := range c.Time {
		check(v.ID)
	}
	return c
}

func h64Tokens(s string) []Token {
	l := NewLexer(s, "historical.sic")
	var tokens []Token
	for tok := l.NextToken(); tok.Type != TOK_EOF; tok = l.NextToken() {
		tokens = append(tokens, tok)
	}
	return tokens
}

func h64Canonical(t *testing.T, body, want string) {
	t.Helper()
	var out bytes.Buffer
	err := ExecuteCanonical(canonicalFixture(body), "compatibility.sic", &out)
	var f *CanonicalRuntimeError
	switch want {
	case "C1-R010", "C1-R003", "invalid_json":
		code := want
		if want == "invalid_json" {
			code = "C1-R008"
		}
		if !errors.As(err, &f) || f.Code != code || out.Len() != 0 {
			t.Fatalf("%s: want %s got %v / %q", body, want, err, out.String())
		}
		if want == "invalid_json" {
			var omen *CanonicalOmen
			if !errors.As(err, &omen) || omen.Name != want {
				t.Fatalf("wrong JSON consequence %v", err)
			}
		}
	default:
		if err != nil || out.String() != want+"\n" {
			t.Fatalf("%s: want %q got %q / %v", body, want, out.String(), err)
		}
	}
}

func TestH6CompatibilityEvaluation(t *testing.T) {
	for _, v := range h64Read(t).Logic {
		t.Run(v.ID, func(t *testing.T) {
			tokens := normalizeExprTokens(h64Tokens(v.Expression))
			i := 0
			got, err := parseOr(&Program{}, tokens, &i, newSigilTable())
			var result string
			switch {
			case err != nil:
				result = err.Error()
			case i != len(tokens):
				t.Fatalf("historical prefix only %d/%d", i, len(tokens))
			case got.kind == exprBool:
				result = strconv.FormatBool(got.asBool())
			case got.kind == exprFloat:
				f, ok := got.asFloat()
				if !ok {
					t.Fatal("missing numeric result")
				}
				result = strconv.FormatFloat(f, 'g', -1, 64)
			default:
				t.Fatalf("unexpected kind %v", got.kind)
			}
			if result != v.Historical {
				t.Fatalf("H64_HISTORICAL_MISMATCH got=%q want=%q", result, v.Historical)
			}
			h64Canonical(t, "SAY: "+v.Expression, v.Canonical)
		})
	}
}

func TestH6CompatibilityJSON(t *testing.T) {
	for _, v := range h64Read(t).JSON {
		t.Run(v.ID, func(t *testing.T) {
			result, err := compactJSONText(v.Raw)
			if v.Refined == "invalid_json" {
				if err == nil {
					t.Fatal("invalid historical input accepted")
				}
			} else if err != nil || result != v.Refined {
				t.Fatalf("historical refinement: %q %v", result, err)
			}
			q := strconv.Quote(v.Raw)
			h64Canonical(t, "SAY: REFINE JSON FROM "+q, v.Refined)
			h64Canonical(t, "SIGIL specimen BE MANIFEST "+q+" AS JSON TO YIELD "+v.Domain+"\nSAY: INSCRIBE specimen AS JSON", v.Typed)
		})
	}
}

func TestH6CompatibilityTime(t *testing.T) {
	for _, v := range h64Read(t).Time {
		t.Run(v.ID, func(t *testing.T) {
			a, err := historicalTemporalDuration(makeFloat(v.Seconds))
			b, other := exactTemporalDuration(integerFromInt64(v.Amount), v.Unit)
			if err != nil || other != nil || int64(a) != v.Nanos || a != b {
				t.Fatalf("conversion mismatch %v %v / %v %v", a, err, b, other)
			}
			h64Canonical(t, fmt.Sprintf("AWAIT 0 %s\nAWAIT 0 %sS\nSAY: 1", v.Unit, v.Unit), "1")
		})
	}
	for _, s := range []string{"SLEEP 0.", "SLEEP FOR 0 SECONDS."} {
		tokens := h64Tokens(s)
		p := &Program{}
		p.lifetime = newExecutionLifetime(context.Background())
		n, err := execSleep(p, tokens, 0, newSigilTable())
		if err != nil || n != len(tokens) {
			t.Fatalf("%s: consumed %d/%d, %v", s, n, len(tokens), err)
		}
	}
	for _, n := range []int64{-1, math.MaxInt64} {
		if _, err := historicalTemporalDuration(makeInt(n)); err == nil {
			t.Fatal("historical seconds admitted", n)
		}
		if _, err := exactTemporalDuration(integerFromInt64(n), "SECOND"); err == nil {
			t.Fatal("canonical seconds admitted", n)
		}
	}
	for _, n := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.5} {
		if _, err := historicalTemporalDuration(makeFloat(n)); err == nil {
			t.Fatal("invalid historical duration", n)
		}
	}
	if got, err := historicalTemporalDuration(makeFloat(0.0000000015)); err != nil || got != time.Nanosecond {
		t.Fatalf("fractional nanosecond conversion %v %v", got, err)
	}
	h64Canonical(t, "AWAIT -1 SECONDS", "C1-R003")
}

func TestH6CompatibilityCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	l := newExecutionLifetime(ctx)
	if _, err := refineJSONWithLifetime(l, "{"); !errors.Is(err, context.Canceled) {
		t.Fatalf("JSON cancellation: %v", err)
	}
	if err := l.wait(time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("wait cancellation: %v", err)
	}
}
