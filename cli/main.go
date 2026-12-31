package main

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"github.com/RobertP-SyndicateLabs/SIC-lang/compiler"
	"github.com/RobertP-SyndicateLabs/SIC-lang/internal/aic"
)

func findCommand(args []string) (string, int) {
	// Skip path-like arguments: /something/something OR ./something
	for i, a := range args {
		if strings.HasPrefix(a, "/") || strings.HasPrefix(a, "./") {
			continue
		}
		return a, i
	}
	return "", -1
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: sic <command> [args]")
		os.Exit(1)
	}

	cmd, idx := findCommand(os.Args[1:])
	if idx == -1 {
		fmt.Println("no valid command found")
		os.Exit(1)
	}

	// real arguments start AFTER the command
	args := os.Args[1+idx+1:]

	if handled, status := canonicalInspection(cmd, args, os.Stdout, os.Stderr); handled {
		if status != 0 {
			os.Exit(status)
		}
		return
	}

	switch cmd {
	case "aic":
		os.Exit(aic.Run(args, os.Stdin, os.Stdout))
	case "build":
		doBuild(args)
	case "runic-typed-research":
		os.Exit(runicTypedResearchCLI(args, os.Stdout, os.Stderr))
	case "runic-nested":
		os.Exit(runicNestedCLI(args, os.Stdout, os.Stderr))
	case "runic":
		os.Exit(runicPreviewCLI(args, os.Stdout, os.Stderr))
	case "renewal-convergence-research":
		os.Exit(renewalConvergenceCLI(args, os.Stdout, os.Stderr))
	case "renewal-preview":
		os.Exit(renewalPreviewCLI(args, os.Stdout, os.Stderr))
	case "stream-data-preview":
		os.Exit(streamCLIProfile(args, os.Stdin, os.Stdout, os.Stderr, true))
	case "stream":
		os.Exit(streamCLI(args, os.Stdin, os.Stdout, os.Stderr))
	case "run":
		doRun(args)
	case "fmt":
		doFmt(args)
	case "analyze":
		doAnalyze(args)
	case "lex":
		doLex(args)
	case "parse":
		doParse(args)
	default:
		fmt.Println("unknown command:", cmd)
		os.Exit(1)
	}
}

func doBuild(args []string) {
	fmt.Println("[SIC] build is not implemented yet.")
}

func doRun(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: sic run <file.sic>")
		os.Exit(1)
	}

	filename := args[0]
	run := compiler.RunFile

	if filename == "--observe" {
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr,
				"usage: sic run --observe <file.sic>")
			os.Exit(1)
		}

		filename = args[1]
		run = compiler.RunObservedFile
	}

	if err := run(filename); err != nil {
		fmt.Fprintln(os.Stderr, "[SIC] runtime error:", err)
		os.Exit(runExitStatus(err))
	}
}

// Cleanup failures remain failures even if cancellation was also observed.
func runExitStatus(err error) int {
	if err == nil {
		return 0
	}
	var combined interface{ Unwrap() []error }
	if errors.As(err, &combined) {
		return 1
	}
	if errors.Is(err, context.Canceled) {
		return 130
	}
	return 1
}

func doFmt(args []string) {
	fmt.Println("[SIC] fmt is not implemented yet.")
}

func doAnalyze(args []string) {
	fmt.Println("[SIC] analyze is not implemented yet.")
}

func doLex(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: sic lex <file.sic>")
		os.Exit(1)
	}

	filename := args[0]
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Println("error reading file:", err)
		os.Exit(1)
	}

	src := string(data)
	lx := compiler.NewLexer(src, filename)

	for {
		tok := lx.NextToken()
		fmt.Printf("%-12s %-20q (%s:%d:%d)\n",
			tok.Type, tok.Lexeme, tok.File, tok.Line, tok.Column)

		if tok.Type == compiler.TOK_EOF {
			break
		}
		if tok.Type == compiler.TOK_ILLEGAL {
			fmt.Println("ILLEGAL token encountered, stopping.")
			break
		}
	}
}

func doParse(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: sic parse <file.sic>")
		os.Exit(1)
	}

	filename := args[0]
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Println("error reading file:", err)
		os.Exit(1)
	}

	src := string(data)
	lx := compiler.NewLexer(src, filename)
	p := compiler.NewParser(lx)
	prog := p.ParseProgram()

	if errs := p.Errors(); len(errs) > 0 {
		fmt.Println("Parser reported errors:")
		for _, e := range errs {
			fmt.Println("  -", e)
		}
		os.Exit(1)
	}

	fmt.Println("== SIC PROGRAM ==")
	fmt.Println("Language:", prog.Language)
	fmt.Println("Scroll:", prog.Scroll)
	fmt.Println("Mode:", prog.Mode)
	fmt.Println("Profile:", prog.Profile)
	fmt.Println("Works:")
	for _, w := range prog.Works {
		fmt.Printf("  - %s (tokens in body: %d)\n", w.Name, len(w.Body))
	}
}
