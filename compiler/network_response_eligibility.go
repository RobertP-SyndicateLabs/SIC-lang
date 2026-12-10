package compiler

import (
	"net/http"
	"strings"
)

// qualifyResponseAssignment distinguishes explicit
// response establishment from ordinary SIGIL assignment.
//
// Eligibility is conservative: protected initializers
// cannot establish an eligible response value.
func qualifyResponseAssignment(
	name string,
	entry sigilEntry,
	tainted bool,
) sigilEntry {
	entry.responseEligible =
		isAltarResponseControl(name) && !tainted

	return entry
}

// validateAltarResponseControls validates the complete
// request-local control set before any successful
// external response is published.
//
// It deliberately inspects retained representations
// without rendering protected or unqualified values.
func validateAltarResponseControls(
	sigils sigilTable,
) bool {
	valid := true
	headers := make(map[string]bool)

	rangeSigilRepresentations(
		sigils,
		func(name string, entry sigilEntry) {
			if !isAltarResponseControl(name) {
				return
			}

			if !entry.responseEligible {
				valid = false
				return
			}

			if !strings.HasPrefix(
				name, sicResponseHeaderPrefix,
			) {
				return
			}

			header := strings.TrimSpace(
				strings.ReplaceAll(
					strings.TrimPrefix(
						name, sicResponseHeaderPrefix,
					),
					"_", "-",
				),
			)

			if header == "" ||
				isDisallowedResponseHeader(header) {
				return
			}

			// Header identity is case insensitive.
			// Reject ambiguous normalized identities
			// rather than rely on map traversal order.
			identity := strings.ToLower(header)

			if headers[identity] {
				valid = false
				return
			}

			headers[identity] = true
		},
	)

	return valid
}

// rejectUnqualifiedAltarResponse establishes an opaque
// failure before manuscript-controlled response delivery.
func rejectUnqualifiedAltarResponse(
	w http.ResponseWriter,
	sigils sigilTable,
) bool {
	if validateAltarResponseControls(sigils) {
		return false
	}

	http.Error(
		w,
		"internal error",
		http.StatusInternalServerError,
	)

	return true
}
