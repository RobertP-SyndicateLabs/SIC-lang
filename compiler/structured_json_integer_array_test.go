package compiler

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func readGeneralStructuredJSONForTest(raw string, check func()) (sicValue, error) {
	if len(raw) > structuredMaxBytes {
		return sicValue{}, errStructuredLimit
	}
	if !utf8.ValidString(raw) {
		return sicValue{}, errStructuredDomain
	}
	if err := validateJSONScalarEscapes(raw, check); err != nil {
		return sicValue{}, err
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	budget := structuredMaxNodes
	value, err := readStructuredJSON(decoder, 1, &budget, check)
	if err != nil {
		return sicValue{}, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return sicValue{}, errStructuredDomain
	}
	return value, nil
}

func TestStructuredIntegerArrayMatchesGeneralDecoder(t *testing.T) {
	cases := []struct {
		raw  string
		fast bool
	}{
		{"[]", true},
		{" \r\t[0, -0, [8, -7, [], 0], 9223372036854775808]\n", true},
		{strings.Repeat("[", structuredMaxDepth-1) + "[1]" + strings.Repeat("]", structuredMaxDepth-1), true},
		{"[" + strings.Repeat("9", sicIntegerMaxDecimalDigits+1) + "]", true},
		{"[" + strings.Repeat(" ", structuredIntegerArrayMaxBytes) + "1]", false},
		{"[0,1.0]", false}, {"[0,1e2]", false}, {"[0,01]", false}, {"[0,+1]", false},
		{"[0,1,]", false}, {"[0,,1]", false}, {"[[]", false}, {"[1] [2]", false},
		{"[0,\"1\"]", false}, {"[0,true,null]", false}, {"[{\"a\":0,\"\\u0061\":1}]", false},
		{"[\"\\ud800\"]", false}, {"\"unmatched", false}, {"[\xff]", false}, {"", false},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if _, got := structuredIntegerArrayStart(tc.raw); got != tc.fast {
				t.Fatalf("fast-path selection = %v, want %v", got, tc.fast)
			}
			compareStructuredJSONReaders(t, tc.raw)
		})
	}
	r := rand.New(rand.NewSource(219107))
	var array func(int) string
	array = func(depth int) string {
		var b strings.Builder
		b.WriteByte('[')
		for n, i := r.Intn(7), 0; i < n; i++ {
			if i > 0 {
				b.WriteString(",\t")
			}
			if depth < 5 && r.Intn(3) == 0 {
				b.WriteString(array(depth + 1))
			} else {
				fmt.Fprint(&b, int64(r.Uint64()))
			}
		}
		b.WriteByte(']')
		return b.String()
	}
	for i := 0; i < 700; i++ {
		raw := array(0)
		compareStructuredJSONReaders(t, raw)
		if i%5 == 0 {
			// Incomplete and trailing data retain ordinary error and polling order.
			compareStructuredJSONReaders(t, raw[:len(raw)-1])
			compareStructuredJSONReaders(t, raw+" 1")
		}
	}
}

func compareStructuredJSONReaders(t *testing.T, raw string) {
	t.Helper()
	var gotChecks, wantChecks int
	got, gotErr := interpretStructuredJSON(raw, func() { gotChecks++ })
	want, wantErr := readGeneralStructuredJSONForTest(raw, func() { wantChecks++ })
	if reflect.TypeOf(gotErr) != reflect.TypeOf(wantErr) || fmt.Sprint(gotErr) != fmt.Sprint(wantErr) || gotChecks != wantChecks {
		t.Fatalf("decoder mismatch: got (%v,%d polls), want (%v,%d polls)", gotErr, gotChecks, wantErr, wantChecks)
	}
	if wantErr == nil && !got.identical(want) {
		t.Fatal("typed identity differs")
	}
	if wantErr == nil && got.structured != nil {
		if a, b := got.structured, want.structured; a.depth != b.depth || a.nodes != b.nodes || a.bytes != b.bytes {
			t.Fatal("resource accounting differs")
		}
	}
}
