package aic

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

const (
	version     = "sic-aic/1"
	commit      = "8fd59f3ab436cdb874e1015285748b79fbe56143"
	tree        = "3f97d4c173b3582fedc967265b7e5c92a42fdb68"
	sourceLabel = "manuscript"
	maxRequest  = 6 * 1024 * 1024
	maxSource   = 4*1024*1024 + 1
	maxResponse = 64 * 1024
)

//go:embed capabilities.json
var manifest []byte

type position struct {
	Offset int `json:"byte_offset"`
	Line   int `json:"line"`
	Column int `json:"column"`
}
type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}
type diagnostic struct {
	Code    string `json:"code"`
	Phase   string `json:"phase"`
	Message string `json:"message"`
	Source  string `json:"source"`
	Span    span   `json:"span"`
}
type response struct {
	Version      string      `json:"schema_version"`
	Commit       string      `json:"baseline_commit"`
	Tree         string      `json:"baseline_tree"`
	ManifestHash string      `json:"manifest_sha256"`
	Status       string      `json:"status"`
	SourceHash   string      `json:"source_sha256,omitempty"`
	Reason       string      `json:"reason,omitempty"`
	Diagnostic   *diagnostic `json:"diagnostic,omitempty"`
	Works        *int        `json:"work_count,omitempty"`
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func basic(status, reason string) response {
	return response{Version: version, Commit: commit, Tree: tree, ManifestHash: sum(manifest), Status: status, Reason: reason}
}
func validHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	for _, c := range h {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

var fields = map[string]bool{
	"schema_version": true, "operation": true, "baseline_commit": true, "baseline_tree": true,
	"manifest_sha256": true, "source_sha256": true, "source_b64": true,
}

// Exact one-object envelope. Token parsing rejects duplicates without
// silently inheriting encoding/json's default last-key-wins behavior.
func request(raw []byte) (map[string]string, string) {
	if len(raw) > maxRequest {
		return nil, "request_limit"
	}
	for _, c := range raw {
		if c > 127 {
			return nil, "non_ascii_envelope"
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	t, e := dec.Token()
	if e != nil || t != json.Delim('{') {
		return nil, "malformed_request"
	}
	out := map[string]string{}
	for dec.More() {
		key, e := dec.Token()
		k, ok := key.(string)
		if e != nil || !ok {
			return nil, "malformed_request"
		}
		if !fields[k] {
			return nil, "unknown_field"
		}
		if _, ok := out[k]; ok {
			return nil, "duplicate_field"
		}
		val, e := dec.Token()
		s, ok := val.(string)
		if e != nil || !ok {
			return nil, "non_string_field"
		}
		for _, c := range s {
			if c > 127 {
				return nil, "non_ascii_field"
			}
		}
		out[k] = s
	}
	t, e = dec.Token()
	if e != nil || t != json.Delim('}') {
		return nil, "malformed_request"
	}
	if _, e = dec.Token(); e != io.EOF {
		return nil, "trailing_data"
	}
	if len(out) != len(fields) {
		return nil, "missing_field"
	}
	return out, ""
}

func canonicalPhase(code string) string {
	// The registry is embedded with the capabilities object and is validated
	// against the exact pinned H61 registry by the reproduction script.
	var m struct {
		Diagnostics []struct {
			Code  string `json:"code"`
			Phase string `json:"phase"`
		} `json:"check_diagnostics"`
	}
	if json.Unmarshal(manifest, &m) != nil {
		return ""
	}
	for _, d := range m.Diagnostics {
		if d.Code == code {
			return d.Phase
		}
	}
	return ""
}
func pos(p canonical.Position) position {
	return position{Offset: p.Offset, Line: p.Line, Column: p.Column}
}
func validSpan(s canonical.Span, n int) bool {
	return s.Start.Offset >= 0 && s.End.Offset >= s.Start.Offset && s.End.Offset <= n &&
		s.Start.Line >= 1 && s.End.Line >= s.Start.Line && s.Start.Column >= 1 && s.End.Column >= 1 &&
		(s.Start.Line != s.End.Line || s.End.Column >= s.Start.Column)
}
func check(raw []byte) (r response, status int) {
	// Unexpected failures are not SIC refusals and do not expose stack traces
	// or internal paths. Process-level OOM/fatal faults are outside this guard.
	defer func() {
		if recover() != nil {
			r, status = basic("tool_error", "internal_fault"), 4
		}
	}()
	req, why := request(raw)
	if why != "" {
		return basic("request_error", why), 2
	}
	if req["schema_version"] != version {
		return basic("unsupported_request", "unknown_version"), 3
	}
	if req["operation"] != "check" {
		return basic("unsupported_request", "unsupported_operation"), 3
	}
	if req["baseline_commit"] != commit || req["baseline_tree"] != tree || req["manifest_sha256"] != sum(manifest) {
		return basic("request_error", "stale_capabilities"), 2
	}
	if !validHash(req["source_sha256"]) {
		return basic("request_error", "invalid_source_digest"), 2
	}
	// Avoid allocating an arbitrarily large decoded buffer. Base64 padding
	// means EncodedLen can represent up to two extra bytes; check both limits.
	encoded := req["source_b64"]
	if len(encoded) > base64.StdEncoding.EncodedLen(maxSource) {
		return basic("request_error", "source_limit"), 2
	}
	src, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.StdEncoding.EncodeToString(src) != encoded {
		return basic("request_error", "invalid_source_encoding"), 2
	}
	if len(src) > maxSource {
		return basic("request_error", "source_limit"), 2
	}
	if sum(src) != req["source_sha256"] {
		return basic("request_error", "source_digest_mismatch"), 2
	}
	m, err := canonical.Check(string(src), sourceLabel)
	if err == nil {
		if m == nil {
			return basic("tool_error", "missing_checked_manuscript"), 4
		}
		r = basic("check_passed", "")
		r.SourceHash = sum(src)
		n := len(m.Works)
		r.Works = &n
		return r, 0
	}
	var d *canonical.Diagnostic
	if !errors.As(err, &d) || d == nil || d.Source != sourceLabel || !validSpan(d.Span, len(src)) || !utf8.ValidString(d.Message) || len(d.Message) > 4096 {
		return basic("tool_error", "unrecognized_diagnostic"), 4
	}
	phase := canonicalPhase(string(d.Code))
	if phase == "" {
		return basic("tool_error", "unknown_diagnostic_identity"), 4
	}
	r = basic("check_refused", "")
	r.SourceHash = sum(src)
	r.Diagnostic = &diagnostic{Code: string(d.Code), Phase: phase, Message: d.Message, Source: sourceLabel, Span: span{Start: pos(d.Span.Start), End: pos(d.Span.End)}}
	return r, 1
}

func emit(w io.Writer, r response, status int) int {
	b, e := json.Marshal(r)
	if e != nil || len(b)+1 > maxResponse {
		b, _ = json.Marshal(basic("tool_error", "response_limit"))
		status = 4
	}
	b = append(b, '\n')
	if n, e := w.Write(b); e != nil || n != len(b) {
		return 4
	}
	return status
}

// Run performs one explicit local discovery or static CHECK operation. The caller
// owns its input, output and process time/memory boundaries.
func Run(args []string, in io.Reader, out io.Writer) int {
	if len(args) != 1 {
		return emit(out, basic("request_error", "usage"), 2)
	}
	switch args[0] {
	case "capabilities":
		if len(manifest) > maxResponse || !json.Valid(manifest) {
			return emit(out, basic("tool_error", "invalid_manifest"), 4)
		}
		n, e := out.Write(manifest)
		if e != nil || n != len(manifest) {
			return 4
		}
		return 0
	case "check":
		b, e := io.ReadAll(io.LimitReader(in, maxRequest+1))
		if e != nil {
			return emit(out, basic("tool_error", "input_read_failure"), 4)
		}
		r, status := check(b)
		return emit(out, r, status)
	default:
		return emit(out, basic("unsupported_request", "unsupported_operation"), 3)
	}
}
