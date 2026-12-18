package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
)

const semanticsPath = "docs/language-design/H61_DIAGNOSTIC_SEMANTICS.json"

type reviewedIdentity struct {
	Code           string   `json:"code"`
	Family         string   `json:"family"`
	Meaning        string   `json:"meaning"`
	Representation string   `json:"representation"`
	Symbols        []string `json:"declaration_symbols"`
	ReferenceCount int      `json:"source_reference_count"`
	OmenRecovery   string   `json:"omen_recovery"`
}

type reviewedContract struct {
	SchemaVersion int                `json:"schema_version"`
	Status        string             `json:"status"`
	RegistrySHA   string             `json:"source_registry_sha256"`
	SourceSHA     map[string]string  `json:"source_sha256"`
	Identities    []reviewedIdentity `json:"identities"`
	Rules         struct {
		Frontend    string   `json:"frontend"`
		Runtime     string   `json:"runtime"`
		Omen        string   `json:"omen"`
		Choir       []string `json:"choir_precedence"`
		Altar       string   `json:"altar_disclosure"`
		Host        string   `json:"host_errors"`
		Publication string   `json:"publication"`
	} `json:"boundary_rules"`
}

func fileDigest(t *testing.T, root, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func loadReviewedContract(t *testing.T) reviewedContract {
	t.Helper()
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, semanticsPath))
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var c reviewedContract
	if err := decoder.Decode(&c); err != nil {
		t.Fatal(err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		t.Fatal("unexpected trailing JSON")
	}
	return c
}

func TestDiagnosticSemanticContractCoverage(t *testing.T) {
	root := filepath.Join("..", "..")
	c := loadReviewedContract(t)
	if c.SchemaVersion != 1 || c.Status != "reviewed_candidate_existing_semantics" ||
		c.RegistrySHA != fileDigest(t, root, registryPath) {
		t.Fatal("contract schema or source registry changed")
	}
	registry, err := inventory(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Identities) != len(registry.Identities) || len(c.Identities) != 53 {
		t.Fatal("diagnostic coverage mismatch")
	}
	required := make(map[string]bool)
	for i, x := range registry.Identities {
		entry := c.Identities[i]
		if entry.Code != x.Code || entry.Family != x.Family || strings.TrimSpace(entry.Meaning) == "" ||
			entry.ReferenceCount != len(x.References) {
			t.Fatalf("identity or source mapping changed: %s", x.Code)
		}
		symbols := make(map[string]bool)
		for _, ref := range x.References {
			required[ref.File] = true
			if ref.Constant != "" {
				symbols[ref.Constant] = true
			}
		}
		if len(symbols) != len(entry.Symbols) {
			t.Fatalf("declaration count: %s", x.Code)
		}
		for _, name := range entry.Symbols {
			if !symbols[name] {
				t.Fatalf("unknown declaration %s", name)
			}
			delete(symbols, name)
		}
		wantRep := "canonical.Diagnostic"
		if x.Family == "runtime" {
			wantRep = "CanonicalRuntimeError"
		}
		if entry.Representation != wantRep {
			t.Fatalf("representation mismatch: %s", x.Code)
		}
		wantRecovery := "not_eligible"
		if x.Code == "C1-R008" || x.Code == "C1-R013" {
			wantRecovery = "matched_named_consequence_only"
		}
		if entry.OmenRecovery != wantRecovery {
			t.Fatalf("invalid recovery classification: %s", x.Code)
		}
	}
	err = filepath.WalkDir(filepath.Join(root, "canonical"), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			required[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(required) != len(c.SourceSHA) {
		t.Fatal("reviewed source set changed")
	}
	for path := range required {
		if c.SourceSHA[path] != fileDigest(t, root, path) {
			t.Fatalf("reviewed diagnostic source changed: %s", path)
		}
	}
	if c.Rules.Frontend != "lexical_structural_semantic_rejections_before_manuscript_effects" ||
		c.Rules.Runtime != "retain_code_source_span_cause_and_associated_observation" ||
		c.Rules.Omen != "R008_or_R013_and_matching_CanonicalOmen_cause_only" ||
		c.Rules.Altar != "host_termination_first_then_generic_http_internal_error" ||
		c.Rules.Host != "unwrapped_host_errors_may_exist_outside_canonical_execution_boundary" ||
		c.Rules.Publication != "historical_and_candidate_enforcement_retained" ||
		!reflect.DeepEqual(c.Rules.Choir, []string{"unexpected_panic", "parent_lifetime", "R018_in_source_order", "R001_in_source_order", "other_failures_in_source_order"}) {
		t.Fatal("boundary mapping changed")
	}
}

const semanticHeader = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL DiagnosticContract.
MODE CHANT.
PROFILE CIVIL.
WORK MAIN:
`

func specimen(body string) string { return semanticHeader + body + "\nCEASE WORK.\n" }

func TestDiagnosticContractFrontendExecution(t *testing.T) {
	for _, tc := range []struct{ body, code string }{
		{"SAY: @", "C1-L003"},
		{"LET SIGIL x BE 10", "C1-P001"},
		{"SAY: missing", "C1-S004"},
		{"SIGIL x AS INTEGER BE \"TEXT\"", "C1-S005"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var output bytes.Buffer
			source := specimen(tc.body)
			_, checkErr := canonical.Check(source, "contract.sic")
			err := compiler.ExecuteCanonical(source, "contract.sic", &output)
			var check, actual *canonical.Diagnostic
			if !errors.As(checkErr, &check) || !errors.As(err, &actual) ||
				string(actual.Code) != tc.code || actual.Source != "contract.sic" ||
				actual.Span.Start.Line < 1 || actual.Span.Start.Column < 1 ||
				*actual != *check || output.Len() != 0 {
				t.Fatalf("frontend admission or diagnostic changed: %v / %v / %q", checkErr, err, output.String())
			}
		})
	}
}

func TestDiagnosticContractRuntimeExecution(t *testing.T) {
	for _, tc := range []struct{ body, code, omen string }{
		{"SAY: 1 / 0", "C1-R010", ""},
		{"RAISE OMEN \"explicit_failure\"", "C1-R008", "explicit_failure"},
		{"SAY: OBSERVE \"memory.available\"", "C1-R020", ""},
		{"ALTAR AT \"127.0.0.1:0\":\nROUTE GET \"/health\" TO ANSWER \"READY\"\nCEASE ALTAR", "C1-R019", ""},
		{"INVISIBLE SIGIL secret AS INTEGER BE 2\nSAY: 10 / secret", "C1-R021", ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var output bytes.Buffer
			source := specimen(tc.body)
			if _, err := canonical.Check(source, "runtime.sic"); err != nil {
				t.Fatalf("specimen failed admission: %v", err)
			}
			err := compiler.ExecuteCanonical(source, "runtime.sic", &output)
			var actual *compiler.CanonicalRuntimeError
			if !errors.As(err, &actual) || actual.Code != tc.code || actual.Source != "runtime.sic" ||
				actual.Span.Start.Line < 1 || actual.Span.Start.Column < 1 ||
				actual.Cause == nil || errors.Unwrap(actual) != actual.Cause || output.Len() != 0 {
				t.Fatalf("runtime mapping changed: %v / %q", err, output.String())
			}
			var omen *compiler.CanonicalOmen
			if tc.omen != "" {
				if !errors.As(err, &omen) || omen.Name != tc.omen {
					t.Fatalf("named consequence lost: %v", err)
				}
			} else if errors.As(err, &omen) {
				t.Fatal("unexpected recoverable cause")
			}
		})
	}
}

type rejectingWriter struct{ failure error }

func (w rejectingWriter) Write(p []byte) (int, error) { return 0, w.failure }

type cancellingWriter struct {
	cancel context.CancelFunc
	output bytes.Buffer
}

func (w *cancellingWriter) Write(p []byte) (int, error) {
	n, err := w.output.Write(p)
	w.cancel()
	return n, err
}

func TestDiagnosticContractHostBoundary(t *testing.T) {
	sentinel := errors.New("fixture output rejection")
	err := compiler.ExecuteCanonical(specimen("SAY: 1"), "writer.sic", rejectingWriter{sentinel})
	var actual *compiler.CanonicalRuntimeError
	if !errors.As(err, &actual) || actual.Code != "C1-R007" || !errors.Is(err, sentinel) {
		t.Fatalf("writer cause lost: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var output bytes.Buffer
	err = compiler.ExecuteCanonicalContext(ctx, "malformed", "cancel.sic", &output)
	actual = nil
	if !errors.Is(err, context.Canceled) || errors.As(err, &actual) || output.Len() != 0 {
		t.Fatalf("pre-entry host cancellation boundary changed: %v", err)
	}

	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	writer := &cancellingWriter{cancel: cancel}
	err = compiler.ExecuteCanonicalContext(ctx, specimen("SAY: 1\nSAY: 2"), "cancel.sic", writer)
	actual = nil
	if !errors.As(err, &actual) || actual.Code != "C1-R018" ||
		!errors.Is(err, context.Canceled) || writer.output.String() != "1\n" {
		t.Fatalf("in-execution cancellation changed: %v / %q", err, writer.output.String())
	}
}
