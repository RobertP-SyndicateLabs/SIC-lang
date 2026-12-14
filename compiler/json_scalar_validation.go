package compiler

// validateJSONScalarEscapes rejects unpaired UTF-16 surrogate escapes before
// the host decoder can replace them with U+FFFD. JSON syntax validation
// remains the decoder's responsibility. The caller bounds raw input bytes.
func validateJSONScalarEscapes(raw string, check func()) error {
	inString := false
	for i := 0; i < len(raw); {
		if check != nil {
			check()
		}
		c := raw[i]
		i++
		if c == '"' {
			inString = !inString
			continue
		}
		if !inString || c != '\\' {
			continue
		}
		if i == len(raw) {
			return errStructuredDomain
		}
		escape := raw[i]
		i++
		if escape != 'u' {
			continue
		}
		first, ok := jsonHexQuad(raw, i)
		if !ok {
			return errStructuredDomain
		}
		i += 4
		switch {
		case first >= 0xd800 && first <= 0xdbff:
			if len(raw)-i < 6 || raw[i] != '\\' || raw[i+1] != 'u' {
				return errStructuredDomain
			}
			second, ok := jsonHexQuad(raw, i+2)
			if !ok || second < 0xdc00 || second > 0xdfff {
				return errStructuredDomain
			}
			i += 6
		case first >= 0xdc00 && first <= 0xdfff:
			return errStructuredDomain
		}
	}
	return nil
}

func jsonHexQuad(raw string, start int) (uint16, bool) {
	if start < 0 || len(raw)-start < 4 {
		return 0, false
	}
	var value uint16
	for _, c := range []byte(raw[start : start+4]) {
		value <<= 4
		switch {
		case c >= '0' && c <= '9':
			value |= uint16(c - '0')
		case c >= 'a' && c <= 'f':
			value |= uint16(c-'a') + 10
		case c >= 'A' && c <= 'F':
			value |= uint16(c-'A') + 10
		default:
			return 0, false
		}
	}
	return value, true
}
