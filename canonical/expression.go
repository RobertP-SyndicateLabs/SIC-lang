package canonical

import "strings"

type expressionOperator struct {
	name       string
	precedence int
	width      int
	comparison bool
}

func (p *structuralParser) phrase(words ...string) bool {
	for i, word := range words {
		index := p.index + i

		if index >= len(p.tokens) {
			return false
		}

		token := p.tokens[index]

		if token.Kind != Keyword ||
			token.Value != word {
			return false
		}
	}

	return true
}

func (p *structuralParser) contextualTextWord(offset int, word string) bool {
	index := p.index + offset
	if index >= len(p.tokens) {
		return false
	}
	token := p.tokens[index]
	return (token.Kind == Identifier || token.Kind == Keyword) && strings.EqualFold(token.Value, word)
}

func (p *structuralParser) binaryOperator() expressionOperator {
	switch p.current().Kind {
	case Plus:
		return expressionOperator{OpAdd, 5, 1, false}
	case Minus:
		return expressionOperator{OpSubtract, 5, 1, false}
	case Star:
		return expressionOperator{OpMultiply, 6, 1, false}
	case Slash:
		return expressionOperator{OpDivide, 6, 1, false}
	case Percent:
		return expressionOperator{OpRemainder, 6, 1, false}
	case Equal:
		return expressionOperator{OpEqual, 4, 1, true}
	case NotEqual:
		return expressionOperator{OpNotEqual, 4, 1, true}
	case Greater:
		return expressionOperator{OpGreater, 4, 1, true}
	case Less:
		return expressionOperator{OpLess, 4, 1, true}
	case GreaterEq:
		return expressionOperator{OpGreaterEqual, 4, 1, true}
	case LessEq:
		return expressionOperator{OpLessEqual, 4, 1, true}
	}

	// Contextual literary predicates preserve identifier spellings
	// outside the binary operator position.
	if p.contextualTextWord(0, "CONTAINS") {
		return expressionOperator{OpContains, 4, 1, true}
	}
	if (p.contextualTextWord(0, "BEGINS") || p.contextualTextWord(0, "STARTS")) && p.contextualTextWord(1, "WITH") {
		return expressionOperator{OpStartsWith, 4, 2, true}
	}
	if p.contextualTextWord(0, "ENDS") && p.contextualTextWord(1, "WITH") {
		return expressionOperator{OpEndsWith, 4, 2, true}
	}

	switch {
	case p.word("OR"):
		return expressionOperator{OpOr, 1, 1, false}

	case p.word("AND"):
		return expressionOperator{OpAnd, 2, 1, false}

	case p.word("EQUALS"):
		return expressionOperator{OpEqual, 4, 1, true}

	case p.phrase("DOES", "NOT", "EQUAL"):
		return expressionOperator{OpNotEqual, 4, 3, true}

	case p.phrase("IS", "GREATER", "THAN"):
		return expressionOperator{OpGreater, 4, 3, true}

	case p.phrase("IS", "LESS", "THAN"):
		return expressionOperator{OpLess, 4, 3, true}

	case p.phrase("IS", "AT", "LEAST"):
		return expressionOperator{OpGreaterEqual, 4, 3, true}

	case p.phrase("IS", "AT", "MOST"):
		return expressionOperator{OpLessEqual, 4, 3, true}
	}

	return expressionOperator{}
}

// expression uses precedence climbing.
// It constructs expressions without evaluating them.
func (p *structuralParser) expression(
	minimum int,
) *Expression {
	p.enter()
	defer p.leave()

	if p.groups > 0 {
		p.skipLines()
	}

	left := p.prefix(minimum)
	compared := false

	for {
		if p.groups > 0 {
			p.skipLines()
		}

		op := p.binaryOperator()

		if op.width == 0 ||
			op.precedence < minimum {
			break
		}

		if op.comparison && compared {
			p.fail(
				InvalidExpression,
				"comparison chaining is not permitted",
			)
		}

		if op.comparison {
			compared = true
		}

		for i := 0; i < op.width; i++ {
			p.take()
		}

		// An incomplete binary expression may continue
		// on the following physical line.
		p.skipLines()

		right := p.expression(op.precedence + 1)

		left = &Expression{
			Kind:     BinaryExpression,
			Operator: op.name,
			Left:     left,
			Right:    right,
			Span: Span{
				Start: left.Span.Start,
				End:   right.Span.End,
			},
		}
	}

	return left
}

// literaryTextPrefix recognizes only unambiguous operand starts.
// Parenthesized forms remain handled by primary. A contextual
// infix predicate following a name takes priority over prefix use.
func (p *structuralParser) literaryTextPrefix() string {
	if !p.at(Identifier) || p.index+1 >= len(p.tokens) {
		return ""
	}
	name := strings.ToUpper(p.current().Value)
	switch name {
	case "EXALT":
		name = "UPPER"
	case "HUMBLE":
		name = "LOWER"
	case "TRIM", "LENGTH":
	default:
		return ""
	}

	next := p.tokens[p.index+1]
	switch next.Kind {
	case Identifier:
		if p.contextualTextWord(1, "CONTAINS") ||
			((p.contextualTextWord(1, "BEGINS") ||
				p.contextualTextWord(1, "STARTS") ||
				p.contextualTextWord(1, "ENDS")) &&
				p.contextualTextWord(2, "WITH")) {
			return ""
		}
	case Text, Integer:
	case Keyword:
		if next.Value != "TEXT" && next.Value != "TRUE" && next.Value != "FALSE" {
			return ""
		}
	default:
		return ""
	}
	return name
}

// structuredPrefixStart preserves ordinary contextual identifiers in
// reference position, including before literary infix predicates.
func (p *structuralParser) structuredPrefixStart(name string, integerSelector bool) bool {
	if !p.contextualTextWord(0, name) || p.index+1 >= len(p.tokens) {
		return false
	}
	next := p.tokens[p.index+1]
	switch next.Kind {
	case Identifier:
		return !p.contextualTextWord(1, "CONTAINS") &&
			!((p.contextualTextWord(1, "BEGINS") ||
				p.contextualTextWord(1, "STARTS") ||
				p.contextualTextWord(1, "ENDS")) &&
				p.contextualTextWord(2, "WITH"))
	case Text, LParen:
		return true
	case Integer:
		return integerSelector
	}
	return false
}

func (p *structuralParser) prefix(
	minimum int,
) *Expression {
	if p.word("OMEN") {
		start := p.take().Span.Start
		name := p.expect(Text).Value
		p.expectWord("IS")
		if !p.contextualTextWord(0, "PRESENT") {
			p.fail(ExpectedToken, "expected PRESENT after OMEN identity")
		}
		p.take()
		return &Expression{
			Kind:  OmenPresenceExpression,
			Value: name,
			Span:  p.span(start),
		}
	}

	// FRACTION construction is contextual; bare FRACTION remains a reference.
	// Parentheses delimit compound numerator or denominator expressions.
	if p.structuredPrefixStart("FRACTION", true) ||
		(p.contextualTextWord(0, "FRACTION") && p.index+3 < len(p.tokens) &&
			p.tokens[p.index+1].Kind == Minus &&
			(p.tokens[p.index+2].Kind == Integer || p.tokens[p.index+2].Kind == Identifier) &&
			p.contextualTextWord(3, "OVER")) {
		start := p.take().Span.Start
		left := p.expression(7)
		if !p.contextualTextWord(0, "OVER") {
			p.fail(ExpectedToken, "expected OVER in fractional construction")
		}
		p.take()
		right := p.expression(7)
		return &Expression{
			Kind:  FractionExpression,
			Left:  left,
			Right: right,
			Span:  p.span(start),
		}
	}

	// INSCRIBE produces an explicit serialized representation.
	if p.structuredPrefixStart("INSCRIBE", true) ||
		(p.contextualTextWord(0, "INSCRIBE") &&
			(p.contextualTextWord(1, "TRUE") || p.contextualTextWord(1, "FALSE") || p.contextualTextWord(1, "TEXT"))) {
		start := p.take().Span.Start
		right := p.expression(7)
		p.expectWord("AS")
		if !p.contextualTextWord(0, "JSON") {
			p.fail(ExpectedToken, "expected JSON representation")
		}
		p.take()
		return &Expression{
			Kind:  JSONInscriptionExpression,
			Right: right,
			Span:  p.span(start),
		}
	}

	// Collection operators are contextual and bind as tightly as EXTRACT.
	// Compound operands require parentheses, as with other structured prefixes.
	if p.structuredPrefixStart("COUNT", false) || p.structuredPrefixStart("KEYS", false) {
		op := p.take()
		kind := CollectionCountExpression
		if strings.EqualFold(op.Value, "KEYS") {
			kind = CollectionKeysExpression
		}
		right := p.expression(7)
		return &Expression{Kind: kind, Right: right, Span: p.span(op.Span.Start)}
	}
	if p.structuredPrefixStart("MERGE", false) {
		start := p.take().Span.Start
		left := p.expression(7)
		p.expectWord("WITH")
		right := p.expression(7)
		return &Expression{Kind: CollectionMergeExpression, Left: left, Right: right, Span: p.span(start)}
	}

	// EXTRACT selects a constituent without modifying its source.
	if p.structuredPrefixStart("EXTRACT", true) {
		start := p.take().Span.Start
		selector := p.expression(7)
		if !p.contextualTextWord(0, "FROM") {
			p.fail(ExpectedToken, "expected FROM after selector")
		}
		p.take()
		source := p.expression(7)
		p.expectWord("TO")
		p.expectWord("YIELD")
		kind := p.valueType()
		return &Expression{
			Kind:  StructuredExtractionExpression,
			Value: kind,
			Left:  selector,
			Right: source,
			Span:  p.span(start),
		}
	}

	// MANIFEST takes an explicitly delimited source expression and
	// a declared result domain. Preserve ordinary identifier references.
	if p.structuredPrefixStart("MANIFEST", false) ||
		p.structuredPrefixStart("INTERPRET", false) {
		start := p.take().Span.Start
		right := p.expression(7)
		p.expectWord("AS")
		if !p.contextualTextWord(0, "JSON") {
			p.fail(ExpectedToken, "expected JSON representation")
		}
		p.take()
		p.expectWord("TO")
		p.expectWord("YIELD")
		kind := p.valueType()
		return &Expression{
			Kind:  JSONInterpretationExpression,
			Value: kind,
			Right: right,
			Span:  p.span(start),
		}
	}

	if p.contextualTextWord(0, "REFINE") &&
		p.contextualTextWord(1, "JSON") &&
		p.contextualTextWord(2, "FROM") {
		start := p.take().Span.Start
		p.take()
		p.take()
		p.skipLines()
		right := p.expression(7)
		return &Expression{
			Kind:  JSONRefinementExpression,
			Right: right,
			Span:  Span{Start: start, End: right.Span.End},
		}
	}

	// Literary prefixes bind as tightly as arithmetic negation.
	// A following operand on the same line distinguishes the
	// contextual operator from an ordinary identifier reference.
	if name := p.literaryTextPrefix(); name != "" {
		start := p.take().Span.Start
		right := p.expression(7)
		return &Expression{
			Kind:     TextOperationExpression,
			Operator: name,
			Right:    right,
			Span:     Span{Start: start, End: right.Span.End},
		}
	}

	switch {
	case p.word("NOT"):
		if minimum > 3 {
			p.fail(
				InvalidExpression,
				"NOT requires grouping in this expression",
			)
		}

		start := p.take().Span.Start
		p.skipLines()

		right := p.expression(3)

		return &Expression{
			Kind:     UnaryExpression,
			Operator: OpNot,
			Right:    right,
			Span: Span{
				Start: start,
				End:   right.Span.End,
			},
		}

	case p.at(Minus):
		start := p.take().Span.Start
		p.skipLines()

		right := p.expression(7)

		return &Expression{
			Kind:     UnaryExpression,
			Operator: OpNegate,
			Right:    right,
			Span: Span{
				Start: start,
				End:   right.Span.End,
			},
		}

	default:
		return p.primary()
	}
}

func (p *structuralParser) primary() *Expression {
	if p.at(Identifier) && p.index+1 < len(p.tokens) && p.tokens[p.index+1].Kind == LParen {
		name := strings.ToUpper(p.current().Value)
		switch name {
		case "EXALT":
			name = "UPPER"
		case "HUMBLE":
			name = "LOWER"
		}
		if TextOperationArity(name) == 1 {
			start := p.take().Span.Start
			p.expect(LParen)
			p.groups++
			operand := p.expression(1)
			p.skipLines()
			end := p.expect(RParen).Span.End
			p.groups--
			return &Expression{Kind: TextOperationExpression, Operator: name, Right: operand, Span: Span{Start: start, End: end}}
		}
	}
	if p.word("INTEGER") {
		start := p.take().Span.Start
		p.expect(LParen)
		p.groups++
		operand := p.expression(1)
		p.skipLines()
		end := p.expect(RParen).Span.End
		p.groups--
		return &Expression{
			Kind:  ExactIntegerExpression,
			Right: operand,
			Span:  Span{Start: start, End: end},
		}
	}
	if p.word("TEXT") {
		start := p.take().Span.Start

		p.expect(LParen)
		p.groups++

		operand := p.expression(1)

		p.skipLines()
		end := p.expect(RParen).Span.End

		p.groups--

		return &Expression{
			Kind:  TextRealizationExpression,
			Right: operand,
			Span: Span{
				Start: start,
				End:   end,
			},
		}
	}

	if p.at(Identifier) &&
		strings.EqualFold(p.current().Value, "OBSERVE") &&
		p.index+1 < len(p.tokens) &&
		p.tokens[p.index+1].Kind == Text {

		start := p.take().Span.Start
		metric := p.expect(Text)

		return &Expression{
			Kind:  ObservationExpression,
			Value: metric.Value,
			Span:  p.span(start),
		}
	}

	token := p.current()

	switch token.Kind {
	case Integer:
		p.take()
		return &Expression{
			Kind:  IntegerExpression,
			Value: token.Value,
			Span:  token.Span,
		}

	case Text:
		p.take()
		return &Expression{
			Kind:  TextExpression,
			Value: token.Value,
			Span:  token.Span,
		}

	case Identifier:
		p.take()
		return &Expression{
			Kind:  ReferenceExpression,
			Value: token.Value,
			Span:  token.Span,
		}

	case LParen:
		p.take()
		p.groups++

		result := p.expression(1)

		p.skipLines()
		end := p.expect(RParen).Span.End

		p.groups--

		result.Span = Span{
			Start: token.Span.Start,
			End:   end,
		}

		return result

	case Keyword:
		if p.word("TRUE") || p.word("FALSE") {
			p.take()
			return &Expression{
				Kind:  BooleanExpression,
				Value: token.Value,
				Span:  token.Span,
			}
		}
	}

	p.fail(InvalidExpression, "expected expression operand")
	return nil
}
