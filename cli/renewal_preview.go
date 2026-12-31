package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func renewalPreviewCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] == "-h" || args[0] == "--help" {
		if len(args) == 1 {
			fmt.Fprintln(stdout, "usage: sic renewal-preview <manuscript.sic> (historical simulated actions only)")
			return 0
		}
		fmt.Fprintln(stderr, "usage: sic renewal-preview <manuscript.sic>")
		return 1
	}
	f, err := streamRegular(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "[SIC] renewal preview:", err)
		return 1
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, compiler.StreamMaxSourceBytes+1))
	if err != nil || len(data) > compiler.StreamMaxSourceBytes {
		fmt.Fprintln(stderr, "[SIC] renewal preview: invalid manuscript size/read")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	report, err := compiler.ExecuteRenewalPreview(ctx, string(data), args[0])
	// The report includes already accepted historical simulations even on
	// refusal. This is not a fresh publication or a command to act.
	if werr := json.NewEncoder(stdout).Encode(report); werr != nil {
		fmt.Fprintln(stderr, "[SIC] historical report write:", werr)
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, "[SIC] renewal preview:", err)
		return runExitStatus(err)
	}
	return 0
}
