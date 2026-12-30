package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const previewCLISource = `LANGUAGE "SIC 1.0".
GRAMMAR CANONICAL.
SCROLL Preview.
MODE CHANT.
PROFILE CIVIL.
WORK Compute WITH SIGIL a AS INTEGER, SIGIL b AS INTEGER MUST YIELD INTEGER:
    BESTOW a + b
CEASE WORK.
WORK MAIN:
    SAY: "must-not-execute"
CEASE WORK.
`

func TestRunicPreviewCLI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.sic")
	if err := os.WriteFile(path, []byte(previewCLISource), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, c := range []struct {
		args     []string
		want     string
		status   int
		contains string
	}{
		{[]string{path, "Compute", "9223372036854775807", "1"}, "9223372036854775808\n", 0, ""},
		{[]string{path, "Compute", "-3", "2"}, "-1\n", 0, ""},
		{[]string{path, "Compute", "1"}, "", 1, "argument count"},
		{[]string{path, "Compute", "1.5", "2"}, "", 1, "invalid INTEGER"},
		{[]string{path, "MAIN"}, "", 1, "unsupported"},
		{[]string{path, "missing"}, "", 1, `WORK "missing" not found`},
		{nil, "", 1, "usage:"},
	} {
		var out, err bytes.Buffer
		if status := runicPreviewCLIContext(ctx, c.args, &out, &err); status != c.status || out.String() != c.want || !strings.Contains(err.String(), c.contains) || (status == 0 && err.Len() != 0) {
			t.Fatalf("args=%v status=%d out=%q err=%q", c.args, status, out.String(), err.String())
		}
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	var out, err bytes.Buffer
	if x := runicPreviewCLIContext(cancelled, []string{path, "Compute", "1", "2"}, &out, &err); x != 130 || out.Len() != 0 {
		t.Fatal(x, out.String(), err.String())
	}
}

// Compare exact CLI status/stdout/stderr for host selection and the
// unchanged canonical CHECK diagnostic boundary.
func TestRunicWorkSelectionCLIExact(t *testing.T) {
	source := strings.Replace(previewCLISource, "WORK MAIN:", "WORK Textual MUST YIELD TEXT:\nBESTOW \"value\"\nCEASE WORK.\nWORK MAIN:", 1)
	path := filepath.Join(t.TempDir(), "selection.sic")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, diagnostic string }{
		{"Missing", `WORK "Missing" not found`},
		{"compute", `WORK "compute" not found`},
		{"", `WORK "" not found`},
		{"line\nbreak", `WORK "line\nbreak" not found`},
		{"MAIN", "unsupported: WORK signature"},
		{"Textual", "unsupported: WORK signature"},
	} {
		var out, stderr bytes.Buffer
		status := runicPreviewCLIContext(context.Background(), []string{path, c.name}, &out, &stderr)
		if status != 1 || out.Len() != 0 || stderr.String() != "[SIC] Runic preview: "+c.diagnostic+"\n" {
			t.Fatalf("selection %q: status=%d out=%q err=%q", c.name, status, out.String(), stderr.String())
		}
	}
	invalid := strings.Replace(source, `SAY: "must-not-execute"`, "SUMMON WORK Ghost", 1)
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	_, diagnostic := canonical.Check(invalid, path)
	if diagnostic == nil {
		t.Fatal("fixture admitted")
	}
	var out, stderr bytes.Buffer
	status := runicPreviewCLIContext(context.Background(), []string{path, "Missing"}, &out, &stderr)
	if status != 1 || out.Len() != 0 || stderr.String() != "[SIC] Runic preview: "+diagnostic.Error()+"\n" {
		t.Fatalf("source CHECK precedence: status=%d out=%q err=%q want=%v", status, out.String(), stderr.String(), diagnostic)
	}
}

func TestRunicNestedSelectionCLIExact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.sic")
	if err := os.WriteFile(path, []byte(previewCLISource), 0600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, diagnostic string }{
		{"MAIN", "unsupported: WORK signature"},
		{"Missing", "selected WORK not found"},
	} {
		out, stderr := new(bytes.Buffer), new(bytes.Buffer)
		status := runicNestedCLIContext(context.Background(), []string{path, c.name}, out, stderr)
		if status != 1 || out.Len() != 0 || stderr.String() != "[SIC] Runic nested: "+c.diagnostic+"\n" {
			t.Fatalf("selection %q: status=%d out=%q err=%q", c.name, status, out.String(), stderr.String())
		}
	}
}

func TestRunicAdmissionLabelRendering(t *testing.T) {
	for _, c := range []struct{ original, rendered string }{
		{"R.1 unsupported: instruction INVOKE", "unsupported: instruction INVOKE"},
		{"R.1 invalid or stale plan", "invalid or stale execution plan"},
		{"R.1 structural audit: stack shape", "execution plan structural check: stack shape"},
		{"R.1c source fidelity at operation 4: instruction outside R.1 scope", "source fidelity check at operation 4: instruction outside supported scope"},
		{"R.3b format: record shape", "execution plan format: record shape"},
		{"COV.2b: producer cycle", "unsupported: recursive WORK graph"},
		{"COV.2b: per-work bounds", "admission refused: per-work bounds"},
		{"WORK \"R.1 unsupported: name\" not found", "WORK \"R.1 unsupported: name\" not found"},
	} {
		err := errors.New(c.original)
		if msg := runicCLIAdmissionMessage(err); msg != c.rendered {
			t.Fatalf("render %q: got %q want %q", c.original, msg, c.rendered)
		}
		if err.Error() != c.original {
			t.Fatal("original error changed")
		}
	}
	d := &canonical.Diagnostic{Source: "R.1 unsupported: source.sic", Code: canonical.InvalidUTF8, Message: "R.1 unsupported: arbitrary source message"}
	if msg := runicCLIAdmissionMessage(d); msg != d.Error() {
		t.Fatalf("structured source diagnostic changed: %q", msg)
	}
}

// Source names and messages may look like internal prefixes. Canonical CHECK
// and invocation diagnostics retain the original byte-for-byte rendering.
func TestRunicDiagnosticSourceTextPreserved(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"R.1 unsupported: source.sic", "COV.2b: source.sic"} {
		for _, c := range []struct {
			label string
			run   func(context.Context, []string, io.Writer, io.Writer) int
		}{
			{"Runic preview", runicPreviewCLIContext},
			{"Runic nested", runicNestedCLIContext},
		} {
			invalid := previewCLISource + "@"
			if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
				t.Fatal(err)
			}
			_, diagnostic := canonical.Check(invalid, path)
			if diagnostic == nil {
				t.Fatal("invalid fixture accepted")
			}
			var out, stderr bytes.Buffer
			status := c.run(context.Background(), []string{path, "Compute", "1", "2"}, &out, &stderr)
			if status != 1 || out.Len() != 0 || stderr.String() != "[SIC] "+c.label+": "+diagnostic.Error()+"\n" {
				t.Fatalf("CHECK %q: status=%d out=%q err=%q", path, status, out.String(), stderr.String())
			}
			source := strings.Replace(previewCLISource, "BESTOW a + b", "BESTOW a / b", 1)
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			out.Reset()
			stderr.Reset()
			status = c.run(context.Background(), []string{path, "Compute", "1", "0"}, &out, &stderr)
			if status != 1 || out.Len() != 0 || stderr.String() != "[SIC] "+c.label+": "+path+":7:12: C1-R010: INTEGER division by zero\n" {
				t.Fatalf("runtime %q: status=%d out=%q err=%q", path, status, out.String(), stderr.String())
			}
		}
	}
}
