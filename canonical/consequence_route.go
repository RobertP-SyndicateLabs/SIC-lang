package canonical

const (
	RouteFraction uint8 = 1 << iota
	RouteExtraction
	RouteJSON
	RouteDivisor
	RouteLogical
	allConsequenceRoutes        = RouteFraction | RouteExtraction | RouteJSON | RouteDivisor | RouteLogical
	consequenceRouteKnown uint8 = 0x80
)

// ConsequenceRoute records syntax only. Unknown children fail closed
// to the original scan for every family. Checked trees here are immutable.
func (e *Expression) ConsequenceRoute() uint8 {
	if e == nil {
		return 0
	}
	if e.consequenceRoute&consequenceRouteKnown == 0 {
		return allConsequenceRoutes
	}
	return e.consequenceRoute & allConsequenceRoutes
}

func annotateConsequenceRoute(e *Expression) {
	route := e.Left.ConsequenceRoute() | e.Right.ConsequenceRoute()
	switch e.Kind {
	case ReferenceExpression, FractionExpression, ExactIntegerExpression:
		route |= RouteFraction
	case StructuredExtractionExpression, CollectionCountExpression, CollectionKeysExpression, CollectionMergeExpression, ByteOperationExpression:
		route |= RouteExtraction
	case NativeDataExpression:
		route |= RouteExtraction
		if e.Operator == "DECIMAL" {
			route |= RouteFraction
		}
	case JSONInterpretationExpression, JSONInscriptionExpression, JSONRefinementExpression:
		route |= RouteJSON
	case BinaryExpression:
		switch e.Operator {
		case OpDivide, OpRemainder:
			route |= RouteDivisor
		case OpAnd, OpOr:
			route |= RouteLogical
		}
	}
	e.consequenceRoute = consequenceRouteKnown | route
}
