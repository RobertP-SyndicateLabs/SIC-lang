# H.6f - Explicit canonical inspection

Run these commands from the repository root after go build -o sic ./cli.

    ./sic lex --canonical sample.sic
    ./sic parse --canonical sample.sic
    ./sic analyze --canonical sample.sic
    ./sic run sample.sic

Lex reports token kinds and one-based, end-exclusive spans. It omits token
payloads. Positions and token kinds still reveal source structure. Parse
reports structural acceptance and WORK count. Analyze checks semantics and
reports the WORK count. These commands inspect a single file without running
MAIN, activating an ALTAR or requesting observations. A successful check
cannot guarantee successful execution. For example SAY: 1 / 0 is well typed
but fails at runtime with C1-R010.

Success goes to stdout with exit 0. Explicit canonical inspection sends
usage, read, diagnostic and detected output failures to stderr with exit 1.
Frontend diagnostics retain the original path, line, column and code.
The explicit flag must appear once, immediately after the command.
A misplaced or repeated flag fails before any historical dispatch. Prefix a
historical filename literally named --canonical with ./ to disambiguate it.

Unflagged lex and parse keep their historical adapters. Unflagged analyze,
fmt and build retain placeholder behavior. The existing run command selects
the manuscript grammar and supports --observe. The new inspection commands
do not execute a fallback parser after a canonical error. Relative to main at 4aa58db, ordinary host cancellation now
reports a diagnostic and exits 130. Orderly interruption in SUSTAIN
after successful shutdown exits 0. Joined cleanup failures exit 1.

## Checks

    go test ./cli
    go build -o sic ./cli
    python3 tools/h66_cli_conformance.py ./sic

The process checks compare stdout, stderr, status and input preservation.
The observation opt-in case uses a constant to avoid host-specific metrics.
The separate H7 signal probe exercises SIGINT during AWAIT and SUSTAIN
and checks that the service port can be rebound after process exit.
The H66 corpus does not cover every historical tooling permutation. The unflagged analyze check records
current compatibility behavior and should be reviewed when it is replaced.
