package canonical

import "fmt"

type DiagnosticCode string

const (
	InvalidUTF8 DiagnosticCode = "C1-L001"

	EmbeddedNUL DiagnosticCode = "C1-L002"

	IllegalCharacter DiagnosticCode = "C1-L003"

	UnterminatedText DiagnosticCode = "C1-L004"

	InvalidEscape DiagnosticCode = "C1-L005"

	InvalidNewline DiagnosticCode = "C1-L006"

	InvalidControl DiagnosticCode = "C1-L007"
)

// Diagnostic reports a lexical failure without
// embedding the complete source literal.
type Diagnostic struct {
	Source  string
	Code    DiagnosticCode
	Message string
	Span    Span
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf(
		"%s:%d:%d: %s: %s",
		d.Source,
		d.Span.Start.Line,
		d.Span.Start.Column,
		d.Code,
		d.Message,
	)
}
