package compiler

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"testing"
)

type r4c1Row struct {
	Name                               string
	N, Budget, At, Steps, Polls, Calls int
	Code, Cause                        string
	Span                               [2]int
	LastA, LastB, Value, Init          string
	Binds, Clears                      int
}
type r4c1Event struct {
	Kind  string
	Slot  int
	Live  bool
	Value string
}

func r4c1Hash(s string) string {
	if s == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
}
func r4c1TraceRun(p *r3bPrivate, args []string, budget, at int, api, events bool) (row r4c1Row, ordered []r4c1Event, visits int, kinds uint64) {
	ctx := &previewPoll{Context: context.Background(), at: at}
	life := newExecutionLifetime(ctx)
	e := &canonicalExecutor{ownsCheckedTree: true, name: previewFile, output: io.Discard, lifetime: life, boundedSteps: true, stepAllowance: budget, runicPreview: p}
	row.Budget, row.At = budget, at
	row.LastA, row.LastB = r4c1Hash(args[0]), r4c1Hash(args[1])
	e.r4c1Visit = func(pc int, k uint8) {
		visits++
		kinds |= uint64(1) << k
		if events {
			if k >= 24 && k <= 27 {
				k -= 10
			}
			ordered = append(ordered, r4c1Event{"PC", pc, false, strconv.Itoa(int(k))})
		}
	}
	e.r4c1Trace = func(k string, i int, live bool, x sicInteger) {
		if events {
			ordered = append(ordered, r4c1Event{k, i, live, x.String()})
		}
		if k == "exit" && live {
			if i == 0 {
				row.LastA = r4c1Hash(x.String())
			}
			if i == 1 {
				row.LastB = r4c1Hash(x.String())
			}
		}
		if i == 2 {
			if k == "bind" && live {
				row.Init = r4c1Hash(x.String())
				row.Binds++
			}
			if k == "clear" && !live {
				row.Clears++
			}
		}
	}
	defer func() {
		if x := recover(); x != nil {
			a, ok := x.(canonicalAbort)
			if !ok {
				panic(x)
			}
			row.Code, row.Cause = a.err.Code, fmt.Sprint(a.err.Cause)
			row.Span = [2]int{a.err.Span.Start.Offset, a.err.Span.End.Offset}
			row.Value = ""
		}
		row.Steps, row.Polls, row.Calls = e.steps, ctx.n, e.calls
	}()
	if api {
		if err := life.err(); err != nil {
			// Pre-invocation host cancellation is not a source diagnostic.
			row.Cause = err.Error()
			return
		}
	}
	typed := make([]canonicalArgument, len(args))
	for i, a := range args {
		v, err := parseInteger(a)
		if err != nil {
			panic(err)
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	result := e.invoke(p.work, typed, p.work.Span)
	n, ok := result.typedValue().asInteger()
	if !ok || !result.returned {
		panic("trace result invariant")
	}
	if api {
		e.checkLifetime(p.work.Span)
	}
	row.Value = r4c1Hash(n.String())
	return
}

var r4c1CLQBodies = map[string]string{
	"ledger":    "REPEAT WHILE b > 0:\na BECOMES a + b\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a",
	"threshold": "REPEAT WHILE b > 0:\nSIGIL x AS INTEGER BE b + 1\nDISCERN x > 50:\nDISCERN x > 500:\na BECOMES a + x\nOTHERWISE:\na BECOMES a - x\nCEASE DISCERN\nOTHERWISE:\na BECOMES a + 1\nCEASE DISCERN\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a",
	"promotion": "REPEAT WHILE b > 0:\na BECOMES a + b\na BECOMES a - b\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a",
	"wide":      "REPEAT WHILE b > 0:\na BECOMES a + b\na BECOMES a - b\nb BECOMES b - 1\nCEASE REPEAT\nBESTOW a",
	"ceiling":   "REPEAT WHILE b > 0:\nb BECOMES b - 1\nCEASE REPEAT\na BECOMES a + 1\na BECOMES a * 2\nBESTOW a",
}

func r4c1CLQArgs(name string, n int) []string {
	a := big.NewInt(2)
	bits := 0
	switch name {
	case "promotion":
		bits = 63
	case "wide":
		bits = 1024
	case "ceiling":
		bits = 65535
	}
	if bits > 0 {
		a.Sub(new(big.Int).Lsh(big.NewInt(1), uint(bits)), big.NewInt(1))
	}
	return []string{a.String(), strconv.Itoa(n)}
}

// Exact archived CLQ2b 6,157 outcome rows: including actual last committed
// parameters and historical fresh-local binding/expiry. Oracle is immutable
// external research evidence, not produced by this candidate.
func TestCOV1CLQ(t *testing.T) {
	f, e := os.Open(os.Getenv("R4C1_CLQ_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	plans := map[string]*RunicPreview{}
	for name, body := range r4c1CLQBodies {
		src := r1Source(body)
		p, _ := cov1Prepare(t, src)
		plans[name] = p
	}
	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() {
		var want r4c1Row
		if err := json.Unmarshal(scanner.Bytes(), &want); err != nil {
			t.Fatal(err)
		}
		p := plans[want.Name]
		args := r4c1CLQArgs(want.Name, want.N)
		row, _, _, _ := r4c1TraceRun(p.plan, args, want.Budget, want.At, false, false)
		row.Name, row.N = want.Name, want.N
		if row != want {
			t.Fatalf("CLQ row %d got %+v want %+v", count, row, want)
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 6157 {
		t.Fatal("missing oracle rows", count)
	}
	t.Logf("CLQ_ARCHIVE %d matches against pinned oracle for the COV.1 candidate route", count)
}
