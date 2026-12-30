package compiler

// COUNT counts immediate fields/items, not transitive nodes or bytes.
func countCollection(v sicValue) (sicValue, error) {
	if v.structured == nil {
		return sicValue{}, errStructuredDomain
	}
	switch v.kind {
	case valueCodex:
		return valueFromInt64(int64(len(v.structured.fields))), nil
	case valueLitany:
		return valueFromInt64(int64(len(v.structured.items))), nil
	default:
		return sicValue{}, errStructuredDomain
	}
}

// KEYS returns a newly owned LITANY of exact TEXT keys in CODEX's
// established ordinal UTF-8 ordering. Neither input nor field data changes.
func collectionKeys(v sicValue, check func()) (sicValue, error) {
	if v.kind != valueCodex || v.structured == nil {
		return sicValue{}, errStructuredDomain
	}
	s := &structuredValue{depth: 1, nodes: 1, items: make([]sicValue, 0, len(v.structured.fields))}
	for _, field := range v.structured.fields {
		check()
		item := valueFromText(field.name)
		if err := s.include(item, 0); err != nil {
			return sicValue{}, err
		}
		s.items = append(s.items, item)
	}
	return sicValue{kind: valueLitany, structured: s}, nil
}

// MERGE returns a new immutable shallow CODEX union. Explicit right
// fields replace same-named left fields, leaving both operands unchanged.
// Each operand is already in canonical order, so neither reparse nor sort
// is needed. The final union, not the sum of overwritten values, is bounded.
func mergeCollections(left, right sicValue, check func()) (sicValue, error) {
	if left.kind != valueCodex || right.kind != valueCodex || left.structured == nil || right.structured == nil {
		return sicValue{}, errStructuredDomain
	}
	a, b := left.structured.fields, right.structured.fields
	s := &structuredValue{depth: 1, nodes: 1, fields: make([]structuredField, 0, min(len(a)+len(b), structuredMaxNodes-1))}
	for i, j := 0, 0; i < len(a) || j < len(b); {
		check()
		var f structuredField
		switch {
		case j == len(b) || i < len(a) && a[i].name < b[j].name:
			f = a[i]
			i++
		case i == len(a) || b[j].name < a[i].name:
			f = b[j]
			j++
		default:
			f = b[j]
			i++
			j++
		}
		if err := s.include(f.value, len(f.name)); err != nil {
			return sicValue{}, err
		}
		s.fields = append(s.fields, f)
	}
	return sicValue{kind: valueCodex, structured: s}, nil
}
