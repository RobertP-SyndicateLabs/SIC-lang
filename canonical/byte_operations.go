package canonical

import "strings"

// ByteOperation describes the isolated SYS.1 contextual function signature.
// All widths are explicit. The operation is not a new reserved word.
type ByteOperation struct {
	First, Second, Result string
	Width                 int
	Signed, Little, Pack  bool
}

func ByteOperationSpec(name string) (ByteOperation, bool) {
	switch name {
	case "OCTETS":
		return ByteOperation{First: "TEXT", Result: "BYTES"}, true
	case "HEXTEXT":
		return ByteOperation{First: "BYTES", Result: "TEXT"}, true
	case "BYTECOUNT":
		return ByteOperation{First: "BYTES", Result: "INTEGER"}, true
	case "TAKEBYTES", "DROPBYTES":
		return ByteOperation{First: "BYTES", Second: "INTEGER", Result: "BYTES"}, true
	case "JOINBYTES":
		return ByteOperation{First: "BYTES", Second: "BYTES", Result: "BYTES"}, true
	case "BYTEEQUAL":
		return ByteOperation{First: "BYTES", Second: "BYTES", Result: "BOOLEAN"}, true
	}
	spec := ByteOperation{}
	switch {
	case strings.HasPrefix(name, "PACK"):
		spec.Pack = true
		name = name[4:]
		spec.First = "INTEGER"
		spec.Result = "BYTES"
	case strings.HasPrefix(name, "UNPACK"):
		name = name[6:]
		spec.First = "BYTES"
		spec.Result = "INTEGER"
	default:
		return ByteOperation{}, false
	}
	if len(name) < 2 {
		return ByteOperation{}, false
	}
	switch name[0] {
	case 'I':
		spec.Signed = true
	case 'U':
	default:
		return ByteOperation{}, false
	}
	switch name[1:] {
	case "8":
		spec.Width = 1
	case "16BE", "16LE":
		spec.Width = 2
	case "32BE", "32LE":
		spec.Width = 4
	case "64BE", "64LE":
		spec.Width = 8
	default:
		return ByteOperation{}, false
	}
	spec.Little = strings.HasSuffix(name, "LE")
	return spec, true
}
