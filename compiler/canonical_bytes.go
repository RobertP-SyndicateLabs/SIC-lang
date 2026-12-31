package compiler

import (
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
	"math/big"
	"strings"
)

const canonicalMaxBytes = 65536
const bytePollStride = 256

var errBytesSyntax = errors.New("invalid BYTES representation")
var errBytesRange = errors.New("BYTES width or selector out of range")
var errBytesLimit = errors.New("BYTES resource ceiling exceeded")

// Raw strings are immutable storage, distinct from TEXT. No mutable slice
// or alias crosses the language boundary; slices below own copied payloads.
func valueFromBytes(s string) sicValue { return sicValue{kind: valueBytes, s: s} }
func byteCount(i sicValue, length int) (int, bool) {
	x, ok := i.asInteger()
	if !ok || x.large != nil || x.small < 0 || x.small > int64(length) {
		return 0, false
	}
	return int(x.small), true
}
func cloneByteParts(check func(), parts ...string) string {
	var b strings.Builder
	size := 0
	for _, p := range parts {
		size += len(p)
	}
	b.Grow(size)
	for _, p := range parts {
		for i := 0; i < len(p); i += bytePollStride {
			check()
			b.WriteString(p[i:min(i+bytePollStride, len(p))])
		}
	}
	check()
	return b.String()
}
func executeByteOperation(name string, a, b sicValue, check func()) (sicValue, error) {
	spec, ok := canonical.ByteOperationSpec(name)
	if !ok || !canonicalValueMatches(a, spec.First) || (spec.Second != "" && !canonicalValueMatches(b, spec.Second)) {
		return sicValue{}, errBytesSyntax
	}
	check()
	switch name {
	case "OCTETS":
		if len(a.s) > 2*canonicalMaxBytes {
			return sicValue{}, errBytesLimit
		}
		if len(a.s)%2 != 0 {
			return sicValue{}, errBytesSyntax
		}
		var out strings.Builder
		out.Grow(len(a.s) / 2)
		var block [bytePollStride / 2]byte
		// Strict ASCII hex (encoding/hex rejects spaces, signs and Unicode).
		for i := 0; i < len(a.s); i += bytePollStride {
			check()
			end := min(i+bytePollStride, len(a.s))
			n, err := hex.Decode(block[:], []byte(a.s[i:end]))
			if err != nil {
				return sicValue{}, errBytesSyntax
			}
			out.Write(block[:n])
		}
		check()
		return valueFromBytes(out.String()), nil
	case "HEXTEXT":
		var out strings.Builder
		out.Grow(2 * len(a.s))
		var block [2 * bytePollStride]byte
		for i := 0; i < len(a.s); i += bytePollStride {
			check()
			n := hex.Encode(block[:], []byte(a.s[i:min(i+bytePollStride, len(a.s))]))
			out.Write(block[:n])
		}
		check()
		return valueFromText(out.String()), nil
	case "BYTECOUNT":
		return valueFromInt64(int64(len(a.s))), nil
	case "TAKEBYTES", "DROPBYTES":
		n, ok := byteCount(b, len(a.s))
		if !ok {
			return sicValue{}, errBytesRange
		}
		part := a.s[:n]
		if name == "DROPBYTES" {
			part = a.s[n:]
		}
		return valueFromBytes(cloneByteParts(check, part)), nil
	case "JOINBYTES":
		if len(a.s) > canonicalMaxBytes-len(b.s) {
			return sicValue{}, errBytesLimit
		}
		return valueFromBytes(cloneByteParts(check, a.s, b.s)), nil
	case "BYTEEQUAL":
		equal := len(a.s) == len(b.s)
		if equal {
			for i := 0; i < len(a.s); i += bytePollStride {
				check()
				end := min(i+bytePollStride, len(a.s))
				if a.s[i:end] != b.s[i:end] {
					equal = false
				}
			}
		}
		check()
		return valueFromBoolean(equal), nil
	}
	bits := uint(spec.Width * 8)
	if spec.Pack {
		x, _ := a.asInteger()
		n := x.bigCopy()
		upper := new(big.Int).Lsh(big.NewInt(1), bits)
		lower := new(big.Int)
		if spec.Signed {
			upper.Rsh(upper, 1)
			lower.Neg(upper)
		}
		if n.Cmp(lower) < 0 || n.Cmp(upper) >= 0 {
			return sicValue{}, errBytesRange
		}
		if n.Sign() < 0 {
			n.Add(n, new(big.Int).Lsh(big.NewInt(1), bits))
		}
		var buf [8]byte
		wire := n.FillBytes(buf[:spec.Width])
		if spec.Little {
			reverseByteWire(wire)
		}
		check()
		return valueFromBytes(string(wire)), nil
	}
	if len(a.s) != spec.Width {
		return sicValue{}, errBytesRange
	}
	var buf [8]byte
	copy(buf[:], a.s)
	wire := buf[:spec.Width]
	if spec.Little {
		reverseByteWire(wire)
	}
	n := new(big.Int).SetBytes(wire)
	if spec.Signed && wire[0]&0x80 != 0 {
		n.Sub(n, new(big.Int).Lsh(big.NewInt(1), bits))
	}
	v, err := integerFromBig(n)
	check()
	return valueFromInteger(v), err
}
func reverseByteWire(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}
func (e *canonicalExecutor) byteOperation(x *canonical.Expression, frame *canonicalFrame) sicValue {
	spec, ok := canonical.ByteOperationSpec(x.Operator)
	if !ok {
		e.fail("C1-R003", x.Span, errBytesSyntax)
	}
	var protected bool
	first := x.Right
	if spec.Second != "" {
		first = x.Left
	}
	a := e.expressionValue(first, frame, &protected)
	var b sicValue
	if spec.Second != "" {
		b = e.expressionValue(x.Right, frame, &protected)
	}
	if protected {
		e.fail("C1-R021", x.Span, fmt.Errorf("protected BYTES requires governed admission"))
	}
	result, err := executeByteOperation(x.Operator, a, b, func() { e.checkLifetime(x.Span) })
	e.checkLifetime(x.Span)
	if errors.Is(err, errBytesLimit) {
		e.fail("C1-R001", x.Span, err)
	}
	if err != nil {
		e.fail("C1-R003", x.Span, err)
	}
	return result
}
