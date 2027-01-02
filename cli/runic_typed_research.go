package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
)

func runicTypedResearchCLI(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runicTypedResearchCLIContext(ctx, args, stdout, stderr)
}

func runicTypedResearchCLIContext(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(stderr, "usage: sic runic-typed-research <file.sic> <WORK> [typed arguments ...]")
		return 1
	}
	source, err := os.ReadFile(args[0])
	if err == nil {
		var p *compiler.RunicTypedResearch
		p, err = compiler.PrepareRunicTypedResearch(string(source), args[0], args[1])
		if err != nil {
			fmt.Fprintln(stderr, "[SIC] Runic typed research:", runicCLIAdmissionMessage(err))
			return runExitStatus(err)
		}
		var value string
		value, err = p.Invoke(ctx, args[2:])
		if err == nil {
			_, err = fmt.Fprintln(stdout, value)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "[SIC] Runic typed research:", err)
		return runExitStatus(err)
	}
	return 0
}
