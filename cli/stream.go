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

func streamRegular(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("stream path must name a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("stream path must name a regular file")
	}
	return f, nil
}
func streamCLI(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	return streamCLIProfile(args, stdin, stdout, stderr, false)
}
func streamCLIProfile(args []string, stdin *os.File, stdout, stderr io.Writer, data bool) int {
	command := "stream"
	if data {
		command = "stream-data-preview"
	}
	if len(args) < 1 || len(args) > 2 || args[0] == "--help" || args[0] == "-h" {
		usage := stderr
		status := 1
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			usage = stdout
			status = 0
		}
		fmt.Fprintf(usage, "usage: sic %s <manuscript.sic> [input.jsonl]\n", command)
		fmt.Fprintln(usage, "       Omit input.jsonl to read LF-terminated JSONL from stdin.")
		return status
	}
	run := func() error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		src, err := streamRegular(args[0])
		if err != nil {
			return err
		}
		defer src.Close()
		source, err := io.ReadAll(io.LimitReader(src, compiler.StreamMaxSourceBytes+1))
		if err != nil {
			return err
		}
		if len(source) > compiler.StreamMaxSourceBytes {
			return fmt.Errorf("stream manuscript byte limit exceeded")
		}
		input := stdin
		if len(args) == 2 {
			input, err = streamRegular(args[1])
			if err != nil {
				return err
			}
			defer input.Close()
		}
		execute := compiler.ExecuteCanonicalJSONL
		if data {
			execute = compiler.ExecuteCanonicalDataJSONL
		}
		_, err = execute(ctx, string(source), args[0], streamCLIReader{ctx, input}, stdout)
		return err
	}
	if err := run(); err != nil {
		fmt.Fprintln(stderr, "[SIC] "+command+":", err)
		return runExitStatus(err)
	}
	return 0
}

// Only the process entry point uses this adapter. Closing an inherited
// blocking stdin descriptor may not interrupt a read on Linux. Keep one
// read in flight with an independently owned buffer. A signal lets the
// canonical route return immediately; main exits the process (which ends
// the outstanding read if the OS has not released it). No retained worker
// or detached service is created for a successful read.
type streamCLIReader struct {
	ctx   context.Context
	input io.Reader
}

func (r streamCLIReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	type result struct {
		n   int
		err error
	}
	done := make(chan result, 1)
	buffer := make([]byte, len(p))
	go func() { n, err := r.input.Read(buffer); done <- result{n, err} }()
	select {
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	case res := <-done:
		if err := r.ctx.Err(); err != nil {
			return 0, err
		}
		return copy(p, buffer[:res.n]), res.err
	}
}
