package compiler

import (
	"errors"
	"testing"
)

func TestStructuredJSONScalarEscapes(t *testing.T) {
	for _, raw := range []string{
		"\"\\ud800\"", "\"\\udfff\"", "\"\\ud800\\u0041\"",
		"\"\\ud800\\ud800\"", "{\"\\ud800\":1}", "[\"\\udc00\"]",
		"\"\\ud800\\\\udc00\"", "\"\\u12xz\"",
	} {
		if _, err := interpretStructuredJSON(raw, nil); !errors.Is(err, errStructuredDomain) {
			t.Fatalf("invalid scalar %q admitted: %v", raw, err)
		}
	}
	for _, tc := range []struct{ raw, want string }{
		{"\"\\ud83d\\ude42\"", "🙂"},
		{"\"\\uFFFD\"", "�"},
		{"\"\\\\ud800\"", "\\ud800"},
		{"\"\\\"\\ud83d\\ude42\"", "\"🙂"},
	} {
		value, err := interpretStructuredJSON(tc.raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := value.asText(); !ok || got != tc.want {
			t.Fatalf("scalar identity: %q != %q", got, tc.want)
		}
	}
	if _, err := interpretStructuredJSON("{\"\\ud83d\\ude42\":1,\"🙂\":2}", nil); !errors.Is(err, errStructuredDomain) {
		t.Fatal("duplicate scalar key admitted", err)
	}
}

func TestJSONScalarEscapeLifetime(t *testing.T) {
	marker := &struct{}{}
	defer func() {
		if recover() != marker {
			t.Fatal("scalar scan failed to observe cancellation check")
		}
	}()
	_, _ = interpretStructuredJSON("\"\\ud83d\\ude42\"", func() { panic(marker) })
}
