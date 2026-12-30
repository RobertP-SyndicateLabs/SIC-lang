package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const streamFixture = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL StreamQualification.
MODE CHANT.
PROFILE CIVIL.
WORK Begin MUST YIELD CODEX:
    BESTOW MANIFEST "{\"sum\":0}" AS JSON TO YIELD CODEX
CEASE WORK.
WORK Accumulate WITH SIGIL state AS CODEX, SIGIL record AS CODEX MUST YIELD CODEX:
    SIGIL sum BE EXTRACT "sum" FROM state TO YIELD INTEGER
    SIGIL n BE EXTRACT "n" FROM record TO YIELD INTEGER
    SUMMON WORK Double WITH SIGIL n TO YIELD SIGIL doubled
    SIGIL result BE "{\"sum\":" + TEXT(sum + doubled) + "}"
    BESTOW MANIFEST result AS JSON TO YIELD CODEX
CEASE WORK.
WORK Double WITH SIGIL n AS INTEGER MUST YIELD INTEGER:
    BESTOW n * 2
CEASE WORK.
WORK Conclude WITH SIGIL state AS CODEX MUST YIELD TEXT:
    SIGIL sum BE EXTRACT "sum" FROM state TO YIELD INTEGER
    BESTOW TEXT(sum)
CEASE WORK.
WORK MAIN:
CEASE WORK.
`

func TestStreamOwnedStateAccounting(t *testing.T) {
	input := "{\"n\":3}\r\n{\"n\":-4}\n{\"n\":8}\n"
	var out bytes.Buffer
	s, e := ExecuteCanonicalJSONL(nil, streamFixture, "stream.sic", strings.NewReader(input), &out)
	if e != nil || out.String() != "14\n" || s.Records != 3 || s.InputBytes != len(input) || s.WorkSteps <= 0 {
		t.Fatalf("%v %v %q", s, e, &out)
	}
	// Independently count charges through direct canonical invocation.
	m, e := canonical.Check(streamFixture, "stream.sic")
	if e != nil {
		t.Fatal(e)
	}
	w, e := streamAdmit(m)
	if e != nil {
		t.Fatal(e)
	}
	sum := 0
	call := func(name string, args ...canonicalArgument) sicValue {
		x := canonicalExecutor{ownsCheckedTree: true, works: w, output: io.Discard, lifetime: newExecutionLifetime(nil)}
		v := x.invoke(w[name], args, w[name].Span).typedValue()
		sum += x.steps
		return v
	}
	state := call("Begin")
	for _, n := range []int64{3, -4, 8} {
		row, _ := valueFromCodex([]structuredField{{"n", valueFromInt64(n)}})
		state = call("Accumulate", canonicalArgument{value: state}, canonicalArgument{value: row})
	}
	final := call("Conclude", canonicalArgument{value: state})
	if s.WorkSteps != sum || final.s != "14" {
		t.Fatal(s, sum, final)
	}
	var wg sync.WaitGroup
	for i := 1; i <= 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			var b bytes.Buffer
			s, e := ExecuteCanonicalJSONL(nil, streamFixture, "concurrent.sic", strings.NewReader(fmt.Sprintf("{\"n\":%d}\n", n)), &b)
			if e != nil || s.Records != 1 || b.String() != fmt.Sprintf("%d\n", 2*n) {
				t.Errorf("concurrent %d %v %v %q", n, s, e, &b)
			}
		}(i)
	}
	wg.Wait()
	out.Reset()
	if e := ExecuteCanonical(streamFixture, "default.sic", &out); e != nil || out.Len() != 0 {
		t.Fatal(e)
	}
	t.Logf("STREAM_STATE 32 concurrent invocations, exact charges=%d", sum)
}

func TestStreamStrictInput(t *testing.T) {
	cases := map[string]string{
		"empty-line": "\n", "truncated": "{\"n\":1}", "malformed": "{\n", "two-values": "{\"n\":1}{\"n\":2}\n",
		"duplicate": "{\"n\":1,\"n\":2}\n", "escaped-duplicate": "{\"n\":1,\"\\u006e\":2}\n",
		"invalid-utf8": "{\"n\":1,\"k\":\"\xff\"}\n", "unpaired-surrogate": "{\"n\":1,\"k\":\"\\ud800\"}\n",
		"BOM": "\xef\xbb\xbf{\"n\":1}\n", "boolean": "{\"n\":true}\n", "integer-float": "{\"n\":6.0}\n", "integer-exponent": "{\"n\":6e0}\n",
		"leading-zero": "{\"n\":01}\n", "null": "{\"n\":null}\n", "array": "[1]\n", "string": "\"x\"\n", "missing": "{}\n",
		"record-byte-limit": "{\"n\":1}" + strings.Repeat(" ", StreamMaxRecordBytes-len("{\"n\":1}")+1) + "\n",
		"nesting-limit":     "{\"n\":1,\"extra\":" + strings.Repeat("[", 65) + "0" + strings.Repeat("]", 65) + "}\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			for _, prefix := range []string{"", "{\"n\":4}\n"} {
				var out bytes.Buffer
				_, e := ExecuteCanonicalJSONL(nil, streamFixture, "strict.sic", strings.NewReader(prefix+input), &out)
				if e == nil || out.Len() != 0 {
					t.Fatalf("accepted: %v %q", e, &out)
				}
			}
		})
	}
	for _, pad := range []int{0, StreamMaxRecordBytes - len("{\"n\":1}")} {
		var out bytes.Buffer
		_, e := ExecuteCanonicalJSONL(nil, streamFixture, "strict.sic", strings.NewReader("{\"n\":1}"+strings.Repeat(" ", pad)+"\n"), &out)
		if e != nil || out.String() != "2\n" {
			t.Fatal(e, out.String())
		}
	}
	var out bytes.Buffer
	s, e := ExecuteCanonicalJSONL(nil, streamFixture, "empty.sic", strings.NewReader(""), &out)
	if e != nil || s.Records != 0 || out.String() != "0\n" {
		t.Fatal(s, e, &out)
	}
	t.Logf("STREAM_STRICT negatives=%d positive-boundaries=3", len(cases)*2)
}

func TestStreamBudgetAndLimits(t *testing.T) {
	input := "{\"n\":1}\n{\"n\":2}\n"
	var out bytes.Buffer
	s, e := ExecuteCanonicalJSONL(nil, streamFixture, "budget.sic", strings.NewReader(input), &out)
	if e != nil {
		t.Fatal(e)
	}
	want := out.String()
	base := streamLimits{2, len(input), StreamMaxWorkSteps, s.WorkSteps}
	for _, tc := range []struct {
		name string
		lim  streamLimits
		pass bool
	}{
		{"exact", base, true}, {"row", streamLimits{1, len(input), StreamMaxWorkSteps, s.WorkSteps}, false}, {"byte", streamLimits{2, len(input) - 1, StreamMaxWorkSteps, s.WorkSteps}, false}, {"total", streamLimits{2, len(input), StreamMaxWorkSteps, s.WorkSteps - 1}, false}, {"work", streamLimits{2, len(input), 1, s.WorkSteps}, false}, {"no-total", streamLimits{2, len(input), StreamMaxWorkSteps, 0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out.Reset()
			stats, e := executeCanonicalJSONL(nil, streamFixture, "budget.sic", strings.NewReader(input), &out, tc.lim)
			if (e == nil) != tc.pass || (tc.pass && out.String() != want) || (!tc.pass && out.Len() != 0) || stats.WorkSteps > tc.lim.totalSteps {
				t.Fatal(stats, e, &out)
			}
		})
	}
	for name, src := range map[string]string{
		"arithmetic": strings.Replace(streamFixture, "BESTOW n * 2", "SIGIL huge BE 2\n    REPEAT WHILE huge > 0:\n        huge BECOMES huge * huge\n    CEASE REPEAT\n    BESTOW 0", 1),
		"state":      strings.Replace(streamFixture, "BESTOW MANIFEST \"{\\\"sum\\\":0}\" AS JSON TO YIELD CODEX", "BESTOW MANIFEST \"{\\\"sum\\\":0,\\\"x\\\":\\\""+strings.Repeat("a", StreamMaxStateBytes)+"\\\"}\" AS JSON TO YIELD CODEX", 1),
		"output":     strings.Replace(streamFixture, "BESTOW TEXT(sum)", "BESTOW \""+strings.Repeat("a", StreamMaxOutputBytes+1)+"\"", 1),
		"source":     streamFixture + strings.Repeat(" ", StreamMaxSourceBytes),
	} {
		t.Run(name, func(t *testing.T) {
			out.Reset()
			_, e := ExecuteCanonicalJSONL(nil, src, "limit.sic", strings.NewReader(input), &out)
			if e == nil || out.Len() != 0 {
				t.Fatal(e, &out)
			}
			if name == "arithmetic" && !strings.Contains(e.Error(), "INTEGER") {
				t.Fatal(e)
			}
		})
	}
}

type streamReaderFunc func([]byte) (int, error)

func (f streamReaderFunc) Read(p []byte) (int, error) { return f(p) }
func TestStreamAdmissionBeforeInput(t *testing.T) {
	cases := map[string]string{
		"main":               strings.Replace(streamFixture, "WORK MAIN:\n", "WORK MAIN:\n    SAY: 7\n", 1),
		"missing":            strings.Replace(streamFixture, "WORK Begin MUST", "WORK Other MUST", 1),
		"say":                strings.Replace(streamFixture, "BESTOW n * 2", "SAY: n\n    BESTOW n * 2", 1),
		"scribe":             strings.Replace(streamFixture, "BESTOW n * 2", "SCRIBE: n\n    BESTOW n * 2", 1),
		"protected":          strings.Replace(streamFixture, "BESTOW n * 2", "INVISIBLE SIGIL secret BE n\n    BESTOW n * 2", 1),
		"ephemeral":          strings.Replace(streamFixture, "BESTOW n * 2", "EPHEMERAL SIGIL temp BE n\n    BESTOW n * 2", 1),
		"observe":            strings.Replace(streamFixture, "BESTOW n * 2", "BESTOW OBSERVE \"memory.total\"", 1),
		"sealed":             strings.Replace(streamFixture, "SIGIL n AS INTEGER MUST YIELD INTEGER:", "SIGIL n AS INTEGER SEALED BY \"credential\" MUST YIELD INTEGER:", 1),
		"lifecycle-call":     strings.Replace(streamFixture, "BESTOW n * 2", "SUMMON WORK Begin TO YIELD SIGIL seed\n    BESTOW n * 2", 1),
		"unreachable-effect": streamFixture + "\nWORK Forbidden:\n    SAY: 1\nCEASE WORK.\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			read := false
			_, e := ExecuteCanonicalJSONL(nil, src, "admission.sic", streamReaderFunc(func([]byte) (int, error) { read = true; return 0, io.EOF }), &out)
			if e == nil || read || out.Len() != 0 {
				t.Fatal(e, read, &out)
			}
		})
	}
	t.Logf("STREAM_ADMISSION %d pre-input refusals", len(cases))
}
func TestStreamCancellationAndReadFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	cancel()
	_, e := ExecuteCanonicalJSONL(ctx, streamFixture, "cancel.sic", strings.NewReader(""), &out)
	if !errors.Is(e, context.Canceled) || out.Len() != 0 {
		t.Fatal(e)
	}
	for _, after := range []bool{false, true} {
		ctx, cancel = context.WithCancel(context.Background())
		first := true
		r := streamReaderFunc(func(p []byte) (int, error) {
			if first && after {
				first = false
				return copy(p, "{\"n\":7}\n"), nil
			}
			cancel()
			return 0, io.EOF
		})
		_, e = ExecuteCanonicalJSONL(ctx, streamFixture, "cancel.sic", r, &out)
		if !errors.Is(e, context.Canceled) || out.Len() != 0 {
			t.Fatal(e)
		}
	}
	r := io.MultiReader(strings.NewReader("{\"n\":7}\n"), streamReaderFunc(func([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }))
	_, e = ExecuteCanonicalJSONL(nil, streamFixture, "read.sic", r, &out)
	if !errors.Is(e, io.ErrUnexpectedEOF) || out.Len() != 0 {
		t.Fatal(e)
	}
}
