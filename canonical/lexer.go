package canonical

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type scanner struct {
	source string
	name   string
	pos    Position
	tokens []Token
}

func initialPosition() Position {
	return Position{
		Line:   1,
		Column: 1,
	}
}

// Lex scans an entire C1 manuscript.
//
// It returns no executable token stream when
// lexical invalidity is discovered.
//
// It does not validate instruction structure,
// bindings, types or runtime semantics.
func Lex(source, name string) ([]Token, error) {
	if err := validateSource(source, name); err != nil {
		return nil, err
	}

	s := scanner{
		source: source,
		name:   name,
		pos:    initialPosition(),
	}

	for !s.done() {
		start := s.pos

		switch c := s.current(); {
		case c == ' ' || c == '\t':
			s.advance()

		case c == '\n' || c == '\r':
			s.advance()
			s.emit(Newline, start, "\n")

		case c == '/' && s.peekByte(1) == '/':
			s.skipComment()

		case isIdentifierStart(c):
			s.scanWord()

		case isDigit(c):
			s.scanInteger()

		case c == '"':
			if err := s.scanText(); err != nil {
				return nil, err
			}

		default:
			if err := s.scanSymbol(); err != nil {
				return nil, err
			}
		}
	}

	s.emit(EOF, s.pos, "")

	return s.tokens, nil
}

// Preflight validates encoding and source integrity,
// including content within comments.
func validateSource(source, name string) error {
	pos := initialPosition()

	for pos.Offset < len(source) {
		r, width := utf8.DecodeRuneInString(
			source[pos.Offset:],
		)

		start := pos

		if r == utf8.RuneError && width == 1 {
			end := pos
			end.Offset++
			end.Column++

			return &Diagnostic{
				Source:  name,
				Code:    InvalidUTF8,
				Message: "invalid UTF-8 encoding",
				Span:    Span{Start: start, End: end},
			}
		}

		if r == '\r' {
			if pos.Offset+1 >= len(source) ||
				source[pos.Offset+1] != '\n' {

				end := pos
				end.Offset++
				end.Column++

				return &Diagnostic{
					Source:  name,
					Code:    InvalidNewline,
					Message: "bare carriage return",
					Span:    Span{Start: start, End: end},
				}
			}

			width = 2
			r = '\n'
		}

		pos.Offset += width

		if r == '\n' {
			pos.Line++
			pos.Column = 1
		} else {
			pos.Column++
		}

		switch {
		case r == 0:
			return &Diagnostic{
				Source:  name,
				Code:    EmbeddedNUL,
				Message: "embedded NUL character",
				Span:    Span{Start: start, End: pos},
			}

		case unicode.IsControl(r) &&
			r != '\t' && r != '\n':

			return &Diagnostic{
				Source:  name,
				Code:    InvalidControl,
				Message: "unescaped control character",
				Span:    Span{Start: start, End: pos},
			}
		}
	}

	return nil
}

func (s *scanner) done() bool {
	return s.pos.Offset >= len(s.source)
}

func (s *scanner) current() rune {
	if s.done() {
		return 0
	}

	r, _ := utf8.DecodeRuneInString(
		s.source[s.pos.Offset:],
	)

	return r
}

func (s *scanner) peekByte(distance int) byte {
	i := s.pos.Offset + distance

	if i >= len(s.source) {
		return 0
	}

	return s.source[i]
}

// advance consumes a single code point,
// or one normalized CRLF newline.
func (s *scanner) advance() rune {
	if s.done() {
		return 0
	}

	r, width := utf8.DecodeRuneInString(
		s.source[s.pos.Offset:],
	)

	if r == '\r' && s.peekByte(1) == '\n' {
		r = '\n'
		width = 2
	}

	s.pos.Offset += width

	if r == '\n' {
		s.pos.Line++
		s.pos.Column = 1
	} else {
		s.pos.Column++
	}

	return r
}

func (s *scanner) emit(
	kind Kind,
	start Position,
	value string,
) {
	s.tokens = append(s.tokens, Token{
		Kind:   kind,
		Lexeme: s.source[start.Offset:s.pos.Offset],
		Value:  value,
		Span: Span{
			Start: start,
			End:   s.pos,
		},
	})
}

func (s *scanner) fail(
	code DiagnosticCode,
	start Position,
	message string,
) error {
	return &Diagnostic{
		Source:  s.name,
		Code:    code,
		Message: message,
		Span: Span{
			Start: start,
			End:   s.pos,
		},
	}
}

func isIdentifierStart(r rune) bool {
	return r >= 'a' && r <= 'z' ||
		r >= 'A' && r <= 'Z' ||
		r == '_'
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isIdentifierPart(r rune) bool {
	return isIdentifierStart(r) || isDigit(r)
}

func (s *scanner) skipComment() {
	for !s.done() {
		r := s.current()

		if r == '\n' || r == '\r' {
			return
		}

		s.advance()
	}
}

func (s *scanner) scanWord() {
	start := s.pos

	for !s.done() &&
		isIdentifierPart(s.current()) {

		s.advance()
	}

	word := s.source[start.Offset:s.pos.Offset]

	if IsKeyword(word) {
		s.emit(
			Keyword,
			start,
			strings.ToUpper(word),
		)
		return
	}

	s.emit(Identifier, start, word)
}

// INTEGER remains textual at the lexical boundary.
// Numerical resource bounds belong to validation.
func (s *scanner) scanInteger() {
	start := s.pos

	for !s.done() && isDigit(s.current()) {
		s.advance()
	}

	s.emit(
		Integer,
		start,
		s.source[start.Offset:s.pos.Offset],
	)
}

func (s *scanner) scanText() error {
	start := s.pos

	s.advance()

	var value strings.Builder

	for !s.done() {
		r := s.current()

		switch r {
		case '"':
			s.advance()
			s.emit(Text, start, value.String())
			return nil

		case '\n', '\r':
			return s.fail(
				UnterminatedText,
				start,
				"TEXT cannot cross a physical newline",
			)

		case '\\':
			escapeStart := s.pos

			s.advance()

			if s.done() {
				return s.fail(
					UnterminatedText,
					start,
					"unfinished TEXT literal",
				)
			}

			if s.current() == '\n' ||
				s.current() == '\r' {

				return s.fail(
					InvalidEscape,
					escapeStart,
					"newline cannot be escaped",
				)
			}

			escaped := s.advance()

			switch escaped {
			case 'n':
				value.WriteByte('\n')
			case 'r':
				value.WriteByte('\r')
			case 't':
				value.WriteByte('\t')
			case '"':
				value.WriteByte('"')
			case '\\':
				value.WriteByte('\\')
			default:
				return s.fail(
					InvalidEscape,
					escapeStart,
					"unsupported TEXT escape",
				)
			}

		default:
			value.WriteRune(s.advance())
		}
	}

	return s.fail(
		UnterminatedText,
		start,
		"unterminated TEXT literal",
	)
}

func (s *scanner) scanSymbol() error {
	start := s.pos
	r := s.advance()

	var kind Kind

	switch r {
	case '.':
		kind = Period
	case ':':
		kind = Colon
	case ',':
		kind = Comma
	case '(':
		kind = LParen
	case ')':
		kind = RParen
	case '+':
		kind = Plus
	case '-':
		kind = Minus
	case '*':
		kind = Star
	case '/':
		kind = Slash
	case '%':
		kind = Percent

	case '=':
		if s.current() != '=' {
			return s.fail(
				IllegalCharacter,
				start,
				"single equals is not a C1 operator",
			)
		}

		s.advance()
		kind = Equal

	case '!':
		if s.current() != '=' {
			return s.fail(
				IllegalCharacter,
				start,
				"standalone exclamation is invalid",
			)
		}

		s.advance()
		kind = NotEqual

	case '>':
		kind = Greater

		if s.current() == '=' {
			s.advance()
			kind = GreaterEq
		}

	case '<':
		kind = Less

		if s.current() == '=' {
			s.advance()
			kind = LessEq
		}

	default:
		return s.fail(
			IllegalCharacter,
			start,
			"character is not permitted in C1",
		)
	}

	s.emit(
		kind,
		start,
		s.source[start.Offset:s.pos.Offset],
	)

	return nil
}
