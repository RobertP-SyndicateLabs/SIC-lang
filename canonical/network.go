package canonical

import "strings"

// altarDeclaration recognizes a service declaration.
// Recognition does not activate a network service.
func (p *structuralParser) altarDeclaration() *AltarDeclaration {
	p.enter()
	defer p.leave()

	start := p.expectWord("ALTAR").Span.Start

	p.expectWord("AT")

	result := &AltarDeclaration{
		Address: p.expect(Text).Value,
	}

	p.expect(Colon)
	p.lineEnd(false)

	for p.word("ROUTE") {
		result.Routes = append(
			result.Routes,
			p.altarRoute(),
		)
	}

	if len(result.Routes) == 0 {
		p.fail(
			UnexpectedToken,
			"ALTAR requires at least one ROUTE",
		)
	}

	p.closePassage("ALTAR")
	result.Span = p.span(start)

	return result
}

func (p *structuralParser) altarRoute() AltarRoute {
	start := p.expectWord("ROUTE").Span.Start

	method := p.current()

	if method.Kind != Keyword ||
		!validCanonicalRouteMethod(method.Value) {
		p.fail(
			UnexpectedToken,
			"expected supported HTTP method",
		)
	}

	p.take()

	result := AltarRoute{
		Method: method.Value,
		Path:   p.expect(Text).Value,
	}

	p.expectWord("TO")

	switch {
	case p.word("ANSWER"):
		p.take()
		p.skipLines()
		result.Answer = p.expression(1)

	case p.word("WORK"):
		p.take()
		result.Work = p.expect(Identifier).Value

	default:
		p.fail(
			ExpectedToken,
			"expected ANSWER or WORK route destination",
		)
	}

	result.Span = p.span(start)

	p.lineEnd(false)

	return result
}

func validCanonicalRouteMethod(method string) bool {
	switch method {
	case "GET", "POST", "PUT", "DELETE":
		return true
	}

	return false
}

// Initial canonical routes use literal absolute paths.
func validCanonicalRoutePath(path string) bool {
	if !strings.HasPrefix(path, "/") {
		return false
	}

	for _, c := range path {
		switch c {
		case ' ', '\t', '\r', '\n',
			'?', '#', '{', '}', 0:
			return false
		}

		if c < 32 || c == 127 {
			return false
		}
	}

	return true
}
