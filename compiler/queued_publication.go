package compiler

import (
	"io"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// A queued line can outlive the authorization checked before formatting.
// Recheck at host handoff while holding the same lock as all CHOIR writes.
// A write already accepted by the host cannot be recalled.
type queuedPublication struct {
	writer   *canonicalSynchronizedWriter
	executor *canonicalExecutor
	span     canonical.Span
	value    sicValue
}

func (e *canonicalExecutor) publicationWriter(span canonical.Span, value sicValue) io.Writer {
	if w, ok := e.output.(renewalWriter); ok {
		w.span, w.value = span, value
		return w
	}
	w, ok := e.output.(*canonicalSynchronizedWriter)
	if !ok {
		return e.output
	}
	return queuedPublication{writer: w, executor: e, span: span, value: value}
}

func (p queuedPublication) Write(data []byte) (int, error) {
	p.writer.mu.Lock()
	defer p.writer.mu.Unlock()
	p.executor.checkValueObservationPublication(p.span, p.value)
	return p.writer.target.Write(data)
}
