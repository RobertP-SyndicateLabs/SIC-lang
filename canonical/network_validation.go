package canonical

import (
	"net"
	"strconv"
	"strings"
)

const InvalidAltar DiagnosticCode = "C1-S016"

func validCanonicalAltarAddress(address string) bool {
	if address == "" ||
		strings.TrimSpace(address) != address {
		return false
	}

	host, port, err := net.SplitHostPort(address)

	if err != nil || host == "" || port == "" {
		return false
	}

	for _, c := range port {
		if c < '0' || c > '9' {
			return false
		}
	}

	number, err := strconv.Atoi(port)

	if err != nil || number < 0 || number > 65535 {
		return false
	}

	return host == "localhost" ||
		net.ParseIP(host) != nil
}

func (v *semanticValidator) validateAltar(
	instruction Instruction,
	scope *bindingScope,
) {
	declaration := instruction.Altar

	if declaration == nil {
		v.fail(
			InvalidAltar,
			instruction.Span,
			"missing ALTAR declaration",
		)
		return
	}

	if !validCanonicalAltarAddress(
		declaration.Address,
	) {
		v.fail(
			InvalidAltar,
			declaration.Span,
			"invalid ALTAR address",
		)
	}

	if len(declaration.Routes) == 0 {
		v.fail(
			InvalidAltar,
			declaration.Span,
			"ALTAR requires at least one ROUTE",
		)
	}

	type routeIdentity struct {
		method string
		path   string
	}

	identities := make(map[routeIdentity]bool)

	for _, route := range declaration.Routes {
		if !validCanonicalRouteMethod(route.Method) ||
			!validCanonicalRoutePath(route.Path) {
			v.fail(
				InvalidAltar,
				route.Span,
				"invalid ROUTE declaration",
			)
		}

		identity := routeIdentity{
			method: route.Method,
			path:   route.Path,
		}

		if identities[identity] {
			v.fail(
				InvalidAltar,
				route.Span,
				"duplicate ROUTE identity",
			)
		}

		identities[identity] = true

		if (route.Answer != nil) ==
			(route.Work != "") {
			v.fail(
				InvalidAltar,
				route.Span,
				"ROUTE requires one destination",
			)
		}

		if route.Answer != nil {
			actual := v.expression(
				route.Answer, scope, 0,
			)

			v.requireType(
				actual, "TEXT", route.Span,
			)

			continue
		}

		target, exists := v.works[route.Work]

		if !exists {
			v.fail(
				UnknownWork,
				route.Span,
				"unknown ROUTE WORK",
			)
			continue
		}

		if route.Work == "MAIN" ||
			target.Sealed ||
			len(target.Parameters) != 0 ||
			len(target.Context) != 0 ||
			target.BroadContext || len(target.RequiredContext) != 0 ||
			target.ReturnType != "TEXT" {
			v.fail(
				InvalidAltar,
				route.Span,
				"ROUTE WORK requires an unsealed parameterless TEXT undertaking",
			)
		}
	}
}

// Service establishment belongs to the direct
// MAIN passage in this bounded integration.
func (v *semanticValidator) validateAltarPlacement(
	instructions []Instruction,
	allow bool,
) {
	count := 0
	sustained := false

	for index, instruction := range instructions {
		if instruction.Kind == SustainAltar {
			if !allow ||
				count != 1 ||
				sustained ||
				index != len(instructions)-1 {
				v.fail(
					InvalidAltar,
					instruction.Span,
					"SUSTAIN ALTAR requires an established service and final direct MAIN placement",
				)
			}

			sustained = true
		}

		if instruction.Kind == AltarBlock {
			count++

			if !allow || count > 1 {
				v.fail(
					InvalidAltar,
					instruction.Span,
					"ALTAR requires one direct MAIN declaration",
				)
			}
		}

		v.validateAltarPlacement(
			instruction.Body, false,
		)

		v.validateAltarPlacement(
			instruction.Recovery, false,
		)

		for _, branch := range instruction.Branches {
			v.validateAltarPlacement(
				branch.Body, false,
			)
		}
	}
}
