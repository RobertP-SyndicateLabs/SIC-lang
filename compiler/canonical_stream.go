package compiler

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

// Explicit stream profile: a finite, separate host grant across successive
// canonical WORKs. The ordinary canonical invocation limit is unchanged.
const (
	StreamMaxRecordBytes = 16 * 1024
	StreamMaxInputBytes  = 64 * 1024 * 1024
	StreamMaxRecords     = 65536
	StreamMaxWorkSteps   = 4096
	StreamMaxTotalSteps  = 64 * 1024 * 1024
	StreamMaxStateBytes  = 32 * 1024
	StreamMaxStateNodes  = 2048
	StreamMaxOutputBytes = 4096
	StreamMaxSourceBytes = 1024 * 1024
)

type StreamStats struct{ Records, InputBytes, WorkSteps int }
type streamLimits struct{ records, inputBytes, workSteps, totalSteps int }

var errStreamEffect = errors.New("stream profile excludes direct effects")

type streamNoEffects struct{}

func (streamNoEffects) Write([]byte) (int, error) { return 0, errStreamEffect }

// ExecuteCanonicalJSONL is opt-in host-owned input, not normal run. Caller
// owns the reader and must interrupt blocking reads on cancellation. Only
// checked WORK results cross the state boundary. LF is required per record;
// CRLF is accepted JSON whitespace. EOF between records enters Conclude.
// No output is attempted until successful Conclude after EOF.
func ExecuteCanonicalJSONL(ctx context.Context, source, name string, input io.Reader, output io.Writer) (StreamStats, error) {
	return executeCanonicalJSONL(ctx, source, name, input, output, streamLimits{StreamMaxRecords, StreamMaxInputBytes, StreamMaxWorkSteps, StreamMaxTotalSteps})
}

// ExecuteCanonicalDataJSONL is an explicit research profile with native data operations.
func ExecuteCanonicalDataJSONL(ctx context.Context, source, name string, input io.Reader, output io.Writer) (StreamStats, error) {
	return executeCanonicalJSONLProfile(ctx, source, name, input, output, streamLimits{StreamMaxRecords, StreamMaxInputBytes, StreamMaxWorkSteps, StreamMaxTotalSteps}, true)
}
func executeCanonicalJSONL(ctx context.Context, source, name string, input io.Reader, output io.Writer, limits streamLimits) (StreamStats, error) {
	return executeCanonicalJSONLProfile(ctx, source, name, input, output, limits, false)
}
func executeCanonicalJSONLProfile(ctx context.Context, source, name string, input io.Reader, output io.Writer, limits streamLimits, data bool) (stats StreamStats, err error) {
	life := newExecutionLifetime(ctx)
	if input == nil || output == nil {
		return stats, fmt.Errorf("stream requires an input reader and output writer")
	}
	if len(source) > StreamMaxSourceBytes {
		return stats, fmt.Errorf("stream manuscript byte limit exceeded")
	}
	if err = life.err(); err != nil {
		return
	}
	m, err := canonical.Check(source, name)
	if err != nil {
		return stats, err
	}
	if canonical.HasRenewal(m) {
		return stats, fmt.Errorf("renewal manuscript is excluded from stream")
	}
	works, err := streamAdmitProfile(m, data)
	if err != nil {
		return stats, err
	}
	invoke := func(work string, values ...sicValue) (value sicValue, failure error) {
		allow := min(limits.workSteps, limits.totalSteps-stats.WorkSteps)
		e := &canonicalExecutor{ownsCheckedTree: true, lifetime: life, boundedSteps: true, stepAllowance: allow, name: name, output: streamNoEffects{}, works: works}
		defer func() {
			stats.WorkSteps += e.steps
			if p := recover(); p != nil {
				if a, ok := p.(canonicalAbort); ok {
					failure = a.err
					return
				}
				panic(p)
			}
		}()
		args := make([]canonicalArgument, len(values))
		for i, v := range values {
			args[i] = canonicalArgument{value: v}
		}
		res := e.invoke(works[work], args, works[work].Span)
		if err := life.err(); err != nil {
			return sicValue{}, err
		}
		if !res.returned || res.redacted {
			return sicValue{}, errors.New("stream WORK did not return ordinary value")
		}
		v := res.typedValue()
		if e.calls != 0 || e.observation != nil || e.controlObservation != nil || e.reachabilityObservation != nil || v.observation != nil {
			return sicValue{}, errors.New("stream WORK retained forbidden execution context")
		}
		return v, nil
	}
	state, err := invoke("Begin")
	if err != nil {
		return stats, fmt.Errorf("stream Begin: %w", err)
	}
	if err = streamState(state); err != nil {
		return stats, err
	}
	reader := bufio.NewReaderSize(input, StreamMaxRecordBytes+1)
	for {
		if err = life.err(); err != nil {
			return
		}
		line, readErr := reader.ReadSlice('\n')
		if err = life.err(); err != nil {
			return
		}
		if readErr == io.EOF && len(line) == 0 {
			break
		}
		row := stats.Records + 1
		if errors.Is(readErr, bufio.ErrBufferFull) || len(line) > StreamMaxRecordBytes+1 {
			return stats, fmt.Errorf("stream record %d: record byte limit exceeded", row)
		}
		if readErr == io.EOF {
			return stats, fmt.Errorf("stream record %d: truncated record (missing LF)", row)
		}
		if readErr != nil {
			return stats, fmt.Errorf("stream record %d: input read failed: %w", row, readErr)
		}
		if row > limits.records || len(line) > limits.inputBytes-stats.InputBytes {
			return stats, fmt.Errorf("stream record %d: input resource limit exceeded", row)
		}
		stats.InputBytes += len(line)
		record, parseErr := streamParseRecord(life, string(line[:len(line)-1]))
		if parseErr != nil {
			return stats, fmt.Errorf("stream record %d: %w", row, parseErr)
		}
		next, invokeErr := invoke("Accumulate", state, record)
		if invokeErr != nil {
			return stats, fmt.Errorf("stream record %d: %w", row, invokeErr)
		}
		if err = streamState(next); err != nil {
			return stats, fmt.Errorf("stream record %d: %w", row, err)
		}
		if err = life.err(); err != nil {
			return
		}
		// Only the immutable CODEX result of a successful invocation is carried.
		state = next
		stats.Records++
	}
	result, err := invoke("Conclude", state)
	if err != nil {
		return stats, fmt.Errorf("stream Conclude after %d records: %w", stats.Records, err)
	}
	text, ok := result.asText()
	if !ok || len(text) > StreamMaxOutputBytes {
		return stats, errors.New("stream final TEXT domain or byte limit exceeded")
	}
	if err = life.err(); err != nil {
		return
	}
	// One writer call; an externally failing writer cannot be rolled back.
	wire := []byte(text + "\n")
	n, err := output.Write(wire)
	if err == nil && n != len(wire) {
		err = io.ErrShortWrite
	}
	return stats, err
}

type streamParseAbort struct{ err error }

func streamParseRecord(life executionLifetime, raw string) (value sicValue, err error) {
	defer func() {
		if p := recover(); p != nil {
			if a, ok := p.(streamParseAbort); ok {
				err = a.err
				return
			}
			panic(p)
		}
	}()
	check := func() {
		if failure := life.err(); failure != nil {
			panic(streamParseAbort{failure})
		}
	}
	check()
	v, parseErr := interpretStructuredJSON(raw, check)
	check()
	// Do not forward untrusted payload through parse failures.
	if parseErr != nil {
		return sicValue{}, errors.New("invalid or out-of-domain JSON record")
	}
	if v.kind != valueCodex {
		return sicValue{}, errors.New("JSONL record must be CODEX")
	}
	return v, nil
}
func streamState(v sicValue) error {
	if v.kind != valueCodex || v.structured == nil || v.observation != nil || v.structured.bytes > StreamMaxStateBytes || v.structured.nodes > StreamMaxStateNodes {
		return errors.New("stream state domain or resource limit exceeded")
	}
	return nil
}
func streamAdmit(m *canonical.Manuscript) (map[string]*canonical.Undertaking, error) {
	return streamAdmitProfile(m, false)
}
func streamAdmitProfile(m *canonical.Manuscript, data bool) (map[string]*canonical.Undertaking, error) {
	works := make(map[string]*canonical.Undertaking, len(m.Works))
	for i := range m.Works {
		w := &m.Works[i]
		if w.BroadContext || len(w.RequiredContext) > 0 || w.Sealed || w.SealToken != "" || len(w.Context) > 0 || !streamPassageProfile(w.Body, data) {
			return nil, fmt.Errorf("stream profile excludes WORK %s at line %d", w.Name, w.Span.Start.Line)
		}
		for _, p := range w.Parameters {
			if p.ToAlter {
				return nil, errStreamEffect
			}
		}
		works[w.Name] = w
	}
	if main := works["MAIN"]; main == nil || len(main.Body) != 0 {
		return nil, errors.New("stream profile requires empty MAIN")
	}
	for _, spec := range []struct {
		name, result string
		parameters   int
	}{{"Begin", "CODEX", 0}, {"Accumulate", "CODEX", 2}, {"Conclude", "TEXT", 1}} {
		w := works[spec.name]
		if w == nil || w.ReturnType != spec.result || len(w.Parameters) != spec.parameters {
			return nil, fmt.Errorf("stream profile requires WORK %s with exact signature", spec.name)
		}
		for _, p := range w.Parameters {
			if p.Type != "CODEX" {
				return nil, fmt.Errorf("stream WORK %s requires CODEX parameters", spec.name)
			}
		}
	}
	return works, nil
}

// Conservative allowlist covers every WORK including unreachable definitions;
// excludes host effects, protected/lifetime/authority/context operations,
// observation, concurrent execution, and interception of failures.
func streamPassageProfile(body []canonical.Instruction, data bool) bool {
	for i := range body {
		x := &body[i]
		if x.Invisible || x.Ephemeral || x.BroadContext || x.Seal != nil || x.Altar != nil || len(x.Context) > 0 || len(x.Recovery) > 0 {
			return false
		}
		switch x.Kind {
		case canonical.Establishment, canonical.Mutation, canonical.Return, canonical.Failure, canonical.Conditional, canonical.Iteration, canonical.Invocation:
		default:
			return false
		}
		if x.Kind == canonical.Invocation && (x.Name == "MAIN" || x.Name == "Begin" || x.Name == "Accumulate" || x.Name == "Conclude") {
			return false
		}
		if x.Expression != nil && !streamExpressionProfile(x.Expression, data) {
			return false
		}
		for _, arg := range x.Arguments {
			if !streamExpressionProfile(arg, data) {
				return false
			}
		}
		if !streamPassageProfile(x.Body, data) {
			return false
		}
		for _, branch := range x.Branches {
			if (branch.Condition != nil && !streamExpressionProfile(branch.Condition, data)) || !streamPassageProfile(branch.Body, data) {
				return false
			}
		}
	}
	return true
}
func streamExpressionProfile(x *canonical.Expression, data bool) bool {
	if x == nil {
		return false
	}
	switch x.Kind {
	case canonical.NativeDataExpression:
		return data && (x.Left == nil || streamExpressionProfile(x.Left, data)) && streamExpressionProfile(x.Right, data)
	case canonical.FractionExpression:
		return data && streamExpressionProfile(x.Left, data) && streamExpressionProfile(x.Right, data)
	case canonical.ExactIntegerExpression:
		return data && x.Left == nil && streamExpressionProfile(x.Right, data)
	case canonical.IntegerExpression, canonical.TextExpression, canonical.BooleanExpression, canonical.ReferenceExpression:
		return x.Left == nil && x.Right == nil
	case canonical.UnaryExpression, canonical.TextRealizationExpression, canonical.TextOperationExpression, canonical.JSONInterpretationExpression, canonical.JSONInscriptionExpression, canonical.JSONRefinementExpression, canonical.CollectionCountExpression, canonical.CollectionKeysExpression:
		return x.Left == nil && streamExpressionProfile(x.Right, data)
	case canonical.BinaryExpression, canonical.StructuredExtractionExpression, canonical.CollectionMergeExpression:
		return streamExpressionProfile(x.Left, data) && streamExpressionProfile(x.Right, data)
	default:
		return false
	}
}
