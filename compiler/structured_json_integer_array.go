package compiler

import "encoding/json"

// Fast decoding is limited to small inputs so the extra syntax preflight
// is bounded between existing cancellation checkpoints. Other documents
// keep the general decoder, including all of its failure behavior.
const structuredIntegerArrayMaxBytes = 64 * 1024

func structuredIntegerArrayStart(raw string) (int, bool) {
	if len(raw) > structuredIntegerArrayMaxBytes {
		return 0, false
	}
	start := integerArraySpace(raw, 0)
	if start == len(raw) || raw[start] != '[' {
		return 0, false
	}
	for i := start + 1; i < len(raw); i++ {
		switch c := raw[i]; c {
		case '[', ']', ',', ' ', '\t', '\r', '\n', '-':
		default:
			if c < '0' || c > '9' {
				return 0, false
			}
		}
	}
	// The standard library still owns syntax, including leading zeros,
	// delimiters, whitespace, and the requirement of one complete value.
	return start, json.Valid([]byte(raw))
}

func integerArraySpace(raw string, i int) int {
	for i < len(raw) {
		switch raw[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

// Read only a standard-validated array of exact integers and nested arrays.
// i arrives at a value, after any whitespace. The general decoder's
// traversal order, pre-node callback, budget checks and constructors still
// apply. Every other document follows readStructuredJSON.
func readStructuredIntegerArrayNode(raw string, i *int, depth int, budget *int, check func()) (sicValue, error) {
	if check != nil {
		check()
	}
	if depth > structuredMaxDepth || *budget <= 0 {
		return sicValue{}, errStructuredLimit
	}
	*budget--
	if raw[*i] != '[' {
		start := *i
		if raw[*i] == '-' {
			*i++
		}
		for *i < len(raw) && raw[*i] >= '0' && raw[*i] <= '9' {
			*i++
		}
		integer, err := parseInteger(raw[start:*i])
		if err != nil {
			return sicValue{}, err
		}
		return valueFromInteger(integer), nil
	}

	*i = integerArraySpace(raw, *i+1)
	items := []sicValue{}
	for raw[*i] != ']' {
		child, err := readStructuredIntegerArrayNode(raw, i, depth+1, budget, check)
		if err != nil {
			return sicValue{}, err
		}
		items = append(items, child)
		*i = integerArraySpace(raw, *i)
		if raw[*i] == ',' {
			*i = integerArraySpace(raw, *i+1)
		}
	}
	*i++
	return takeStructuredLitany(items)
}
