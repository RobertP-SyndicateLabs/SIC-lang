package compiler

// Isolated qualification measurement: public preview API versus the same
// ordinary named WORK invocation using independently canonical-checked source.
// This is not the public MAIN/CLI boundary or a cross-language comparison.
import (
	"context"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func previewMeasureCheck(src string) (*canonical.Undertaking, error) {
	m, e := canonical.Check(src, previewFile)
	if e != nil {
		return nil, e
	}
	for i := range m.Works {
		if m.Works[i].Name == "Compute" {
			return &m.Works[i], nil
		}
	}
	return nil, fmt.Errorf("missing WORK")
}
func previewMeasureCanonical(ctx context.Context, w *canonical.Undertaking, args []string) (out string, err error) {
	life := newExecutionLifetime(ctx)
	if err = life.err(); err != nil {
		return
	}
	typed := make([]canonicalArgument, len(args))
	for i, a := range args {
		v, e := parseInteger(a)
		if e != nil {
			return "", e
		}
		typed[i] = canonicalArgument{value: valueFromInteger(v)}
	}
	e := &canonicalExecutor{ownsCheckedTree: true, name: previewFile, output: io.Discard, lifetime: life, boundedSteps: true, stepAllowance: canonicalMaxSteps}
	defer func() {
		if x := recover(); x != nil {
			if a, ok := x.(canonicalAbort); ok {
				out = ""
				err = a.err
				return
			}
			panic(x)
		}
	}()
	r := e.invoke(w, typed, w.Span)
	n, ok := r.typedValue().asInteger()
	if !r.returned || !ok {
		panic("unexpected result")
	}
	e.checkLifetime(w.Span)
	return n.String(), nil
}

func TestRunicPreviewMeasurement(t *testing.T) {
	session, err := strconv.Atoi(os.Getenv("SIC_INTEGRATION_MEASURE"))
	if err != nil || session < 1 {
		t.Skip("explicitly enabled timing only")
	}
	ctx := context.Background()
	for _, shape := range []struct{ name, body string }{{"counter", r2Counter}, {"nested", r2Nested}, {"conditional", r2cConditional}, {"wide", r2cWide}} {
		for _, n := range []int{0, 512, 10000} {
			src := r1Source(shape.body)
			a := big.NewInt(20)
			want := new(big.Int)
			switch shape.name {
			case "counter":
				want.SetInt64(int64(n))
			case "nested":
				want.SetInt64(int64(n) + 20)
			case "conditional":
				for i := 0; i < n; i++ {
					if i < 20 {
						want.Add(want, big.NewInt(int64(i)))
					} else {
						want.Sub(want, big.NewInt(int64(i)))
					}
				}
			case "wide":
				a.Lsh(big.NewInt(1), 1024)
				want.Add(a, big.NewInt(int64(n)*(int64(n)+1)/2))
			}
			args := []string{a.String(), strconv.Itoa(n)}
			expected := want.String()
			p, e := PrepareRunicPreview(src, previewFile, "Compute")
			if e != nil {
				t.Fatal(e)
			}
			w, e := previewMeasureCheck(src)
			if e != nil {
				t.Fatal(e)
			}
			for _, phase := range []string{"prepared", "fresh"} {
				lanes := []string{"canonical", "runic", "canonical-noise"}
				for block := 0; block < 4; block++ {
					for pos := range lanes {
						k := (pos + max(block, 1) - 1 + session) % len(lanes)
						if session%2 == 0 {
							k = len(lanes) - 1 - k
						}
						lane := lanes[k]
						r := testing.Benchmark(func(b *testing.B) {
							b.ReportAllocs()
							for b.Loop() {
								var value string
								var err error
								if lane == "runic" {
									q := p
									if phase == "fresh" {
										q, err = PrepareRunicPreview(src, previewFile, "Compute")
									}
									if err == nil {
										value, err = q.Invoke(ctx, args)
									}
								} else {
									q := w
									if phase == "fresh" {
										q, err = previewMeasureCheck(src)
									}
									if err == nil {
										value, err = previewMeasureCanonical(ctx, q, args)
									}
								}
								if err != nil || value != expected {
									panic(fmt.Sprintf("oracle %s %d %s %s: %q %v", shape.name, n, phase, lane, value, err))
								}
							}
						})
						fmt.Printf("ROW,%d,%s,%s,%d,%d,%d,%s,%d,%.3f,%d,%d\n", session, phase, shape.name, n, block, pos, lane, r.N, float64(r.T.Nanoseconds())/float64(r.N), r.AllocedBytesPerOp(), r.AllocsPerOp())
					}
				}
			}
		}
	}
}
