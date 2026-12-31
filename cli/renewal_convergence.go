package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

func renewalConvergenceCLI(args []string, stdout, stderr io.Writer) int {
	const usage = "usage: sic renewal-convergence-research <manuscript.sic> <new-private-directory> <max-logical-slots>"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) != 3 {
		fmt.Fprintln(stderr, usage)
		return 1
	}
	quota, err := strconv.Atoi(args[2])
	if err != nil || quota < 1 || quota > compiler.ConvergenceMaxSlots {
		fmt.Fprintln(stderr, "[SIC] invalid logical slot quota")
		return 1
	}
	f, err := streamRegular(args[0])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer f.Close()
	source, err := io.ReadAll(io.LimitReader(f, compiler.StreamMaxSourceBytes+1))
	if err != nil || len(source) > compiler.StreamMaxSourceBytes {
		fmt.Fprintln(stderr, "[SIC] invalid source")
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	session := compiler.StartRenewalConvergence(ctx, string(source), args[0], args[1], quota)
	// A destination failure MUST NOT make an old visible alert control later
	// authority. Stop the adapter; producer continues on its own host lifetime.
	var outputErr error
	for {
		r, e := session.Next(ctx)
		if e == io.EOF {
			break
		}
		if e != nil {
			break
		}
		data, e := json.Marshal(r)
		if e == nil {
			data = append(data, '\n')
			var n int
			n, e = stdout.Write(data)
			if e == nil && n != len(data) {
				e = io.ErrShortWrite
			}
		}
		if e != nil {
			outputErr = e
			break
		}
	}
	report, err := session.Wait()
	if outputErr != nil {
		fmt.Fprintln(stderr, "[SIC] historical telemetry output:", outputErr)
		return 1
	}
	if writeErr := json.NewEncoder(stdout).Encode(report); writeErr != nil {
		fmt.Fprintln(stderr, writeErr)
		return 1
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return runExitStatus(err)
	}
	return 0
}
