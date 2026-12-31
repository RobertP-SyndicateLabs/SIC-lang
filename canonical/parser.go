package canonical

import "strings"

const (
	UnexpectedToken   DiagnosticCode = "C1-P001"
	ExpectedToken     DiagnosticCode = "C1-P002"
	InvalidHeader     DiagnosticCode = "C1-P003"
	InvalidClosure    DiagnosticCode = "C1-P004"
	InvalidBoundary   DiagnosticCode = "C1-P005"
	InvalidExpression DiagnosticCode = "C1-P006"
	ParserLimit       DiagnosticCode = "C1-P007"
)

// Experimental structural resource guards.
// These are not finalized language-wide resource limits.
const maxParserDepth = 256
const maxParserSourceBytes = 4 * 1024 * 1024
const maxParserTokens = 500000

type parserAbort struct {
	diagnostic *Diagnostic
}

type structuralParser struct {
	tokens []Token
	index  int
	name   string
	depth  int
	groups int
}

// Parse recognizes a complete manuscript without executing it.
// It returns no partial manuscript on lexical or grammar failure.
func Parse(source, name string) (
	result *Manuscript,
	err error,
) {
	if len(source) > maxParserSourceBytes {
		start := initialPosition()

		return nil, &Diagnostic{
			Source:  name,
			Code:    ParserLimit,
			Message: "experimental source-size limit exceeded",
			Span:    Span{Start: start, End: start},
		}
	}

	tokens, err := Lex(source, name)
	if err != nil {
		return nil, err
	}

	if len(tokens) > maxParserTokens {
		return nil, &Diagnostic{
			Source:  name,
			Code:    ParserLimit,
			Message: "experimental token limit exceeded",
			Span:    tokens[maxParserTokens].Span,
		}
	}

	p := &structuralParser{
		tokens: tokens,
		name:   name,
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(parserAbort); ok {
				result = nil
				err = failure.diagnostic
				return
			}

			// Unexpected implementation faults must
			// not masquerade as source diagnostics.
			panic(recovered)
		}
	}()

	return p.manuscript(), nil
}

func (p *structuralParser) current() Token {
	return p.tokens[p.index]
}

func (p *structuralParser) previous() Token {
	if p.index == 0 {
		return p.current()
	}
	return p.tokens[p.index-1]
}

func (p *structuralParser) take() Token {
	token := p.current()
	if token.Kind != EOF {
		p.index++
	}
	return token
}

func (p *structuralParser) at(kind Kind) bool {
	return p.current().Kind == kind
}

func (p *structuralParser) word(word string) bool {
	token := p.current()
	return token.Kind == Keyword && token.Value == word
}

func (p *structuralParser) fail(
	code DiagnosticCode,
	message string,
) {
	panic(parserAbort{
		diagnostic: &Diagnostic{
			Source:  p.name,
			Code:    code,
			Message: message,
			Span:    p.current().Span,
		},
	})
}

func (p *structuralParser) expect(kind Kind) Token {
	if kind == Identifier && p.at(Identifier) &&
		strings.HasPrefix(
			strings.ToUpper(p.current().Value),
			"__SIC_",
		) {
		p.fail(
			UnexpectedToken,
			"identifier uses reserved internal namespace",
		)
	}

	if !p.at(kind) {
		p.fail(ExpectedToken, "expected "+string(kind))
	}
	return p.take()
}

func (p *structuralParser) expectWord(word string) Token {
	if !p.word(word) {
		p.fail(ExpectedToken, "expected "+word)
	}
	return p.take()
}

func (p *structuralParser) skipLines() {
	for p.at(Newline) {
		p.take()
	}
}

// A complete instruction or structural header ends
// at a physical newline, except the final WORK period
// which may be followed directly by EOF.
func (p *structuralParser) lineEnd(allowEOF bool) {
	if allowEOF && p.at(EOF) {
		return
	}

	if !p.at(Newline) {
		p.fail(
			InvalidBoundary,
			"expected end of logical instruction",
		)
	}

	p.skipLines()
}

func (p *structuralParser) span(start Position) Span {
	return Span{
		Start: start,
		End:   p.previous().Span.End,
	}
}

func (p *structuralParser) enter() {
	p.depth++
	if p.depth > maxParserDepth {
		p.fail(ParserLimit, "structural nesting limit exceeded")
	}
}

func (p *structuralParser) leave() {
	p.depth--
}

// Optional continuation clauses may begin on a later
// physical line. A failed lookahead consumes nothing.
func (p *structuralParser) optionalWord(word string) bool {
	saved := p.index
	p.skipLines()

	if p.word(word) {
		p.take()
		return true
	}

	p.index = saved
	return false
}

// optionalDrawingUpon recognizes a contextual phrase only at a clause
// boundary. Neither component becomes a globally reserved keyword.
func (p *structuralParser) optionalDrawingUpon() bool {
	saved := p.index
	p.skipLines()

	if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "DRAWING") {
		p.index = saved
		return false
	}

	p.take()
	if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "UPON") {
		p.fail(ExpectedToken, "expected UPON after DRAWING")
	}
	p.take()
	return true
}

// VISIBLE SIGILS is contextual vocabulary, not globally reserved.
func (p *structuralParser) optionalVisibleSigils() bool {
	if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "VISIBLE") {
		return false
	}
	p.take()
	if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "SIGILS") {
		p.fail(ExpectedToken, "expected SIGILS after VISIBLE")
	}
	p.take()
	return true
}

func (p *structuralParser) contextReference() ContextReference {
	start := p.expectWord("SIGIL").Span.Start
	name := p.expect(Identifier).Value
	return ContextReference{Name: name, Span: p.span(start)}
}

func (p *structuralParser) manuscript() *Manuscript {
	p.skipLines()
	start := p.current().Span.Start

	p.expectWord("LANGUAGE")
	if !p.at(Text) ||
		p.current().Value != "SIC 1.0" {
		p.fail(InvalidHeader, "expected LANGUAGE version SIC 1.0")
	}

	language := p.take().Value
	p.expect(Period)
	p.lineEnd(false)

	p.expectWord("GRAMMAR")
	p.expectWord("CANONICAL")
	p.expect(Period)
	p.lineEnd(false)

	p.expectWord("SCROLL")
	scroll := p.expect(Identifier).Value
	p.expect(Period)
	p.lineEnd(false)

	p.expectWord("MODE")
	p.expectWord("CHANT")
	p.expect(Period)
	p.lineEnd(false)

	p.expectWord("PROFILE")
	p.expectWord("CIVIL")
	p.expect(Period)
	p.lineEnd(false)

	result := &Manuscript{
		Language: language,
		Grammar:  "CANONICAL",
		Scroll:   scroll,
		Mode:     "CHANT",
		Profile:  "CIVIL",
	}

	if !p.word("WORK") {
		p.fail(ExpectedToken, "expected WORK definition")
	}

	for p.word("WORK") {
		result.Works = append(result.Works, p.undertaking())
		p.skipLines()
	}

	p.expect(EOF)
	result.Span = Span{
		Start: start,
		End:   p.current().Span.End,
	}

	return result
}

func (p *structuralParser) valueType() string {
	if p.at(Identifier) {
		switch strings.ToUpper(p.current().Value) {
		case "CODEX", "LITANY", "VOID", "FRACTION", "BYTES":
			return strings.ToUpper(p.take().Value)
		}
	}
	// TRUTH is the preferred source spelling. Preserve the established
	// normalized logical identity for compatibility and execution.
	if p.at(Identifier) && strings.EqualFold(p.current().Value, "TRUTH") {
		p.take()
		return "BOOLEAN"
	}
	if p.word("INTEGER") ||
		p.word("TEXT") ||
		p.word("BOOLEAN") {
		return p.take().Value
	}

	p.fail(ExpectedToken, "expected value type")
	return ""
}

func (p *structuralParser) parameter() Parameter {
	start := p.expectWord("SIGIL").Span.Start
	name := p.expect(Identifier).Value
	p.expectWord("AS")
	kind := p.valueType()

	return Parameter{
		Name: name,
		Type: kind,
		Span: p.span(start),
	}
}

func (p *structuralParser) undertaking() Undertaking {
	start := p.expectWord("WORK").Span.Start

	result := Undertaking{
		Name: p.expect(Identifier).Value,
	}

	if p.optionalWord("WITH") {
		p.skipLines()

		for {
			result.Parameters = append(
				result.Parameters,
				p.parameter(),
			)

			if !p.at(Comma) {
				break
			}

			p.take()
			p.skipLines()
		}
	}

	if p.optionalDrawingUpon() {
		p.skipLines()
		if p.optionalVisibleSigils() {
			result.BroadContext = true
			if !p.optionalWord("MUST") {
				p.fail(ExpectedToken, "expected MUST KNOW after broad context")
			}
			if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "KNOW") {
				p.fail(ExpectedToken, "expected KNOW after MUST")
			}
			p.take()
			p.skipLines()
			for {
				dependency := p.parameter()
				if p.optionalWord("TO") {
					if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "ALTER") {
						p.fail(ExpectedToken, "expected ALTER after TO")
					}
					p.take()
					dependency.ToAlter = true
				}
				result.RequiredContext = append(result.RequiredContext, dependency)
				if !p.at(Comma) {
					break
				}
				p.take()
				p.skipLines()
			}
		} else {
			for {
				result.Context = append(result.Context, p.parameter())
				if !p.at(Comma) {
					break
				}
				p.take()
				p.skipLines()
			}
		}
	}

	if p.optionalWord("SEALED") {
		result.Sealed = true
		p.expectWord("BY")
		result.SealToken = p.expect(Text).Value

		if strings.TrimSpace(result.SealToken) == "" ||
			strings.TrimSpace(result.SealToken) != result.SealToken {
			p.fail(
				UnexpectedToken,
				"seal declaration requires nonblank TEXT without surrounding whitespace",
			)
		}
	}

	if p.optionalWord("MUST") {
		p.expectWord("YIELD")
		result.ReturnType = p.valueType()
	}

	p.expect(Colon)
	p.lineEnd(false)

	result.Body = p.passage()
	p.closePassage("WORK")
	p.expect(Period)

	result.Span = p.span(start)
	p.lineEnd(true)

	return result
}

func (p *structuralParser) passage() []Instruction {
	p.enter()
	defer p.leave()

	var body []Instruction

	for {
		p.skipLines()

		if p.word("CEASE") ||
			p.word("OTHERWISE") ||
			p.word("FALLS") {
			return body
		}

		if p.at(EOF) {
			p.fail(InvalidClosure, "unclosed passage")
		}

		body = append(body, p.instruction())
	}
}

func (p *structuralParser) closePassage(owner string) {
	if !p.word("CEASE") {
		p.fail(InvalidClosure, "expected CEASE "+owner)
	}

	p.take()

	if !p.word(owner) {
		p.fail(InvalidClosure, "expected CEASE "+owner)
	}

	p.take()
}

// becomesMutation recognizes the contextual mutation
// introduction without consuming either token.
func (p *structuralParser) becomesMutation() bool {
	if !p.at(Identifier) || p.index+1 >= len(p.tokens) {
		return false
	}

	next := p.tokens[p.index+1]

	return next.Kind == Identifier &&
		strings.EqualFold(next.Value, "BECOMES")
}

func (p *structuralParser) instruction() Instruction {
	start := p.current().Span.Start
	var result Instruction

	switch {

	case p.word("SIGIL") ||
		p.word("INVISIBLE") ||
		p.word("EPHEMERAL"):

		for p.word("INVISIBLE") ||
			p.word("EPHEMERAL") {

			if p.word("INVISIBLE") {
				if result.Invisible {
					p.fail(
						UnexpectedToken,
						"duplicate INVISIBLE modifier",
					)
				}
				result.Invisible = true
			} else {
				if result.Ephemeral {
					p.fail(
						UnexpectedToken,
						"duplicate EPHEMERAL modifier",
					)
				}
				result.Ephemeral = true
			}

			p.take()
		}

		if result.Ephemeral &&
			!result.Invisible &&
			p.at(Colon) {

			result.Kind = LifetimeBlock

			p.take()
			p.lineEnd(false)

			result.Body = p.passage()
			p.closePassage("EPHEMERAL")

		} else {
			p.expectWord("SIGIL")

			result.Kind = Establishment
			result.Name = p.expect(Identifier).Value

			if p.word("AS") {
				p.take()
				result.Type = p.valueType()
			}

			p.expectWord("BE")
			p.skipLines()
			result.Expression = p.expression(1)
		}

	case p.becomesMutation():
		result.Kind = Mutation
		result.Name = p.expect(Identifier).Value

		if !p.at(Identifier) ||
			!strings.EqualFold(p.current().Value, "BECOMES") {
			p.fail(
				ExpectedToken,
				"expected BECOMES after mutation destination",
			)
		}

		p.take()
		p.skipLines()
		result.Expression = p.expression(1)

	case p.word("SET"):
		p.fail(
			UnexpectedToken,
			"canonical mutation uses destination BECOMES expression instead of SET destination TO expression",
		)

	case p.word("CHOIR"):
		p.take()
		result.Kind = ChoirBlock

		p.expect(Colon)
		p.lineEnd(false)

		// CHOIR contains only ordinary SUMMON
		// instructions in this bounded increment.
		for p.word("SUMMON") {
			result.Body = append(
				result.Body,
				p.instruction(),
			)
		}

		if len(result.Body) == 0 {
			p.fail(
				UnexpectedToken,
				"CHOIR requires at least one SUMMON WORK",
			)
		}

		p.closePassage("CHOIR")

	case p.word("WEAVE"):
		p.take()
		result.Kind = WeaveBlock

		p.expect(Colon)
		p.lineEnd(false)

		// WEAVE contains only ordinary SUMMON
		// instructions in this bounded increment.
		for p.word("SUMMON") {
			result.Body = append(
				result.Body,
				p.instruction(),
			)
		}

		if len(result.Body) == 0 {
			p.fail(
				UnexpectedToken,
				"WEAVE requires at least one SUMMON WORK",
			)
		}

		p.closePassage("WEAVE")

	case p.word("SUSTAIN"):
		p.take()
		p.expectWord("ALTAR")
		result.Kind = SustainAltar

	case p.word("ALTAR"):
		result.Kind = AltarBlock
		result.Altar = p.altarDeclaration()

	case p.word("SUMMON"):
		result = p.invocation()

	case p.word("BESTOW"):
		p.take()
		result.Kind = Return
		p.skipLines()
		result.Expression = p.expression(1)

	case p.contextualTextWord(0, "AWAIT"):
		p.take()
		result.Kind = Suspension
		result.Expression = p.expressionFollowedBy(1, followDuration)
		unit := strings.ToUpper(p.current().Value)
		if !isTemporalUnit(unit) {
			p.fail(ExpectedToken, "expected explicit temporal unit")
		}
		result.Type = strings.TrimSuffix(unit, "S")
		p.take()

	case p.contextualTextWord(0, "SCRIBE"):
		p.take()
		p.expect(Colon)
		p.skipLines()
		result.Kind = DiagnosticObservation
		result.Expression = p.expression(1)

	case p.word("SAY"):
		p.take()
		p.expect(Colon)
		p.skipLines()
		result.Kind = Communication
		result.Expression = p.expression(1)

	case p.word("OMEN"):
		p.take()
		result.Kind = OmenBlock
		result.Name = p.expect(Text).Value

		p.expect(Colon)
		p.lineEnd(false)

		result.Body = p.passage()

		p.expectWord("FALLS")
		p.expectWord("TO")
		p.expectWord("RUIN")

		p.expect(Colon)
		p.lineEnd(false)

		result.Recovery = p.passage()

		p.closePassage("OMEN")

	case p.word("RAISE"):
		p.take()
		p.expectWord("OMEN")
		result.Kind = Failure

		literal := p.expect(Text)
		result.Expression = &Expression{
			Kind:  TextExpression,
			Value: literal.Value,
			Span:  literal.Span,
		}

	case p.word("CLAIM"):
		p.take()
		p.expectWord("CORE")
		result.Kind = ClaimCore
		result.Name = p.expect(Identifier).Value

	case p.word("RELEASE"):
		p.take()
		p.expectWord("CORE")
		result.Kind = ReleaseCore
		result.Name = p.expect(Identifier).Value

	case p.word("CHAMBER"):
		p.take()

		result.Kind = ChamberBlock
		result.Name = p.expect(Identifier).Value

		p.expect(Colon)
		p.lineEnd(false)

		result.Body = p.passage()
		p.closePassage("CHAMBER")

	case p.word("DISCERN"):
		result = p.conditional()

	case p.word("REPEAT"):
		result = p.iteration()

	default:
		p.fail(
			UnexpectedToken,
			"unrecognized canonical instruction",
		)
	}

	result.Span = p.span(start)
	p.lineEnd(false)

	return result
}

func (p *structuralParser) invocation() Instruction {
	p.expectWord("SUMMON")
	p.expectWord("WORK")

	result := Instruction{
		Kind: Invocation,
		Name: p.expect(Identifier).Value,
	}

	if p.optionalWord("WITH") {
		p.skipLines()

		if p.word("SEAL") {
			p.take()
			p.skipLines()
			result.Seal = p.sealArgument()
		} else {
			for {
				result.Arguments = append(
					result.Arguments,
					p.argument(),
				)

				if !p.at(Comma) {
					break
				}

				p.take()
				p.skipLines()
			}

			if p.optionalWord("WITH") {
				p.expectWord("SEAL")
				p.skipLines()
				result.Seal = p.sealArgument()
			}
		}
	}

	if p.optionalDrawingUpon() {
		p.skipLines()
		if p.optionalVisibleSigils() {
			result.BroadContext = true
		} else {
			for {
				result.Context = append(result.Context, p.contextReference())
				if !p.at(Comma) {
					break
				}
				p.take()
				p.skipLines()
			}
		}
	}

	saved := p.index
	p.skipLines()
	// A later-line mutation is an existing instruction, not a renewal
	// clause. Keep its newline available to the invocation boundary.
	// Same-line malformed renewal clauses still fail explicitly.
	if p.at(Identifier) && strings.EqualFold(p.current().Value, "RENEWING") &&
		!(p.index != saved && p.becomesMutation()) {
		p.take()
		p.skipLines()
		if !p.at(Identifier) || !strings.EqualFold(p.current().Value, "OBSERVATIONS") {
			p.fail(ExpectedToken, "expected OBSERVATIONS after RENEWING")
		}
		p.take()
		result.RenewObservations = true
	} else {
		p.index = saved
	}
	if p.optionalWord("TO") {
		p.expectWord("YIELD")
		p.expectWord("SIGIL")
		result.Capture = p.expect(Identifier).Value
	}

	return result
}

func (p *structuralParser) sealArgument() *Expression {
	if p.word("SIGIL") {
		return p.argument()
	}

	if p.at(Text) {
		return p.primary()
	}

	p.fail(
		ExpectedToken,
		"expected TEXT literal or explicit SIGIL seal",
	)

	return nil
}

func (p *structuralParser) argument() *Expression {
	if p.word("SIGIL") {
		start := p.take().Span.Start
		name := p.expect(Identifier)

		return &Expression{
			Kind:  ReferenceExpression,
			Value: name.Value,
			Span:  p.span(start),
		}
	}

	if p.at(Integer) || p.at(Text) ||
		p.word("TRUE") || p.word("FALSE") {
		return p.primary()
	}

	p.fail(
		ExpectedToken,
		"expected literal or explicit SIGIL argument",
	)

	return nil
}

func (p *structuralParser) conditional() Instruction {
	start := p.expectWord("DISCERN").Span.Start

	result := Instruction{
		Kind: Conditional,
	}

	condition := p.expression(1)
	p.expect(Colon)
	p.lineEnd(false)

	branch := Branch{
		Condition: condition,
		Body:      p.passage(),
		Span:      p.span(start),
	}

	result.Branches = append(result.Branches, branch)

	for p.word("OTHERWISE") {
		branchStart := p.take().Span.Start
		var alternative *Expression

		if p.word("DISCERN") {
			p.take()
			alternative = p.expression(1)
		}

		p.expect(Colon)
		p.lineEnd(false)

		next := Branch{
			Condition: alternative,
			Body:      p.passage(),
			Span:      p.span(branchStart),
		}

		result.Branches = append(result.Branches, next)

		if alternative == nil {
			break
		}
	}

	p.closePassage("DISCERN")

	return result
}

func (p *structuralParser) iteration() Instruction {
	p.expectWord("REPEAT")
	p.expectWord("WHILE")

	result := Instruction{
		Kind:       Iteration,
		Expression: p.expression(1),
	}

	p.expect(Colon)
	p.lineEnd(false)

	result.Body = p.passage()
	p.closePassage("REPEAT")

	return result
}

// isTemporalUnit recognizes the established AWAIT unit spellings. It is
// shared with contextual-expression delimiter lookahead.
func isTemporalUnit(unit string) bool {
	switch unit {
	case "NANOSECOND", "NANOSECONDS", "MICROSECOND", "MICROSECONDS",
		"MILLISECOND", "MILLISECONDS", "SECOND", "SECONDS",
		"MINUTE", "MINUTES", "HOUR", "HOURS":
		return true
	default:
		return false
	}
}
