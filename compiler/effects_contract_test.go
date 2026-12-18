package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

type h65Case struct {
	ID, Source, Output, Code, Omen, Order string
}

func h65Failure(t *testing.T, err error, code, omen string) {
	t.Helper()
	if code == "" {
		if err != nil {
			t.Fatalf("unexpected failure: %v", err)
		}
		return
	}
	var f *CanonicalRuntimeError
	if !errors.As(err, &f) || f.Code != code || f.Cause == nil || f.Span.Start.Line < 1 {
		t.Fatalf("want %s, got %v", code, err)
	}
	var named *CanonicalOmen
	if errors.As(err, &named) {
		if omen == "" || named.Name != omen {
			t.Fatalf("unexpected OMEN %q", named.Name)
		}
	} else if omen != "" {
		t.Fatalf("missing OMEN %s", omen)
	}
}

func TestH6EffectsManuscripts(t *testing.T) {
	raw, err := os.ReadFile("../docs/language-design/H65_EFFECTS.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var c struct {
		Schema int
		Cases  []h65Case
	}
	if err := d.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if d.Decode(new(any)) != io.EOF || c.Schema != 1 || len(c.Cases) != 16 {
		t.Fatal("effect inventory drift")
	}
	seen := map[string]bool{}
	for _, v := range c.Cases {
		if seen[v.ID] || v.ID == "" || v.Source == "" || (v.Order != "exact" && v.Order != "unordered-lines") {
			t.Fatal("invalid effect case", v.ID)
		}
		seen[v.ID] = true
		t.Run(v.ID, func(t *testing.T) {
			var out bytes.Buffer
			err := ExecuteCanonical(v.Source, v.ID+".sic", &out)
			h65Failure(t, err, v.Code, v.Omen)
			got := out.String()
			if v.Order == "unordered-lines" {
				if !strings.HasSuffix(got, "\n") {
					t.Fatal("incomplete writer output")
				}
				lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
				sort.Strings(lines)
				got = strings.Join(lines, "\n") + "\n"
			}
			if got != v.Output {
				t.Fatalf("H65_OUTPUT_MISMATCH got=%q want=%q", got, v.Output)
			}
		})
	}
}

type h65Writer struct {
	cancel context.CancelFunc
	fail   error
	calls  int
	out    bytes.Buffer
}

func (w *h65Writer) Write(p []byte) (int, error) {
	w.calls++
	if w.cancel != nil {
		w.cancel()
	}
	if w.fail != nil {
		n := min(2, len(p))
		w.out.Write(p[:n])
		return n, w.fail
	}
	return w.out.Write(p)
}

func TestH6EffectsHostBoundary(t *testing.T) {
	for _, verb := range []string{"SAY", "SCRIBE"} {
		for _, mode := range []string{"partial", "cancel", "both"} {
			t.Run(verb+"-"+mode, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				w := &h65Writer{}
				cause := errors.New("writer refused remainder")
				want := "first\n"
				if verb == "SCRIBE" {
					want = "[SIC SCRIBE] first\n"
				}
				code := "C1-R007"
				if mode != "partial" {
					w.cancel = cancel
					code = "C1-R018"
				}
				if mode != "cancel" {
					w.fail = cause
					want = want[:2]
				}
				err := ExecuteCanonicalContext(ctx, canonicalFixture(verb+": \"first\"\nSAY: \"later\""), "effects.sic", w)
				h65Failure(t, err, code, "")
				if mode == "partial" && !errors.Is(err, cause) {
					t.Fatal("lost writer failure")
				}
				if mode != "partial" && !errors.Is(err, context.Canceled) {
					t.Fatal("lost cancellation")
				}
				if w.calls != 1 || w.out.String() != want {
					t.Fatalf("writes=%d bytes=%q want=%q", w.calls, w.out.String(), want)
				}
			})
		}
	}
}

func TestH6EffectsCoordination(t *testing.T) {
	for _, kind := range []string{"WEAVE", "CHOIR"} {
		t.Run(kind, func(t *testing.T) {
			works := choirRecoveryDefinitions(t, kind+":\nSUMMON WORK Number TO YIELD SIGIL first\nSUMMON WORK Fail TO YIELD SIGIL failed\nSUMMON WORK Notice\nCEASE "+kind+"\n")
			var out bytes.Buffer
			e := &canonicalExecutor{name: "coordination.sic", works: works, output: &out, lifetime: newExecutionLifetime(context.Background())}
			frame := newCanonicalFrame(nil)
			frame.beginLifetime()
			defer frame.restoreLifetime()
			failure := choirRecoveryExecuteFrame(e, works["MAIN"].Body, frame)
			if failure == nil {
				t.Fatal("failure suppressed")
			}
			h65Failure(t, failure, "C1-R008", "first_failure")
			_, entry, first := frame.resolve("first")
			if _, _, failed := frame.resolve("failed"); failed {
				t.Fatal("failed capture escaped")
			}
			if kind == "CHOIR" {
				if first {
					t.Fatal("partial collective capture")
				}
				if got := out.String(); got != "failure reached\nnotice\n" && got != "notice\nfailure reached\n" {
					t.Fatalf("worker effects %q", got)
				}
			} else if !first || entry.canonical == nil || !entry.canonical.identical(valueFromInt64(35)) || out.String() != "failure reached\n" {
				t.Fatalf("sequential effects: first=%v output=%q", first, out.String())
			}
		})
	}
}

func TestH6EffectsAltarOwnership(t *testing.T) {
	source := strings.Replace(canonicalAltarSource("127.0.0.1:0"), "SAY: \"MAIN COMPLETE\"", "RAISE OMEN \"after_activation\"", 1)
	service, err := ExecuteCanonicalWithAltar(context.Background(), source, "ownership.sic", io.Discard)
	if service != nil {
		t.Cleanup(func() { stopCanonicalAltar(t, service) })
	}
	h65Failure(t, err, "C1-R008", "after_activation")
	if service == nil || service.BoundAddress() == "" {
		t.Fatal("host lost service")
	}
	transport := &http.Transport{DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	for _, v := range []struct {
		path   string
		status int
		body   string
	}{
		{"/reading", 200, "INITIAL\n"}, {"/private", 500, "internal error\n"}, {"/failure", 500, "internal error\n"}, {"/health", 200, "ALIVE\n"},
	} {
		res, err := client.Get("http://" + service.BoundAddress() + v.path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, 4096))
		res.Body.Close()
		if err != nil || res.StatusCode != v.status || string(body) != v.body {
			t.Fatalf("%s: status=%d bytes=%d err=%v", v.path, res.StatusCode, len(body), err)
		}
	}
	stopCanonicalAltar(t, service)
}
