package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
		{[]string{path, "missing"}, "", 1, "unsupported"},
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
