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
		if err == nil {
			var value string
			value, err = p.Invoke(ctx, args[2:])
			if err == nil {
				_, err = fmt.Fprintln(stdout, value)
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "[SIC] Runic preview:", err)
		return runExitStatus(err)
	}
	return 0
}
