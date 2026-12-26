package canonical

// GuardNameView exposes only the names to check for a prepared guard.
type GuardNameView struct{ plan *guardPlan }

func (v GuardNameView) Len() int {
	if v.plan == nil {
		return 0
	}
	return len(v.plan.names)
}
func (v GuardNameView) At(i int) string { return v.plan.names[i] }

// GuardNames returns syntax metadata, not a proof about live bindings.
func (e *Expression) GuardNames() (GuardNameView, bool) {
	return GuardNameView{e.comparisonPlan}, e.comparisonPlan != nil
}

type guardPlan struct{ names []string }

func prepareGuardPlan(x *Expression) {
	op := x.Operator
	if x.Left == nil || x.Left.Kind != BinaryExpression || x.Left.Operator != op ||
		x.Left.Left == nil || x.Left.Left.Kind != BinaryExpression || x.Left.Left.Operator != op ||
		!visitGuardComparison(x.Right, nil) {
		return
	}
	var names [32]string
	n := 0
	collect := func(a *Expression) {
		if a.Kind == IntegerExpression {
			return
		}
		for i := 0; i < n; i++ {
			if names[i] == a.Value {
				return
			}
		}
		names[n] = a.Value
		n++
	}
	if visitGuardPrefix(x.Left, op, 15, collect) {
		x.comparisonPlan = &guardPlan{names: append([]string(nil), names[:n]...)}
	}
}

func visitGuardPrefix(x *Expression, op string, remaining int, visit func(*Expression)) bool {
	if x == nil || x.Kind != BinaryExpression {
		return false
	}
	if x.Operator == op {
		return remaining > 0 && visitGuardPrefix(x.Left, op, remaining-1, visit) &&
			visitGuardComparison(x.Right, visit)
	}
	return visitGuardComparison(x, visit)
}

func visitGuardComparison(x *Expression, visit func(*Expression)) bool {
	if x == nil || x.Kind != BinaryExpression {
		return false
	}
	switch x.Operator {
	case OpLess, OpLessEqual, OpGreater, OpGreaterEqual, OpEqual, OpNotEqual:
		if !isGuardAtom(x.Left) || !isGuardAtom(x.Right) {
			return false
		}
		if visit != nil {
			visit(x.Left)
			visit(x.Right)
		}
		return true
	}
	return false
}

func isGuardAtom(x *Expression) bool {
	return x != nil && (x.Kind == IntegerExpression || x.Kind == ReferenceExpression)
}
