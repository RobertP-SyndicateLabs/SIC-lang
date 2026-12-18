package compiler

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Return complete serialized TEXT or no result at all.
func inscribeStructuredJSON(value sicValue, check func()) (string, error) {
	var out strings.Builder
	budget := structuredMaxNodes
	if err := appendStructuredJSON(&out, value, 1, &budget, check); err != nil {
		return "", err
	}
	return out.String(), nil
}

func appendJSONText(out *strings.Builder, text string) error {
	if len(text) > structuredMaxBytes-out.Len() {
		return errStructuredLimit
	}
	out.WriteString(text)
	return nil
}

func appendJSONString(out *strings.Builder, text string) error {
	if !utf8.ValidString(text) {
		return errStructuredDomain
	}
	if len(text) > structuredMaxBytes-out.Len() {
		return errStructuredLimit
	}
	encoded, err := json.Marshal(text)
	if err != nil {
		return err
	}
	return appendJSONText(out, string(encoded))
}

func appendStructuredJSON(out *strings.Builder, value sicValue, depth int, budget *int, check func()) error {
	if check != nil {
		check()
	}
	if depth > structuredMaxDepth || *budget <= 0 {
		return errStructuredLimit
	}
	*budget--
	switch value.kind {
	case valueVoid:
		return appendJSONText(out, "null")
	case valueBoolean:
		if value.b {
			return appendJSONText(out, "true")
		}
		return appendJSONText(out, "false")
	case valueFraction:
		// JSON has no general exact rational scalar or domain tag.
		return errStructuredDomain
	case valueInteger:
		return appendJSONText(out, value.i.String())
	case valueText:
		return appendJSONString(out, value.s)
	case valueCodex:
		if value.structured == nil {
			return errStructuredDomain
		}
		if err := appendJSONText(out, "{"); err != nil {
			return err
		}
		for i, field := range value.structured.fields {
			if i != 0 {
				if err := appendJSONText(out, ","); err != nil {
					return err
				}
			}
			if err := appendJSONString(out, field.name); err != nil {
				return err
			}
			if err := appendJSONText(out, ":"); err != nil {
				return err
			}
			if err := appendStructuredJSON(out, field.value, depth+1, budget, check); err != nil {
				return err
			}
		}
		return appendJSONText(out, "}")
	case valueLitany:
		if value.structured == nil {
			return errStructuredDomain
		}
		if err := appendJSONText(out, "["); err != nil {
			return err
		}
		for i, item := range value.structured.items {
			if i != 0 {
				if err := appendJSONText(out, ","); err != nil {
					return err
				}
			}
			if err := appendStructuredJSON(out, item, depth+1, budget, check); err != nil {
				return err
			}
		}
		return appendJSONText(out, "]")
	}
	return errStructuredDomain
}
