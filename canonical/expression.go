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
func (p *structuralParser) expression(minimum int) *Expression {
	return p.expressionFollowedBy(minimum, followNone)
}

// expressionFollowing carries only the contextual delimiter for the
// operand being parsed. Grouped expressions start a new delimiter scope.
type expressionFollowing uint8

const (
	followNone expressionFollowing = iota
	followOver
	followFrom
	followDuration
)

func (p *structuralParser) expressionFollowedBy(
	minimum int,
	following expressionFollowing,
) *Expression {
	p.enter()
	defer p.leave()

	if p.groups > 0 {
		p.skipLines()
	}

	left := p.prefix(minimum, following)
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

		right := p.expressionFollowedBy(op.precedence+1, following)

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

// followingMatches identifies a delimiter at the current expression's
// boundary, not a new globally reserved word. AWAIT's established
// parser treats temporal units by their token values.
func (p *structuralParser) followingMatches(index int, following expressionFollowing) bool {
	if index >= len(p.tokens) {
		return false
	}
	token := p.tokens[index]
	switch following {
	case followOver:
		return p.contextualTextWord(index-p.index, "OVER")
	case followFrom:
		return p.contextualTextWord(index-p.index, "FROM")
	case followDuration:
		return isTemporalUnit(strings.ToUpper(token.Value))
	default:
		return false
	}
}

func (p *structuralParser) groupNext(index int) int {
	if p.groups > 0 {
		for index < len(p.tokens) && p.tokens[index].Kind == Newline {
			index++
		}
	}
	return index
}

// A second delimiter must leave a possible right operand. This distinguishes
// COUNT over OVER 2 from a bare count in FRACTION count OVER over, and the
// corresponding EXTRACT shapes. CHECK retains responsibility for operand types.
func (p *structuralParser) operandCanStart(index int) bool {
	index = p.groupNext(index)
	if index >= len(p.tokens) {
		return false
	}
	token := p.tokens[index]
	switch token.Kind {
	case Identifier, Integer, Text, LParen, Minus:
		return true
	case Keyword:
		switch token.Value {
		case "INTEGER", "TEXT", "TRUE", "FALSE", "OMEN":
			return true
		}
	}
	return false
}

// Keep a collection word as an ordinary reference when the next word is
// the enclosing contextual delimiter, unless the established collection
// syntax has a separate delimiter or clear continuation after its operand.
// This is bounded lookahead, never speculative evaluation or CHECK fallback.
func (p *structuralParser) collectionPrefixStart(name string, following expressionFollowing) bool {
	if !p.structuredPrefixStart(name, false) {
		return false
	}
	if !p.followingMatches(p.index+1, following) {
		return true
	}
	next := p.groupNext(p.index + 2)
	if name == "MERGE" {
		// WITH separates MERGE's two operands even when the left name
		// happens to spell the outer delimiter.
		return next < len(p.tokens) && p.tokens[next].Kind == Keyword && p.tokens[next].Value == "WITH"
	}
	if following == followDuration {
		if p.followingMatches(next, following) {
			return true
		}
		// A binary continuation of the AWAIT duration still requires a
		// unit at its end. Retain the existing prefixed left operand.
		if next < len(p.tokens) {
			look := *p
			look.index = next
			return look.binaryOperator().width != 0
		}
		return false
	}
	return p.followingMatches(next, following) && p.operandCanStart(next+1)
}

// grammar9 experimental literary operators use structural lookahead only.
func (p *structuralParser) grammar9Delimited(name, delimiter string) bool {
	if !p.contextualTextWord(0, name) || p.index+2 >= len(p.tokens) {
		return false
	}
	n := p.index + 1
	switch p.tokens[n].Kind {
	case Identifier, Integer, Text:
		n++
	case LParen:
		depth := 0
		for ; n < len(p.tokens); n++ {
			if p.tokens[n].Kind == LParen {
				depth++
			}
			if depth == 1 && p.tokens[n].Kind == Comma {
				return false
			}
			if p.tokens[n].Kind == RParen {
				depth--
				if depth == 0 {
					n++
					break
				}
			}
		}
	default:
		return false
	}
	return n < len(p.tokens) && (p.tokens[n].Kind == Identifier || p.tokens[n].Kind == Keyword) && strings.EqualFold(p.tokens[n].Value, delimiter)
}
func (p *structuralParser) grammar9Word(name string) {
	if !p.contextualTextWord(0, name) {
		p.fail(ExpectedToken, "expected "+name)
	}
	p.take()
}

// sacred9Width consumes a fully specified technical representation.
func (p *structuralParser) sacred9Width(op string) string {
	sign := "U"
	if p.contextualTextWord(0, "SIGNED") {
		sign = "I"
		p.take()
	} else {
		p.grammar9Word("UNSIGNED")
	}
	width := p.expect(Integer).Value
	p.grammar9Word("BIT")
	endian := ""
	switch width {
	case "8":
	case "16", "32", "64":
		if p.contextualTextWord(0, "BIG") {
			endian = "BE"
			p.take()
		} else {
			endian = "LE"
			p.grammar9Word("LITTLE")
		}
		p.grammar9Word("ENDIAN")
	default:
		p.fail(InvalidExpression, "expected width 8, 16, 32 or 64")
	}
	return op + sign + width + endian
}

// grammar9SliceAtomEnd matches the bounded primary shape used by DRAW/SHED
// lookahead. A parenthesized operand may contain any expression.
func (p *structuralParser) grammar9SliceAtomEnd(n int) (int, bool) {
	if n >= len(p.tokens) {
		return n, false
	}
	switch p.tokens[n].Kind {
	case Integer, Text, Identifier:
		// Preserve primary's unary text calls and OBSERVE metric form.
		name := strings.ToUpper(p.tokens[n].Value)
		if n+1 < len(p.tokens) && p.tokens[n+1].Kind == LParen {
			switch name {
			case "EXALT", "HUMBLE":
				return p.grammar9SliceAtomEnd(n + 1)
			}
			if TextOperationArity(name) == 1 {
				return p.grammar9SliceAtomEnd(n + 1)
			}
		}
		if name == "OBSERVE" && n+1 < len(p.tokens) && p.tokens[n+1].Kind == Text {
			return n + 2, true
		}
		return n + 1, true
	case Keyword:
		switch p.tokens[n].Value {
		case "TEXT", "INTEGER":
			if n+1 < len(p.tokens) && p.tokens[n+1].Kind == LParen {
				return p.grammar9SliceAtomEnd(n + 1)
			}
		case "TRUE", "FALSE":
			return n + 1, true
		}
	case LParen:
		depth := 0
		for ; n < len(p.tokens); n++ {
			switch p.tokens[n].Kind {
			case LParen:
				depth++
			case RParen:
				depth--
				if depth == 0 {
					return n + 1, true
				}
			}
		}
	}
	return n, false
}

func (p *structuralParser) grammar9Literary(following expressionFollowing) *Expression {
	for _, pair := range [][3]string{{"ENSHRINE", "WITH", "FIELD"}, {"AUGMENT", "WITH", "APPEND"}, {"SUNDER", "AT", "SPLIT"}, {"CONJOIN", "WITH", "JOINBYTES"}} {
		if !p.grammar9Delimited(pair[0], pair[1]) {
			continue
		}
		start := p.take().Span.Start
		first := p.primary()
		p.grammar9Word(pair[1])
		second := p.expressionFollowedBy(7, following)
		kind := NativeDataExpression
		if pair[0] == "CONJOIN" {
			kind = ByteOperationExpression
		}
		return &Expression{Kind: kind, Operator: pair[2], Left: first, Right: second, Span: p.span(start)}
	}
	if p.contextualTextWord(0, "COUNT") && p.contextualTextWord(1, "OCTETS") && p.contextualTextWord(2, "IN") {
		start := p.take().Span.Start
		p.take()
		p.take()
		right := p.expressionFollowedBy(7, following)
		return &Expression{Kind: ByteOperationExpression, Operator: "BYTECOUNT", Right: right, Span: p.span(start)}
	}
	for _, pair := range [][2]string{{"DRAW", "TAKEBYTES"}, {"SHED", "DROPBYTES"}} {
		// Source-first grammar matches the inherited operation evaluation order.
		if !p.contextualTextWord(0, pair[0]) || !p.contextualTextWord(1, "FROM") {
			continue
		}
		if following == followFrom {
			// A bare DRAW/SHED selector followed by EXTRACT's delimiter stays ordinary.
			// Claim only the complete source FIRST count OCTETS structure;
			// a record expression such as MERGE first WITH second is not a slice.
			n, ok := p.grammar9SliceAtomEnd(p.index + 2)
			if !ok || !p.contextualTextWord(n-p.index, "FIRST") ||
				p.contextualTextWord(n+1-p.index, "FROM") ||
				p.contextualTextWord(n+1-p.index, "OVER") {
				continue
			}
			n, ok = p.grammar9SliceAtomEnd(n + 1)
			if !ok || !p.contextualTextWord(n-p.index, "OCTETS") {
				continue
			}
		}
		start := p.take().Span.Start
		p.take()
		source := p.primary()
		p.grammar9Word("FIRST")
		count := p.primary()
		p.grammar9Word("OCTETS")
		return &Expression{Kind: ByteOperationExpression, Operator: pair[1], Left: source, Right: count, Span: p.span(start)}
	}
	if p.contextualTextWord(0, "MATCH") && p.contextualTextWord(1, "OCTETS") {
		start := p.take().Span.Start
		p.take()
		first := p.primary()
		p.grammar9Word("WITH")
		second := p.expressionFollowedBy(7, following)
		return &Expression{Kind: ByteOperationExpression, Operator: "BYTEEQUAL", Left: first, Right: second, Span: p.span(start)}
	}
	return nil
}

func (p *structuralParser) prefix(
	minimum int,
	following expressionFollowing,
) *Expression {
	if trial := p.grammar9Literary(following); trial != nil {
		return trial
	}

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
		left := p.expressionFollowedBy(7, followOver)
		if !p.contextualTextWord(0, "OVER") {
			p.fail(ExpectedToken, "expected OVER in fractional construction")
		}
		p.take()
		right := p.expressionFollowedBy(7, following)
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
		if p.contextualTextWord(0, "HEX") {
			p.take()
			return &Expression{Kind: ByteOperationExpression, Operator: "HEXTEXT", Right: right, Span: p.span(start)}
		}
		if p.contextualTextWord(0, "SIGNED") || p.contextualTextWord(0, "UNSIGNED") {
			op := p.sacred9Width("PACK")
			return &Expression{Kind: ByteOperationExpression, Operator: op, Right: right, Span: p.span(start)}
		}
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
	if p.collectionPrefixStart("COUNT", following) || p.collectionPrefixStart("KEYS", following) {
		op := p.take()
		kind := CollectionCountExpression
		if strings.EqualFold(op.Value, "KEYS") {
			kind = CollectionKeysExpression
		}
		right := p.expressionFollowedBy(7, following)
		return &Expression{Kind: kind, Right: right, Span: p.span(op.Span.Start)}
	}
	if p.collectionPrefixStart("MERGE", following) {
		start := p.take().Span.Start
		left := p.expression(7)
		p.expectWord("WITH")
		right := p.expressionFollowedBy(7, following)
		return &Expression{Kind: CollectionMergeExpression, Left: left, Right: right, Span: p.span(start)}
	}

	// EXTRACT selects a constituent without modifying its source.
	if p.structuredPrefixStart("EXTRACT", true) {
		start := p.take().Span.Start
		selector := p.expressionFollowedBy(7, followFrom)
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
		manifest := p.contextualTextWord(0, "MANIFEST")
		start := p.take().Span.Start
		right := p.expression(7)
		p.expectWord("AS")
		if manifest && p.contextualTextWord(0, "HEX") {
			p.take()
			p.expectWord("TO")
			p.expectWord("YIELD")
			p.grammar9Word("BYTES")
			return &Expression{Kind: ByteOperationExpression, Operator: "OCTETS", Right: right, Span: p.span(start)}
		}
		if manifest && (p.contextualTextWord(0, "SIGNED") || p.contextualTextWord(0, "UNSIGNED")) {
			op := p.sacred9Width("UNPACK")
			p.expectWord("TO")
			p.expectWord("YIELD")
			p.grammar9Word("INTEGER")
			return &Expression{Kind: ByteOperationExpression, Operator: op, Right: right, Span: p.span(start)}
		}
		if manifest && p.contextualTextWord(0, "DECIMAL") {
			p.take()
			p.expectWord("TO")
			p.expectWord("YIELD")
			p.grammar9Word("FRACTION")
			return &Expression{Kind: NativeDataExpression, Operator: "DECIMAL", Right: right, Span: p.span(start)}
		}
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
		right := p.expressionFollowedBy(7, following)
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
		right := p.expressionFollowedBy(7, following)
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

		right := p.expressionFollowedBy(3, following)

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

		right := p.expressionFollowedBy(7, following)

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
