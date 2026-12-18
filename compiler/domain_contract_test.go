package compiler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

type h6DomainCase struct {
	ID     string `json:"id"`
	Domain string `json:"domain"`
	Body   string `json:"body"`
	Output string `json:"output"`
	Stage  string `json:"stage"`
	Code   string `json:"code"`
	Omen   string `json:"omen"`
}

type h6DomainContract struct {
	SchemaVersion int    `json:"schema_version"`
	Status        string `json:"status"`
	Baseline      string `json:"baseline"`
	Domains       []struct {
		ID             string   `json:"id"`
		SourceSpelling []string `json:"source_spelling"`
		Identity       string   `json:"identity"`
		Operations     []string `json:"operations"`
		Rendering      string   `json:"rendering"`
	} `json:"domains"`
	Excluded []string       `json:"excluded_internal_domains"`
	Rules    []string       `json:"rules"`
	Header   string         `json:"manuscript_header"`
	Footer   string         `json:"manuscript_footer"`
	Cases    []h6DomainCase `json:"cases"`
}

func TestH6DomainManuscriptContract(t *testing.T) {
	raw, err := os.ReadFile("../docs/language-design/H62_DOMAIN_CONTRACT.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var c h6DomainContract
	if err := d.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if d.Decode(new(any)) != io.EOF {
		t.Fatal("trailing contract data")
	}
	if c.SchemaVersion != 1 || c.Status != "candidate-canonical-domain-contract" ||
		c.Baseline != "dad23df67142d79add259b6c21f08ff03612bada" ||
		len(c.Domains) != 7 || len(c.Cases) != 48 || len(c.Excluded) != 2 || len(c.Rules) == 0 ||
		c.Header == "" || c.Footer == "" {
		t.Fatal("invalid contract inventory")
	}
	domains := map[string]bool{"INTEGER": false, "FRACTION": false, "BOOLEAN": false, "TEXT": false, "CODEX": false, "LITANY": false, "VOID": false}
	for _, domain := range c.Domains {
		seen, known := domains[domain.ID]
		if !known || seen || domain.Identity == "" || len(domain.SourceSpelling) == 0 ||
			len(domain.Operations) == 0 || domain.Rendering == "" {
			t.Fatalf("invalid domain: %+v", domain)
		}
		domains[domain.ID] = true
	}
	ids := map[string]bool{}
	successes, failures := map[string]int{}, map[string]int{}
	for _, tc := range c.Cases {
		if tc.ID == "" || ids[tc.ID] || !domains[tc.Domain] || tc.Body == "" {
			t.Fatalf("invalid specimen: %+v", tc)
		}
		ids[tc.ID] = true
		if tc.Stage == "success" {
			successes[tc.Domain]++
		} else {
			failures[tc.Domain]++
		}
		t.Run(tc.ID, func(t *testing.T) {
			source := c.Header + tc.Body + c.Footer
			name := tc.ID + ".sic"
			_, checkErr := canonical.Check(source, name)
			var output bytes.Buffer
			execErr := ExecuteCanonical(source, name, &output)
			if output.String() != tc.Output {
				t.Fatalf("DOMAIN_OUTPUT_MISMATCH: got %q want %q (error %v)", output.String(), tc.Output, execErr)
			}
			switch tc.Stage {
			case "success":
				if tc.Code != "" || tc.Omen != "" || checkErr != nil || execErr != nil {
					t.Fatalf("success rejected: %v / %v", checkErr, execErr)
				}
			case "semantic":
				var expected, actual *canonical.Diagnostic
				if !errors.As(checkErr, &expected) || !errors.As(execErr, &actual) ||
					string(actual.Code) != tc.Code || *actual != *expected || actual.Source != name ||
					actual.Span.Start.Line < 1 || actual.Span.Start.Column < 1 || tc.Omen != "" || tc.Output != "" {
					t.Fatalf("semantic diagnostic mismatch: %v / %v", checkErr, execErr)
				}
			case "runtime":
				var actual *CanonicalRuntimeError
				if checkErr != nil || !errors.As(execErr, &actual) || actual.Code != tc.Code ||
					actual.Source != name || actual.Span.Start.Line < 1 || actual.Span.Start.Column < 1 ||
					actual.Cause == nil || tc.Output != "" {
					t.Fatalf("runtime mismatch: %v / %v", checkErr, execErr)
				}
				var omen *CanonicalOmen
				if tc.Omen != "" {
					if !errors.As(execErr, &omen) || omen.Name != tc.Omen {
						t.Fatalf("named consequence mismatch: %v", execErr)
					}
				} else if errors.As(execErr, &omen) {
					t.Fatalf("unexpected OMEN: %v", execErr)
				}
			default:
				t.Fatalf("unknown expected stage %q", tc.Stage)
			}
		})
	}
	for domain := range domains {
		if successes[domain] == 0 || failures[domain] == 0 {
			t.Fatalf("missing positive or negative coverage: %s", domain)
		}
	}
}

func h6DomainJSON(t *testing.T, raw string) sicValue {
	t.Helper()
	v, err := interpretStructuredJSON(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestH6DomainIdentityAndAuthoritySeparation(t *testing.T) {
	f, err := fractionFromIntegers(integerFromInt64(2), integerFromInt64(2))
	if err != nil {
		t.Fatal(err)
	}
	rational, err := valueFromFraction(f)
	if err != nil {
		t.Fatal(err)
	}
	values := []sicValue{
		valueFromInt64(1), rational, valueFromBoolean(true), valueFromText("1"),
		h6DomainJSON(t, `{"a":1}`), h6DomainJSON(t, `[1]`), valueFromVoid(),
	}
	names := []string{"INTEGER", "FRACTION", "BOOLEAN", "TEXT", "CODEX", "LITANY", "VOID"}
	for i, a := range values {
		for j, b := range values {
			if a.identical(b) != (i == j) || canonicalValueMatches(a, names[j]) != (i == j) {
				t.Fatalf("domain alias: %s / %s", names[i], names[j])
			}
		}
		b := a
		b.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
		if !a.identical(b) || !b.identical(a) || a.observation != nil || b.observation == nil {
			t.Fatalf("metadata changed identity: %s", names[i])
		}
	}
	if (sicValue{}).identical(sicValue{}) || canonicalValueMatches(valueFromFloat(1), "INTEGER") {
		t.Fatal("internal compatibility/invalid domain became canonical INTEGER")
	}
	a := new(big.Int).Lsh(big.NewInt(1), 80)
	i, err := integerFromBig(a)
	if err != nil {
		t.Fatal(err)
	}
	want := i.String()
	a.SetInt64(0)
	copy := i.bigCopy()
	copy.SetInt64(1)
	if i.String() != want {
		t.Fatal("INTEGER ownership escaped")
	}
}

func TestH6DomainStructuredOwnershipAndRoundTrip(t *testing.T) {
	fields := []structuredField{{name: "z", value: valueFromInt64(2)}, {name: "a", value: valueFromText("retained")}}
	items := []sicValue{valueFromInt64(1), valueFromVoid()}
	obj, err := valueFromCodex(fields)
	if err != nil {
		t.Fatal(err)
	}
	arr, err := valueFromLitany(items)
	if err != nil {
		t.Fatal(err)
	}
	fields[0].name = "changed"
	fields[1].value = valueFromText("changed")
	items[0] = valueFromInt64(99)
	for _, tc := range []struct {
		value sicValue
		want  string
	}{
		{obj, `{"a":"retained","z":2}`},
		{arr, `[1,null]`},
		{h6DomainJSON(t, `{"z":[null,9007199254740993],"a":false}`), `{"a":false,"z":[null,9007199254740993]}`},
	} {
		raw, err := inscribeStructuredJSON(tc.value, nil)
		if err != nil || raw != tc.want {
			t.Fatalf("inscription: %q / %v", raw, err)
		}
		if !tc.value.identical(h6DomainJSON(t, raw)) {
			t.Fatal("structured identity lost across round trip")
		}
	}
	for _, raw := range []string{`{"a":1,"\u0061":2}`, `[1.5]`, `[1e3]`, `{} []`, `["\ud800"]`} {
		if _, err := interpretStructuredJSON(raw, nil); err == nil {
			t.Fatalf("unsupported JSON accepted: %s", raw)
		}
	}
	if _, err := valueFromCodex([]structuredField{{name: "a", value: valueFromInt64(1)}, {name: "a", value: valueFromInt64(2)}}); !errors.Is(err, errStructuredDomain) {
		t.Fatal("duplicate key admitted", err)
	}
	if _, err := valueFromLitany([]sicValue{valueFromFloat(1)}); !errors.Is(err, errStructuredDomain) {
		t.Fatal("FLOAT admitted into structured payload", err)
	}
	f, err := fractionFromIntegers(integerFromInt64(1), integerFromInt64(2))
	if err != nil {
		t.Fatal(err)
	}
	rational, err := valueFromFraction(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := valueFromLitany([]sicValue{rational}); !errors.Is(err, errStructuredDomain) {
		t.Fatal("FRACTION admitted into structured payload", err)
	}
}

func TestH6DomainProvisionalRepresentationCeilings(t *testing.T) {
	if sicIntegerMaxBits != 65536 || structuredMaxDepth != 64 || structuredMaxNodes != 65536 ||
		structuredMaxBytes != 4*1024*1024 || canonicalMaxTextBytes != 4*1024*1024 {
		t.Fatal("implementation ceiling changed; review contract before adopting")
	}
	largest := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), sicIntegerMaxBits), big.NewInt(1))
	n, err := integerFromBig(largest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.add(integerFromInt64(1)); !errors.Is(err, errIntegerLimit) {
		t.Fatal("INTEGER overflow admitted", err)
	}
	f, err := fractionFromIntegers(n, integerFromInt64(1))
	if err != nil {
		t.Fatal(err)
	}
	two, err := fractionFromIntegers(integerFromInt64(2), integerFromInt64(1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.arithmetic(two, fractionMultiply); !errors.Is(err, errFractionLimit) {
		t.Fatal("FRACTION overflow admitted", err)
	}
	deep := strings.Repeat("[", structuredMaxDepth) + "0" + strings.Repeat("]", structuredMaxDepth)
	if _, err := interpretStructuredJSON(deep, nil); !errors.Is(err, errStructuredLimit) {
		t.Fatal("structured depth overflow admitted", err)
	}
}
