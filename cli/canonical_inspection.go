package main

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// canonicalInspection handles explicit canonical requests only.
// A malformed canonical request must never fall through to legacy tools.
func canonicalInspection(cmd string, args []string, out, diagnostics io.Writer) (bool, int) {
	switch cmd {
	case "lex", "parse", "analyze":
	default:
		return false, 0
	}
	if !slices.Contains(args, "--canonical") {
		return false, 0
	}
	if len(args) != 2 || args[0] != "--canonical" || args[1] == "" || args[1] == "--canonical" {
		fmt.Fprintf(diagnostics, "usage: sic %s --canonical <file.sic>\n", cmd)
		return true, 1
	}
	name := args[1]
	data, err := os.ReadFile(name)
	if err == nil {
		err = inspectCanonical(cmd, string(data), name, out)
	}
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return true, 1
	}
	return true, 0
}

func inspectCanonical(cmd, source, name string, out io.Writer) error {
	switch cmd {
	case "lex":
		tokens, err := canonical.Lex(source, name)
		if err != nil {
			return err
		}
		for _, tok := range tokens {
			if _, err := fmt.Fprintf(out, "%s %d:%d-%d:%d\n", tok.Kind, tok.Span.Start.Line, tok.Span.Start.Column, tok.Span.End.Line, tok.Span.End.Column); err != nil {
				return err
			}
		}
		return nil
	case "parse", "analyze":
		var m *canonical.Manuscript
		var err error
		if cmd == "parse" {
			m, err = canonical.Parse(source, name)
		} else {
			m, err = canonical.Check(source, name)
		}
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "canonical %s OK works=%d\n", cmd, len(m.Works))
		return err
	default:
		return fmt.Errorf("unsupported canonical inspection command")
	}
}
