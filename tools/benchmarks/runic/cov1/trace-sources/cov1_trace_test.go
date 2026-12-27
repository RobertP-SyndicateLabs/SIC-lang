package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"os"
	"reflect"
	"testing"
)

type cov1EventRow struct {
	Kind     string
	Span     canonical.Span
	ValueSHA string
}

func cov1TraceRun(p *r3bPrivate, w *canonical.Undertaking, args []string, budget, at int, runic bool, events *[]cov1EventRow) (f previewFingerprint) {
	ctx := &previewPoll{Context: context.Background(), at: at}
	life := newExecutionLifetime(ctx)
	var out bytes.Buffer
	e := &canonicalExecutor{ownsCheckedTree: true, name: previewFile, output: &out, lifetime: life, boundedSteps: true, stepAllowance: budget}
	e.cov1Event = func(kind string, span canonical.Span, value string) {
		*events = append(*events, cov1EventRow{kind, span, fmt.Sprintf("%x", sha256.Sum256([]byte(value)))})
	}
	if runic {
		e.runicPreview = p
	}
	var err error
	defer func() {
		if x := recover(); x != nil {
			if a, ok := x.(canonicalAbort); ok {
				err = a.err
				f.value = ""
				f.returned = false
			} else {
				panic(x)
			}
		}
		if err != nil {
			f.err = err.Error()
			f.cancelled = errors.Is(err, context.Canceled)
			f.limit = errors.Is(err, errIntegerLimit)
			var a *CanonicalRuntimeError
			if errors.As(err, &a) {
				f.code = a.Code
				f.cause = fmt.Sprint(a.Cause)
				f.causeType = fmt.Sprintf("%T", a.Cause)
				f.source = a.Source
				f.span = a.Span
				f.observation = a.observation != nil
			}
		}
		f.output = out.String()
		f.steps = e.steps
		f.polls = ctx.n
		f.calls = e.calls
	}()
	if err = life.err(); err != nil {
		return
	}
	typed := make([]canonicalArgument, len(args))
	for i, s := range args {
		v, x := parseInteger(s)
		if x != nil {
			panic(x)
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	r := e.invoke(w, typed, w.Span)
	if !r.returned {
		panic("missing result")
	}
	n, ok := r.typedValue().asInteger()
	if !ok {
		panic("domain")
	}
	e.checkLifetime(w.Span)
	f.value = n.String()
	f.returned = true
	f.observation = r.typedValue().observation != nil
	return
}

func TestCOV1OrderedTrace(t *testing.T) {
	file, e := os.Create(os.Getenv("SIC_COV1_EVIDENCE") + "/ordered-traces.jsonl")
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	count, visits, bindings, commits, clears := 0, 0, 0, 0, 0
	for _, r := range cov1Prefixes(t) {
		p, w := cov1Prepare(t, r.Source)
		compare := func(b, at int) previewFingerprint {
			var x, y []cov1EventRow
			a := cov1TraceRun(p.plan, w, r.Args, b, at, false, &x)
			z := cov1TraceRun(p.plan, p.plan.work, r.Args, b, at, true, &y)
			if a != z || !reflect.DeepEqual(x, y) {
				idx := 0
				for idx < len(x) && idx < len(y) && x[idx] == y[idx] {
					idx++
				}
				t.Fatalf("%s b=%d at=%d mismatch events at %d, canonical len=%d Runic len=%d canonical=%+v Runic=%+v\nx=%+v\ny=%+v", r.Name, b, at, idx, len(x), len(y), a, z, x, y)
			}
			count++
			visits += len(x)
			for _, v := range x {
				switch v.Kind {
				case "bind":
					bindings++
				case "commit":
					commits++
				case "clear":
					clears++
				}
			}
			if err := enc.Encode(struct {
				Name       string
				Budget, At int
				Events     []cov1EventRow
			}{r.Name, b, at, x}); err != nil {
				t.Fatal(err)
			}
			return a
		}
		full := compare(1000, 0)
		for b := 0; b <= full.steps+1; b++ {
			compare(b, 0)
		}
		for at := 1; at <= full.polls+1; at++ {
			compare(1000, at)
			compare(1, at)
		}
		for b := 0; b <= full.steps+1; b++ {
			for _, at := range []int{b + 1, b + 2, b + 3} {
				compare(b, at)
			}
		}
	}
	t.Logf("COV1_TRACE %d independently equal ordered traces of %d events; binds=%d commits=%d clears=%d", count, visits, bindings, commits, clears)
}
