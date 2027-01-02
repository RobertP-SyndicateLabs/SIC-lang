package compiler

import (
	"math/big"
	"strings"
	"unicode/utf8"
)

// Research profile bounds conversion work before arbitrary-precision parsing.
// This is an explicit candidate bound, not the general INTEGER ceiling.
const nativeDecimalMaxBytes = 4096

func evaluateNativeData(operation string, left, right sicValue, check func()) (sicValue, error) {
	check()
	switch operation {
	case "FIELD":
		key, ok := left.asText()
		if !ok || !utf8.ValidString(key) {
			return sicValue{}, errStructuredDomain
		}
		return takeStructuredCodex([]structuredField{{name: key, value: right}})
	case "APPEND":
		if left.kind != valueLitany || left.structured == nil {
			return sicValue{}, errStructuredDomain
		}
		old := left.structured
		s := &structuredValue{depth: old.depth, nodes: old.nodes, bytes: old.bytes}
		if err := s.include(right, 0); err != nil {
			return sicValue{}, err
		}
		s.items = make([]sicValue, len(old.items)+1)
		for i, v := range old.items {
			check()
			s.items[i] = v
		}
		s.items[len(old.items)] = right
		return sicValue{kind: valueLitany, structured: s}, nil
	case "SPLIT":
		source, ok := left.asText()
		sep, ok2 := right.asText()
		if !ok || !ok2 || len(sep) > utf8.UTFMax || !utf8.ValidString(sep) || utf8.RuneCountInString(sep) != 1 {
			return sicValue{}, errStructuredDomain
		}
		delim, w := utf8.DecodeRuneInString(sep)
		s := &structuredValue{depth: 1, nodes: 1}
		add := func(text string) error {
			v := valueFromText(strings.Clone(text))
			if err := s.include(v, 0); err != nil {
				return err
			}
			s.items = append(s.items, v)
			return nil
		}
		start := 0
		for i := 0; i < len(source); {
			check()
			r, width := utf8.DecodeRuneInString(source[i:])
			if r == utf8.RuneError && width == 1 {
				return sicValue{}, errStructuredDomain
			}
			if r == delim {
				if err := add(source[start:i]); err != nil {
					return sicValue{}, err
				}
				start = i + w
			}
			i += width
		}
		if err := add(source[start:]); err != nil {
			return sicValue{}, err
		}
		return sicValue{kind: valueLitany, structured: s}, nil
	case "DECIMAL":
		raw, ok := right.asText()
		if !ok {
			return sicValue{}, errStructuredDomain
		}
		f, err := parseNativeDecimal(raw, check)
		if err != nil {
			return sicValue{}, err
		}
		return valueFromFraction(f)
	default:
		return sicValue{}, errStructuredDomain
	}
}

// Exactly [+-]?[0-9]+(\.[0-9]+)?; no whitespace, exponent, locale,
// floating point, or implicit coercion. All digits are scanned before parsing.
func parseNativeDecimal(raw string, check func()) (sicFraction, error) {
	if len(raw) > nativeDecimalMaxBytes {
		return sicFraction{}, errFractionLimit
	}
	if len(raw) == 0 {
		return sicFraction{}, errFractionInvalid
	}
	negative := raw[0] == '-'
	if negative || raw[0] == '+' {
		raw = raw[1:]
	}
	dot := -1
	for i, b := range []byte(raw) {
		check()
		if b == '.' && dot < 0 && i > 0 && i < len(raw)-1 {
			dot = i
			continue
		}
		if b < '0' || b > '9' {
			return sicFraction{}, errFractionInvalid
		}
	}
	if len(raw) == 0 {
		return sicFraction{}, errFractionInvalid
	}
	scale := 0
	digits := raw
	if dot >= 0 {
		scale = len(raw) - dot - 1
		digits = raw[:dot] + raw[dot+1:]
	}
	n, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return sicFraction{}, errFractionInvalid
	}
	if negative {
		n.Neg(n)
	}
	d := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	check()
	f, err := fractionFromRat(new(big.Rat).SetFrac(n, d))
	check()
	return f, err
}
