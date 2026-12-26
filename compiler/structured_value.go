package compiler

import (
	"errors"
	"sort"
	"strconv"
	"unicode/utf8"
)

// Initial immutable structured domain foundation. No manuscript access
// is enabled until typed construction and explicit publication are wired.
const (
	structuredMaxDepth = 64
	structuredMaxNodes = 65536
	structuredMaxBytes = 4 * 1024 * 1024
)

var errStructuredLimit = errors.New("structured value resource ceiling exceeded")
var errStructuredDomain = errors.New("unsupported structured value domain")

type structuredField struct {
	name  string
	value sicValue
}

// The pointer keeps sicValue comparable for existing binding snapshots.
// Members are owned by construction; no mutable slice escapes.
type structuredValue struct {
	fields []structuredField
	items  []sicValue
	depth  int
	nodes  int
	bytes  int
}

func valueFromVoid() sicValue {
	return sicValue{kind: valueVoid}
}

func structuredMeasure(value sicValue) (depth, nodes, bytes int, err error) {
	switch value.kind {
	case valueVoid, valueBoolean:
		return 1, 1, 0, nil
	case valueInteger:
		if value.i.large == nil {
			var digits [20]byte // sign and all decimal digits of a signed int64
			return 1, 1, len(strconv.AppendInt(digits[:0], value.i.small, 10)), nil
		}
		return 1, 1, len(value.i.String()), nil
	case valueText:
		if !utf8.ValidString(value.s) {
			return 0, 0, 0, errStructuredDomain
		}
		return 1, 1, len(value.s), nil
	case valueCodex, valueLitany:
		if value.structured != nil {
			s := value.structured
			return s.depth, s.nodes, s.bytes, nil
		}
	}
	return 0, 0, 0, errStructuredDomain
}

func (s *structuredValue) include(value sicValue, keyBytes int) error {
	depth, nodes, bytes, err := structuredMeasure(value)
	if err != nil {
		return err
	}
	if depth >= structuredMaxDepth || nodes > structuredMaxNodes-s.nodes ||
		keyBytes > structuredMaxBytes-s.bytes ||
		bytes > structuredMaxBytes-s.bytes-keyBytes {
		return errStructuredLimit
	}
	s.depth = max(s.depth, depth+1)
	s.nodes += nodes
	s.bytes += bytes + keyBytes
	return nil
}

func valueFromCodex(fields []structuredField) (sicValue, error) {
	if len(fields) >= structuredMaxNodes {
		return sicValue{}, errStructuredLimit
	}
	return takeStructuredCodex(append([]structuredField(nil), fields...))
}

// takeStructuredCodex consumes an exclusively owned slice. The decoder
// has never published or retained another alias for the slice it builds.
func takeStructuredCodex(owned []structuredField) (sicValue, error) {
	if len(owned) >= structuredMaxNodes {
		return sicValue{}, errStructuredLimit
	}
	s := &structuredValue{depth: 1, nodes: 1}
	sort.Slice(owned, func(i, j int) bool { return owned[i].name < owned[j].name })
	for i, field := range owned {
		if !utf8.ValidString(field.name) || (i > 0 && owned[i-1].name == field.name) {
			return sicValue{}, errStructuredDomain
		}
		if err := s.include(field.value, len(field.name)); err != nil {
			return sicValue{}, err
		}
	}
	s.fields = owned
	return sicValue{kind: valueCodex, structured: s}, nil
}

func valueFromLitany(items []sicValue) (sicValue, error) {
	if len(items) >= structuredMaxNodes {
		return sicValue{}, errStructuredLimit
	}
	return takeStructuredLitany(append([]sicValue(nil), items...))
}

// takeStructuredLitany consumes an exclusively owned slice.
func takeStructuredLitany(items []sicValue) (sicValue, error) {
	if len(items) >= structuredMaxNodes {
		return sicValue{}, errStructuredLimit
	}
	s := &structuredValue{depth: 1, nodes: 1}
	for _, item := range items {
		if err := s.include(item, 0); err != nil {
			return sicValue{}, err
		}
	}
	s.items = items
	return sicValue{kind: valueLitany, structured: s}, nil
}

func (v sicValue) codexField(name string) (sicValue, bool) {
	if v.kind != valueCodex || v.structured == nil {
		return sicValue{}, false
	}
	fields := v.structured.fields
	i := sort.Search(len(fields), func(i int) bool { return fields[i].name >= name })
	if i == len(fields) || fields[i].name != name {
		return sicValue{}, false
	}
	return fields[i].value, true
}

func (v sicValue) litanyItem(index int) (sicValue, bool) {
	if v.kind != valueLitany || v.structured == nil || index < 0 || index >= len(v.structured.items) {
		return sicValue{}, false
	}
	return v.structured.items[index], true
}

func identicalStructured(a, b sicValue) bool {
	if a.kind != b.kind || a.structured == nil || b.structured == nil {
		return false
	}
	x, y := a.structured, b.structured
	if len(x.fields) != len(y.fields) || len(x.items) != len(y.items) {
		return false
	}
	for i, field := range x.fields {
		if field.name != y.fields[i].name || !field.value.identical(y.fields[i].value) {
			return false
		}
	}
	for i, item := range x.items {
		if !item.identical(y.items[i]) {
			return false
		}
	}
	return true
}
