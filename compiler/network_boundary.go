package compiler

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// injectRequestSigils populates SIGILs for the current HTTP request.
// These are available inside any WORK run via ALTAR, or inline SEND BACK.
//
// Exposed SIGILs (all TEXT):
//
//	REQUEST_METHOD  -> "GET", "POST", etc.
//	REQUEST_PATH    -> "/hello"
//	REQUEST_QUERY   -> raw query string, e.g. "name=Ada&x=1"
//	REQUEST_BODY    -> request body as text (best-effort)
//
// Additionally, each query parameter key is exposed as:
//
//	Q_<UPPERCASE_KEY>  -> first value
//
// e.g. ?name=Ada  => SIGIL Q_NAME BE "Ada"
func injectRequestSigils(child sigilTable, r *http.Request) {
	if child == nil || r == nil {
		return
	}

	// Core request line info (always invisible)
	setRequestSigil(child, "REQUEST_METHOD", r.Method)

	if r.URL != nil {
		setRequestSigil(child, "REQUEST_PATH", r.URL.Path)
		setRequestSigil(child, "REQUEST_QUERY", r.URL.RawQuery)
	} else {
		setRequestSigil(child, "REQUEST_PATH", "")
		setRequestSigil(child, "REQUEST_QUERY", "")
	}

	// Query params: Q_<KEY> (invisible, bounded)
	if r.URL != nil {
		q := r.URL.Query()
		added := 0
		for key, vals := range q {
			if added >= sicMaxQueryParams {
				break
			}
			if len(vals) == 0 {
				continue
			}
			safeKey := sanitizeKeyForSigil(key)
			if safeKey == "" {
				continue
			}
			name := "Q_" + safeKey
			setRequestSigil(child, name, vals[0])
			added++
		}
	}

	// Body (invisible, bounded)
	setRequestSigil(child, "REQUEST_BODY", "")

	if r.Body != nil {
		// Read at most sicMaxRequestBodyBytes+1 so we can detect truncation
		limited := io.LimitReader(r.Body, sicMaxRequestBodyBytes+1)
		bodyBytes, err := io.ReadAll(limited)
		if err == nil {
			truncated := false
			if len(bodyBytes) > sicMaxRequestBodyBytes {
				bodyBytes = bodyBytes[:sicMaxRequestBodyBytes]
				truncated = true
			}
			bodyStr := string(bodyBytes)
			if truncated {
				// Optional: you can also set an extra invisible sigil if you want.
				// setRequestSigil(child, "REQUEST_BODY_TRUNCATED", "true")
				bodyStr += "\n"
			}
			setRequestSigil(child, "REQUEST_BODY", bodyStr)

			// Rewind body so downstream handlers can still read it
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}
	}
}

// ---------------- ALTAR Response Semantics ----------------
//
// Response contract (sigils, typically INVISIBLE):
//
//   RESPONSE_STATUS            -> HTTP status code (default 200)
//   RESPONSE_CONTENT_TYPE      -> Content-Type override (default fallback provided by runtime)
//   RESPONSE_BODY              -> Body override (wins over SEND BACK / WORK return)
//   RESPONSE_HEADER_<NAME>     -> Header set. Underscore becomes hyphen.
//                                Example: RESPONSE_HEADER_X_Request_ID -> "abc"
//
// Notes:
// - These should generally be INVISIBLE sigils so they don't accidentally leak across SUMMON.
// - Runtime internal helpers read them regardless of invisibility.

const (
	sicResponseStatusSigil      = "RESPONSE_STATUS"
	sicResponseContentTypeSigil = "RESPONSE_CONTENT_TYPE"
	sicResponseBodySigil        = "RESPONSE_BODY"
	sicResponseHeaderPrefix     = "RESPONSE_HEADER_"
)

// isAltarResponseControl identifies the historical
// response-control namespace at an ALTAR boundary.
//
// Ordinary similarly named SIGILs are not controls.
func isAltarResponseControl(name string) bool {
	switch name {
	case sicResponseStatusSigil,
		sicResponseContentTypeSigil,
		sicResponseBodySigil:
		return true
	}

	return strings.HasPrefix(
		name, sicResponseHeaderPrefix,
	)
}

// excludeInheritedResponseControls operates only on
// the independently owned request snapshot.
//
// It does not alter the parent, retained representations,
// ordinary visibility, or the shared CEA generation.
func excludeInheritedResponseControls(
	child sigilTable,
) {
	rangeSigilRepresentations(
		child,
		func(name string, _ sigilEntry) {
			if isAltarResponseControl(name) {
				deleteSigilEntry(child, name)
			}
		},
	)
}

// getInternalSigil fetches a sigil value even if it is invisible.
// (Invisibility is a user-level semantic, not a runtime internal read barrier.)
func getInternalSigil(sigils sigilTable, name string) (string, bool) {
	if sigils == nil || name == "" {
		return "", false
	}
	v, ok := lookupSigilEntry(sigils, name)
	return v, ok
}

// pickResponseBody returns RESPONSE_BODY if present, including empty or whitespace values.
func pickResponseBody(computed string, sigils sigilTable) string {
	return pickResponseBodyDeferred(func() string { return computed }, sigils)
}

func pickResponseBodyDeferred(fallbackBody func() string, sigils sigilTable) string {
	if v, ok := getInternalSigil(sigils, sicResponseBodySigil); ok {
		return v
	}
	return fallbackBody()
}

// getResponseStatus reads RESPONSE_STATUS as an int in [100..599]. Defaults to 200.
func getResponseStatus(sigils sigilTable) int {
	raw, ok := getInternalSigil(sigils, sicResponseStatusSigil)
	if !ok || strings.TrimSpace(raw) == "" {
		return http.StatusOK
	}

	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return http.StatusOK
	}
	if n < 100 || n > 599 {
		return http.StatusOK
	}
	return n
}

// chooseContentType returns RESPONSE_CONTENT_TYPE if set; otherwise fallback.
// You can optionally auto-pick JSON if body "looks like json", but this keeps it deterministic.
// chooseContentType returns a safe Content-Type.
// Priority: RESPONSE_CONTENT_TYPE sigil -> fallback -> default.
func chooseContentType(fallback string, body string, sigils sigilTable) string {
	// 1) If runtime/internal sigil sets it, prefer that (but sanitize + validate).
	if v, ok := getInternalSigil(sigils, sicResponseContentTypeSigil); ok {
		if ct := sanitizeAndValidateContentType(v); ct != "" {
			return ct
		}
		// If invalid, ignore and proceed to fallback.
	}

	// 2) Fallback
	if ct := sanitizeAndValidateContentType(fallback); ct != "" {
		return ct
	}

	// 3) Safe default
	return "text/plain; charset=utf-8"
}

func sanitizeAndValidateContentType(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	// Prevent header injection / response splitting
	raw = strings.ReplaceAll(raw, "\r", "")
	raw = strings.ReplaceAll(raw, "\n", "")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	mediaType, params, err := mime.ParseMediaType(raw)
	if err != nil {
		return ""
	}

	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType == "" {
		return ""
	}

	// If no charset provided and it's a text/* type, default to utf-8.
	// (Optional but nice to keep consistent behavior.)
	if strings.HasPrefix(mediaType, "text/") {
		if _, ok := params["charset"]; !ok {
			params["charset"] = "utf-8"
		}
	}

	// Recompose canonical form
	return mime.FormatMediaType(mediaType, params)
}

// applyResponseHeaders scans RESPONSE_HEADER_* sigils and sets them on the response.
// Header name rules:
// - "RESPONSE_HEADER_X_Foo" -> "X-Foo"
// - underscores are converted to hyphens
func applyResponseHeaders(w http.ResponseWriter, sigils sigilTable) {
	if w == nil || sigils == nil {
		return
	}

	rangeSigilEntries(sigils, func(k, v string) {
		if strings.HasPrefix(k, sicInvisibleMetaPrefix) {
			return
		}
		if !strings.HasPrefix(k, sicResponseHeaderPrefix) {
			return
		}

		name := strings.TrimPrefix(k, sicResponseHeaderPrefix)
		name = strings.ReplaceAll(name, "_", "-")
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}

		if isDisallowedResponseHeader(name) {
			// silently ignore (or you could raise an OMEN later)
			return
		}

		w.Header().Set(name, cleanHeaderValue(v))
	})
}

// newAltarRequestEnvironment acquires a coherent R4
// visible snapshot through the existing CEA mechanism.
//
// Inherited response controls do not establish response
// authority for a new request. Exclude them from the
// independently owned snapshot before request injection.
//
// Ordinary inherited computation remains unchanged.
func newAltarRequestEnvironment(
	parent sigilTable,
	request *http.Request,
) sigilTable {
	child := newVisibleSigilSnapshot(parent)
	excludeInheritedResponseControls(child)
	injectRequestSigils(child, request)
	return child
}

// writeAltarResponse preserves the established R4
// response-delivery sequence.
//
// Body selection and confidentiality decisions occur
// before this function. It does not grant authority
// to expose arbitrary protected SIGIL values.
//
// Transport write-error policy remains unchanged.
func writeAltarResponse(
	w http.ResponseWriter,
	body string,
	sigils sigilTable,
) {
	applyResponseHeaders(w, sigils)

	ct := chooseContentType(
		"text/plain; charset=utf-8",
		body,
		sigils,
	)

	w.Header().Set("Content-Type", ct)

	status := getResponseStatus(sigils)
	w.WriteHeader(status)

	if body != "" {
		_, _ = w.Write([]byte(body + "\n"))
	}
}
