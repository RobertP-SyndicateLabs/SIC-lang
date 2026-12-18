package compiler

import (
	"fmt"
	"io"
)

// publishScribe is the shared diagnostic publication boundary.
// Adapters retain their respective expression and admission contracts.
func publishScribe(lifetime executionLifetime, output io.Writer, message string, tainted bool) error {
	if err := lifetime.err(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(output, "[SIC SCRIBE]", redactIfTainted(message, tainted))
	return err
}
