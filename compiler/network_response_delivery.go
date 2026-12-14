package compiler

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// altarPreparedResponse contains the complete selected
// response before any transport commitment.
//
// Request computation retains ownership until preparation
// completes. No manuscript executes during commitment.
type altarPreparedResponse struct {
	status  int
	headers http.Header
	body    string
}

func validAltarHeaderName(name string) bool {
	if name == "" {
		return false
	}

	for i := 0; i < len(name); i++ {
		c := name[i]

		if (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			strings.ContainsRune(
				"!#$%&'*+-.^_`|~", rune(c),
			) {
			continue
		}

		return false
	}

	return true
}

func validAltarHeaderValue(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]

		if c == '\t' {
			continue
		}

		if c < 32 || c == 127 {
			return false
		}
	}

	return true
}

// Host-owned transport framing is not ordinary
// manuscript response metadata.
func altarTransportManagedHeader(name string) bool {
	switch strings.ToLower(name) {
	case "connection",
		"content-length",
		"transfer-encoding",
		"trailer",
		"upgrade",
		"keep-alive",
		"proxy-connection",
		"te":
		return true
	}

	return false
}

func prepareAltarResponse(
	body string,
	sigils sigilTable,
) (altarPreparedResponse, error) {
	if !validateAltarResponseControls(sigils) {
		return altarPreparedResponse{},
			fmt.Errorf("unqualified ALTAR response")
	}

	response := altarPreparedResponse{
		status:  getResponseStatus(sigils),
		headers: make(http.Header),
		body:    body,
	}

	// Informational responses are not final
	// computational response commitments.
	if response.status < 200 ||
		response.status > 599 {
		return altarPreparedResponse{},
			fmt.Errorf("invalid final ALTAR status")
	}

	valid := true

	rangeSigilRepresentations(
		sigils,
		func(name string, entry sigilEntry) {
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

			// Preserve the historical exclusion
			// policy and extend host framing control.
			if isDisallowedResponseHeader(header) ||
				altarTransportManagedHeader(header) {
				return
			}

			if !validAltarHeaderName(header) {
				valid = false
				return
			}

			// Content-Type has one dedicated control.
			if strings.EqualFold(
				header, "Content-Type",
			) {
				return
			}

			value := entry.text()

			if !validAltarHeaderValue(value) {
				valid = false
				return
			}

			response.headers.Set(
				header, cleanHeaderValue(value),
			)
		},
	)

	if !valid {
		return altarPreparedResponse{},
			fmt.Errorf("invalid ALTAR header")
	}

	response.headers.Set(
		"Content-Type",
		chooseContentType(
			"text/plain; charset=utf-8",
			body,
			sigils,
		),
	)

	switch response.status {
	case http.StatusNoContent,
		http.StatusResetContent,
		http.StatusNotModified:
		response.body = ""
	}

	return response, nil
}

// commitAltarResponse does not perform further
// computational selection or response authorization.
func commitAltarResponse(
	w http.ResponseWriter,
	response altarPreparedResponse,
) error {
	for name, values := range response.headers {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}

	w.WriteHeader(response.status)

	if response.body == "" {
		return nil
	}

	_, err := w.Write(
		[]byte(response.body + "\n"),
	)

	return err
}

// deliverGovernedAltarResponse is the final shared
// response-delivery boundary for routed computation.
func deliverGovernedAltarResponse(
	w http.ResponseWriter,
	request *http.Request,
	lifetime executionLifetime,
	body string,
	sigils sigilTable,
	observations ...*observationMetadata,
) {
	if altarLifetimeTerminated(
		w, request, lifetime, nil,
	) {
		return
	}

	response, err := prepareAltarResponse(
		body, sigils,
	)

	if altarLifetimeTerminated(
		w, request, lifetime, nil,
	) {
		return
	}

	if err != nil {
		http.Error(
			w,
			"internal error",
			http.StatusInternalServerError,
		)
		return
	}

	for _, metadata := range observations {
		if metadata.freshnessAt(time.Now()) != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	// Once committed, a transport error must not
	// initiate a second HTTP response.
	_ = commitAltarResponse(w, response)
}
