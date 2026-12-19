package compiler

import (
	"encoding/json"
	"io"
	"strings"
	"unicode/utf8"
)

// interpretStructuredJSON preserves exact scalar domains and detects
// duplicate decoded keys before any object representation is published.
func interpretStructuredJSON(raw string, check func()) (sicValue, error) {
	if len(raw) > structuredMaxBytes {
		return sicValue{}, errStructuredLimit
	}
	if !utf8.ValidString(raw) {
		return sicValue{}, errStructuredDomain
	}
	if err := validateJSONScalarEscapes(raw, check); err != nil {
		return sicValue{}, err
	}
	if start, ok := structuredIntegerArrayStart(raw); ok {
		budget := structuredMaxNodes
		return readStructuredIntegerArrayNode(raw, &start, 1, &budget, check)
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	budget := structuredMaxNodes
	value, err := readStructuredJSON(decoder, 1, &budget, check)
	if err != nil {
		return sicValue{}, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return sicValue{}, errStructuredDomain
	}
	return value, nil
}

func readStructuredJSON(decoder *json.Decoder, depth int, budget *int, check func()) (sicValue, error) {
	if check != nil {
		check()
	}
	if depth > structuredMaxDepth || *budget <= 0 {
		return sicValue{}, errStructuredLimit
	}
	*budget--
	token, err := decoder.Token()
	if err != nil {
		return sicValue{}, err
	}
	switch token := token.(type) {
	case nil:
		return valueFromVoid(), nil
	case bool:
		return valueFromBoolean(token), nil
	case string:
		return valueFromText(token), nil
	case json.Number:
		integer, err := parseInteger(string(token))
		if err != nil {
			return sicValue{}, err
		}
		return valueFromInteger(integer), nil
	case json.Delim:
		switch token {
		case '{':
			fields := []structuredField{}
			seen := map[string]bool{}
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					return sicValue{}, err
				}
				name, ok := key.(string)
				if !ok || seen[name] {
					return sicValue{}, errStructuredDomain
				}
				seen[name] = true
				child, err := readStructuredJSON(decoder, depth+1, budget, check)
				if err != nil {
					return sicValue{}, err
				}
				fields = append(fields, structuredField{name: name, value: child})
			}
			if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
				return sicValue{}, errStructuredDomain
			}
			return takeStructuredCodex(fields)
		case '[':
			items := []sicValue{}
			for decoder.More() {
				child, err := readStructuredJSON(decoder, depth+1, budget, check)
				if err != nil {
					return sicValue{}, err
				}
				items = append(items, child)
			}
			if end, err := decoder.Token(); err != nil || end != json.Delim(']') {
				return sicValue{}, errStructuredDomain
			}
			return takeStructuredLitany(items)
		}
	}
	return sicValue{}, errStructuredDomain
}
