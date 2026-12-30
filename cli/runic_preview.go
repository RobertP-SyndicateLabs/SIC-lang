package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
)

func runicPreviewCLI(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runicPreviewCLIContext(ctx, args, stdout, stderr)
}

func runicPreviewCLIContext(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(stderr, "usage: sic runic <file.sic> <WORK> [INTEGER ...]")
		return 1
	}
	source, err := os.ReadFile(args[0])
	if err == nil {
		var p *compiler.RunicPreview
		p, err = compiler.PrepareRunicPreview(string(source), args[0], args[1])
		if err != nil {
			fmt.Fprintln(stderr, "[SIC] Runic preview:", runicCLIAdmissionMessage(err))
			return runExitStatus(err)
		}
		var value string
		value, err = p.Invoke(ctx, args[2:])
		if err == nil {
			_, err = fmt.Fprintln(stdout, value)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "[SIC] Runic preview:", err)
		return runExitStatus(err)
	}
	return 0
}

// runicCLIAdmissionMessage renders only admission errors; the compiler API,
// source diagnostics, runtime error identities, and exit status remain unchanged.
// Match the exact internal labels rather than replacing arbitrary source text.
func runicCLIAdmissionMessage(err error) string {
	var diagnostic *canonical.Diagnostic
	if errors.As(err, &diagnostic) {
		return err.Error()
	}
	msg := err.Error()
	switch msg {
	case "R.1 invalid or stale plan":
		return "invalid or stale execution plan"
	case "COV.2b: producer missing root":
		return "selected WORK not found"
	case "COV.2b: producer WORK eligibility":
		return "unsupported: WORK signature"
	case "COV.2b: producer parameter eligibility":
		return "unsupported: parameter kind"
	case "COV.2b: producer cycle":
		return "unsupported: recursive WORK graph"
	}
	for _, pair := range [][2]string{
		{"R.1 unsupported: ", "unsupported: "},
		{"R.1c source fidelity at operation ", "source fidelity check at operation "},
		{"R.1 structural audit: ", "execution plan structural check: "},
		{"R.3b format: ", "execution plan format: "},
		{"COV.2b: ", "admission refused: "},
	} {
		if rest, ok := strings.CutPrefix(msg, pair[0]); ok {
			if pair[0] == "R.1c source fidelity at operation " {
				if prefix, ok := strings.CutSuffix(rest, "instruction outside R.1 scope"); ok {
					rest = prefix + "instruction outside supported scope"
				}
			}
			return pair[1] + rest
		}
	}
	return msg
}
