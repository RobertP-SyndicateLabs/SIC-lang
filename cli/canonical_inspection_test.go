package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const h66Header = "LANGUAGE \"SIC 1.0\".\nGRAMMAR CANONICAL.\nSCROLL Inspection.\nMODE CHANT.\nPROFILE CIVIL.\nWORK MAIN:\n"

func TestH6CLIStages(t *testing.T) {
	for _, v := range []struct{ cmd, body, code string }{
		{"lex", "SAY: @", "C1-L003"},
		{"parse", "LET SIGIL x BE 1", "C1-P001"},
		{"parse", "SAY: missing", ""},
		{"analyze", "SAY: missing", "C1-S004"},
		{"analyze", "SIGIL x AS INTEGER BE \"wrong\"", "C1-S005"},
		{"analyze", "SAY: 1 / 0", ""},
		{"analyze", "SAY: OBSERVE \"memory.available\"", ""},
	} {
		var out bytes.Buffer
		err := inspectCanonical(v.cmd, h66Header+v.body+"\nCEASE WORK.\n", "input.sic", &out)
		if v.code == "" {
			if err != nil || out.String() != "canonical "+v.cmd+" OK works=1\n" {
				t.Fatalf("%s %s: %v / %q", v.cmd, v.body, err, out.String())
			}
		} else {
			var d *canonical.Diagnostic
			if !errors.As(err, &d) || string(d.Code) != v.code || d.Source != "input.sic" || d.Span.Start.Line != 7 || d.Span.Start.Column < 1 || out.Len() != 0 {
				t.Fatalf("expected %s at line 7, got %v / %q", v.code, err, out.String())
			}
		}
	}
}

type h66FailWriter struct{}

func (h66FailWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestH6CLIInspectionBoundary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "with spaces.sic")
	source := h66Header + "INVISIBLE SIGIL hidden BE \"DO_NOT_PRINT\"\nSAY: hidden\nCEASE WORK.\n"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"lex", "parse", "analyze"} {
		var out, diag bytes.Buffer
		used, status := canonicalInspection(cmd, []string{"--canonical", path}, &out, &diag)
		if !used || status != 0 || diag.Len() != 0 || out.Len() == 0 || strings.Contains(out.String(), "DO_NOT_PRINT") || strings.Contains(out.String(), "hidden") {
			t.Fatalf("%s inspection failed or exposed payload: %v", cmd, diag.String())
		}
		if cmd == "lex" && (!strings.Contains(out.String(), "TEXT_LITERAL ") || !strings.Contains(out.String(), "EOF ")) {
			t.Fatal("token inventory incomplete")
		}
		if err := inspectCanonical(cmd, source, path, h66FailWriter{}); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("%s lost output error %v", cmd, err)
		}
		for _, args := range [][]string{
			{"--canonical"}, {"--canonical", path, path},
			{"--canonical", ""}, {"--canonical", path + ".absent"},
			{path, "--canonical"}, {"--canonical", "--canonical"},
			{path, "extra", "--canonical"},
		} {
			out.Reset()
			diag.Reset()
			used, status = canonicalInspection(cmd, args, &out, &diag)
			if !used || status != 1 || out.Len() != 0 || diag.Len() == 0 {
				t.Fatalf("invalid request escaped %s: %q", cmd, args)
			}
		}
		if used, _ := canonicalInspection(cmd, []string{path}, io.Discard, io.Discard); used {
			t.Fatal("historical path intercepted")
		}
	}
	if used, _ := canonicalInspection("run", []string{"--canonical", path}, io.Discard, io.Discard); used {
		t.Fatal("run intercepted")
	}
}
