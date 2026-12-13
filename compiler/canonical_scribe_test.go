package compiler

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestCanonicalScribe(t *testing.T) {
	canonicalExecuteFixture(t, canonicalFixture(`
SCRIBE: "assessment"
SCRIBE: 42
SAY: "complete"
`), "[SIC SCRIBE] assessment\n[SIC SCRIBE] 42\ncomplete\n")
}

func TestScribePublicationBoundary(t *testing.T) {
	var output bytes.Buffer
	if err := publishScribe(executionLifetime{}, &output, "secret", true); err != nil {
		t.Fatal(err)
	}
	if output.String() != "[SIC SCRIBE] "+redactIfTainted("", true)+"\n" {
		t.Fatal("incorrect diagnostic redaction")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	output.Reset()
	if err := publishScribe(newExecutionLifetime(ctx), &output, "unexpected", false); !errors.Is(err, context.Canceled) || output.Len() != 0 {
		t.Fatal("canceled diagnostic publication", err)
	}
}
