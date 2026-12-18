package compiler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---- ALTAR runtime ----

var (
	altarMu     sync.Mutex
	globalAltar *altarServer
	sicTimeTick uint64
)

const (
	sicMaxRequestBodyBytes = 1 << 20 // 1 MiB cap (adjust as you like)
	sicMaxQueryParams      = 64      // cap number of Q_ sigils
	sicMaxSigilKeyLen      = 64      // cap key portion of Q_<KEY>
	sicMaxSigilValLen      = 8192    // cap value stored in sigil
)

// sanitizeKeyForSigil turns an arbitrary query key into something safe for Q_.
// Keeps A-Z0-9_ only, uppercases, collapses others into '_'.
// Returns "" if nothing usable.
func sanitizeKeyForSigil(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	key = strings.ToUpper(key)

	var b strings.Builder
	b.Grow(len(key))

	lastUnderscore := false
	for _, r := range key {
		ok := (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		// map everything else to '_'
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}

	out := strings.Trim(b.String(), "_")
	if out == "" {
		return ""
	}
	if len(out) > sicMaxSigilKeyLen {
		out = out[:sicMaxSigilKeyLen]
	}
	return out
}

func clampSigilValue(v string) string {
	if len(v) > sicMaxSigilValLen {
		return v[:sicMaxSigilValLen]
	}
	return v
}

// setRequestSigil sets and marks invisible (request sigils should not leak).
func setRequestSigil(sigils sigilTable, name, value string) {
	if sigils == nil || name == "" {
		return
	}
	storeSigilBinding(sigils, name, sigilEntry{raw: clampSigilValue(value)}, true)
}

// Global entanglement state for the *current* CHAMBER.
//
// For v0 we model this as a single map that CHAMBER saves/restores,
// so nested CHAMBER blocks each see their own entanglement frame.

// ---- SIGIL ENVIRONMENT ----

// sigilTable identifies an independent storage environment.
type sigilTable = *sigilEnvironment

func getSigil(sigils sigilTable, name string) (string, bool) {
	return lookupSigilEntry(sigils, name)
}

func setSigil(sigils sigilTable, name, v string) {
	writeSigilEntry(sigils, name, v)
}

func getSigilInt(sigils sigilTable, name string) (sicInteger, error) {
	if value, ok := lookupRetainedSigilInteger(sigils, name); ok {
		return value, nil
	}
	raw, ok := lookupSigilEntry(sigils, name)
	if !ok || raw == "" {
		return integerFromInt64(0), nil
	}

	n, err := parseInteger(raw)
	if err == nil {
		return n, nil
	}

	if err == errIntegerLimit {
		return sicInteger{}, err
	}

	if isInvisibleSigil(sigils, name) {
		return sicInteger{}, fmt.Errorf(
			"SIGIL %s does not hold integer", name,
		)
	}

	return sicInteger{}, fmt.Errorf(
		"SIGIL %s does not hold integer %q", name, raw,
	)
}

func setSigilInt(sigils sigilTable, name string, v sicInteger) {
	writeSigilInteger(sigils, name, v)
}

const sicInvisibleMetaPrefix = "__SIC_META_INVISIBLE__"

// isInvisibleSigil reports whether `name` is marked invisible in this environment.
func isInvisibleSigil(sigils sigilTable, name string) bool {
	return lookupSigilInvisibility(sigils, name)
}

// markInvisibleSigil marks `name` as invisible in this environment.
func markInvisibleSigil(sigils sigilTable, name string) {
	if sigils == nil || name == "" {
		return
	}
	writeSigilEntry(sigils, sicInvisibleMetaPrefix+name, "1")
}

// unmarkInvisibleSigil removes invisibility from `name` (optional, but handy).
func unmarkInvisibleSigil(sigils sigilTable, name string) {
	if sigils == nil || name == "" {
		return
	}
	deleteSigilEntry(sigils, sicInvisibleMetaPrefix+name)
}

// setSigilInvisible sets a sigil value and marks it invisible.
func setSigilInvisible(sigils sigilTable, name, v string) {
	storeSigilBinding(sigils, name, sigilEntry{raw: v}, true)
}

// cloneVisibleSigils copies only visible sigils from src->dst.
// It also skips all internal meta keys.
func cloneVisibleSigils(dst, src sigilTable) {
	if dst == src {
		return
	}

	mergeSigilSnapshot(dst, visibleSnapshot(src))
}

// newVisibleSigilSnapshot constructs an independent
// visible-only environment using on-demand capacity discovery.
func newVisibleSigilSnapshot(src sigilTable) sigilTable {
	return visibleSnapshot(src)
}

const sicOmenSealedWork = "sealed_work"

// invocationAuthority is the credential explicitly presented at a
// single WORK invocation boundary.
//
// Authority is runtime-owned. It is never written to, read from or
// inherited through SIGIL storage, so no binding, snapshot, request
// environment or EPHEMERAL restoration can fabricate it.
//
// A SIGIL may hold a credential value, but that value confers
// authority only when an invocation explicitly presents it
// (SUMMON ... SEAL <sigil>).
type invocationAuthority struct {
	seal    string
	present bool
}

// noInvocationAuthority presents no credential.
var noInvocationAuthority = invocationAuthority{}

func presentedSeal(seal string) invocationAuthority {
	return invocationAuthority{seal: seal, present: true}
}

// sealAuthorizes reports whether the presented authority permits
// invoking w. Unsealed WORKs require no authority.
//
// Credential comparison semantics (shared by legacy and canonical):
//
//   - Comparison is exact: case-sensitive, no trimming or other
//     normalization of the presented credential.
//   - An absent or empty presented credential never authorizes.
//   - A declared seal must be well formed: non-empty and free of
//     leading or trailing whitespace. A malformed declaration fails
//     closed. (The canonical parser rejects such declarations; under
//     the previous legacy runtime they were already unreachable,
//     because its two checks disagreed on trimming.)
//   - Interior whitespace is ordinary credential content.
func sealAuthorizes(w *WorkDecl, authority invocationAuthority) bool {
	if w == nil {
		return true
	}

	return invocationSealAuthorizes(
		w.Sealed, w.SealToken, authority,
	)
}

// invocationSealAuthorizes governs invocation independently
// of manuscript grammar and declaration representation.
func invocationSealAuthorizes(
	sealed bool,
	want string,
	authority invocationAuthority,
) bool {
	if !sealed {
		return true
	}
	if want == "" || strings.TrimSpace(want) != want {
		return false
	}

	if !authority.present || authority.seal == "" {
		return false
	}

	return authority.seal == want
}

const sicRedacted = "[REDACTED]"

func redactIfTainted(val string, tainted bool) string {
	if tainted {
		return sicRedacted
	}
	return val
}

func isDisallowedResponseHeader(name string) bool {
	// Hop-by-hop headers and other problematic ones
	switch http.CanonicalHeaderKey(name) {
	case "Connection", "Proxy-Connection", "Keep-Alive",
		"Transfer-Encoding", "Te", "Trailer", "Upgrade",
		"Host", "Content-Length":
		return true
	default:
		return false
	}
}

func cleanHeaderValue(v string) string {
	// Prevent response splitting / header injection
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return v
}

// exprSingleSigilRef returns (sigilName, true) if exprTokens represent
// a *direct* sigil reference with no operators.
//
// Supported forms:
//   - SIGIL <name>         (TOK_SIGIL or TOK_SIGIL + TOK_IDENT)
//   - $<name>              (TOK_DOLLAR + TOK_IDENT)
//   - <name>               (TOK_IDENT)  // your parsePrimary treats ident as sigil lookup
func exprSingleSigilRef(exprTokens []Token) (string, bool) {
	if len(exprTokens) == 0 {
		return "", false
	}

	// Trim surrounding NEWLINEs (shouldn't be present, but be defensive)
	start := 0
	for start < len(exprTokens) && exprTokens[start].Type == TOK_NEWLINE {
		start++
	}
	end := len(exprTokens)
	for end > start && exprTokens[end-1].Type == TOK_NEWLINE {
		end--
	}
	toks := exprTokens[start:end]
	if len(toks) == 0 {
		return "", false
	}

	// SIGIL <ident>
	if len(toks) == 2 && toks[0].Type == TOK_SIGIL {
		return toks[1].Lexeme, true
	}

	// $ <ident>
	if len(toks) == 2 && toks[0].Type == TOK_DOLLAR && toks[1].Type == TOK_IDENT {
		return toks[1].Lexeme, true
	}

	// bare IDENT (your runtime interprets as sigil lookup)
	if len(toks) == 1 && toks[0].Type == TOK_IDENT {
		return toks[0].Lexeme, true
	}

	return "", false
}

func redactIfInvisible(sigils sigilTable, name, val string) string {
	if name != "" && isInvisibleSigil(sigils, name) {
		return sicRedacted
	}
	return val
}

const sicOmenTryMetaKey = "__SIC_IN_OMEN_TRY"

func inOmenTry(sigils sigilTable) bool {
	if sigils == nil {
		return false
	}
	_, ok := lookupSigilEntry(sigils, sicOmenTryMetaKey)
	return ok
}

// omenError is raised by RAISE OMEN and caught by OMEN ... FALLS_TO_RUIN.
type omenError struct {
	name string
}

func (e *omenError) Error() string {
	return "OMEN raised: " + e.name
}

// cloneSigils makes a shallow copy of the sigil table.
func cloneSigils(in sigilTable) sigilTable {
	return snapshotSigilEntries(in)
}

// ---- OMEN STORAGE (layered on sigils) ----

const omenPrefix = "__OMEN__:"

func raiseOmen(sigils sigilTable, name string) {
	setSigil(sigils, omenPrefix+name, "1")
}

func clearOmen(sigils sigilTable, name string) {
	deleteSigilEntry(sigils, omenPrefix+name)
}

func omenPresent(sigils sigilTable, name string) bool {
	v, ok := lookupSigilEntry(sigils, omenPrefix+name)
	return ok && v != "" && v != "0"
}

func clearAllOmens(sigils sigilTable) {
	rangeSigilEntries(sigils, func(k, _ string) {
		if strings.HasPrefix(k, omenPrefix) {
			deleteSigilEntry(sigils, k)
		}
	})
}

// ---- PUBLIC ENTRYPOINT ----

// RunFile: high-level entry to run a SIC Scroll.
func RunFile(path string) error {
	return runFileWithObservation(path, false)
}

// RunObservedFile explicitly authorizes the bounded
// platform observation provider for canonical execution.
func RunObservedFile(path string) error {
	return runFileWithObservation(path, true)
}

func runFileWithObservation(path string, observe bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read error: %w", err)
	}

	src := string(data)
	grammar, err := selectManuscriptGrammar(src, path)
	if err != nil {
		return err
	}

	if grammar == grammarCanonical {
		return runCanonicalCLI(src, path, os.Stdout, observe)
	}

	if observe {
		return fmt.Errorf("observation requires canonical grammar")
	}

	lx := NewLexer(src, path)
	p := NewParser(lx)

	prog := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "parse error:", e)
		}
		return fmt.Errorf("cannot run: parse failed")
	}

	return interpretProgram(prog)
}

// ownershipProgramView shares manuscript definitions
// while supplying an explicitly owned execution frame.
//
// It must not mutate the original parsed Program.
func ownershipProgramView(
	prog *Program,
	ownership map[string]bool,
) *Program {
	view := *prog
	view.ownership = ownership
	return &view
}

// freshOwnershipProgram creates an independent
// ownership boundary without reparsing the manuscript.
func freshOwnershipProgram(prog *Program) *Program {
	return ownershipProgramView(
		prog, make(map[string]bool),
	)
}

// ensureOwnershipProgram establishes a root only
// when the caller has not supplied an active context.
func ensureOwnershipProgram(prog *Program) *Program {
	if prog.ownership != nil {
		return prog
	}

	return freshOwnershipProgram(prog)
}

func interpretProgram(prog *Program) error {
	if prog == nil {
		return fmt.Errorf("no program")
	}

	var mainWork *WorkDecl
	for _, w := range prog.Works {
		if w.Name == "MAIN" {
			mainWork = w
			break
		}
	}
	if mainWork == nil {
		return fmt.Errorf("no MAIN Work found")
	}

	sigils := newSigilTable()
	_, err := execWork(
		freshOwnershipProgram(prog),
		mainWork,
		sigils,
		false,
	)
	return err
}

// findWork returns the WorkDecl with the given name, or nil.
func findWork(prog *Program, name string) *WorkDecl {
	for _, w := range prog.Works {
		if w.Name == name {
			return w
		}
	}
	return nil
}

// ---------------- Core execution over a Work ----------------

// cleanWorkBody strips the *header* newline from real WORK bodies,
// but leaves block bodies (IF / WHILE / OMEN / ARCWORK, etc.) alone.
//
// Heuristic: real WORK bodies coming from the parser *start* with a
// leading NEWLINE right after "WORK ... AS TEXT:". Synthetic block
// bodies we build at runtime start directly at the first real token.
func cleanWorkBody(raw []Token) []Token {
	if len(raw) == 0 {
		return raw
	}

	// Only strip a single leading NEWLINE, if present.
	if raw[0].Type == TOK_NEWLINE {
		return raw[1:]
	}

	return raw
}

// ----- Expression engine types -----

type exprKind int

const (
	exprText exprKind = iota
	exprInt
	exprFloat
	exprBool
)

type exprValue struct {
	kind    exprKind
	s       string
	i       sicInteger
	f       float64
	b       bool
	tainted bool // true if this value depends on an INVISIBLE sigil
}

func (v exprValue) String() string {
	switch v.kind {
	case exprInt:
		return v.i.String()
	case exprFloat:
		return fmt.Sprintf("%g", v.f)
	case exprBool:
		if v.b {
			return "true"
		}
		return "false"
	case exprText:
		fallthrough
	default:
		return v.s
	}
}

func makeText(s string) exprValue { return exprValue{kind: exprText, s: s} }
func makeInt(i int64) exprValue {
	return makeInteger(integerFromInt64(i))
}

func makeInteger(i sicInteger) exprValue {
	return exprValue{kind: exprInt, i: i}
}
func makeFloat(f float64) exprValue { return exprValue{kind: exprFloat, f: f} }
func makeBool(b bool) exprValue     { return exprValue{kind: exprBool, b: b} }

// Utility: copy taint onto a produced value
func withTaint(v exprValue, t bool) exprValue {
	v.tainted = t
	return v
}

// Utility: combine taint from two operands onto an output
func combineTaint(out, a, b exprValue) exprValue {
	out.tainted = a.tainted || b.tainted
	return out
}

// Try to treat value as float (int promotes to float, text parsed if possible).
func (v exprValue) asFloat() (float64, bool) {
	switch v.kind {
	case exprInt:
		return v.i.exactFloat64()
	case exprFloat:
		return v.f, true
	case exprText:
		if f, err := strconv.ParseFloat(strings.TrimSpace(v.s), 64); err == nil {
			return f, true
		}
	case exprBool:
		if v.b {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// Truthiness for boolean operators.
func (v exprValue) asBool() bool {
	switch v.kind {
	case exprBool:
		return v.b
	case exprInt:
		return v.i.sign() != 0
	case exprFloat:
		return v.f != 0
	case exprText:
		s := strings.TrimSpace(strings.ToLower(v.s))
		if s == "true" {
			return true
		}
		if s == "false" {
			return false
		}
		return s != ""
	default:
		return false
	}
}

func isWord(tok Token, w string) bool {
	return tok.Type == TOK_IDENT && strings.EqualFold(tok.Lexeme, w)
}

func lexemeIs(tok Token, w string) bool {
	// Matches keyword tokens that still carry lexeme, and IDENT fallback.
	return strings.EqualFold(tok.Lexeme, w)
}

// normalizeExprTokens rewrites legacy/statement-style tokens into expression-style tokens.
// This lets your parseOr()/parsePrimary() expression engine evaluate things like:
//
//	SIGIL name EQUALS "World"   ->   name == "World"
//
// It also avoids "unexpected SIGIL/FOR/SECONDS" showing up inside expressions.
func normalizeExprTokens(tokens []Token) []Token {
	if len(tokens) == 0 {
		return tokens
	}

	out := make([]Token, 0, len(tokens))

	for i := 0; i < len(tokens); i++ {
		t := tokens[i]

		// Legacy: "SIGIL <ident>" used as a value reference in IF/WHILE conditions.
		// Lexer emits TOK_SIGIL for the keyword "SIGIL".
		if t.Type == TOK_SIGIL && strings.EqualFold(t.Lexeme, "SIGIL") {
			// If it's followed by an IDENT, drop the SIGIL keyword and keep the name.
			if i+1 < len(tokens) && tokens[i+1].Type == TOK_IDENT {
				out = append(out, tokens[i+1])
				i++ // consumed the IDENT too
				continue
			}
			// Otherwise keep it (expression parser may still handle it, but usually this is invalid)
			out = append(out, t)
			continue
		}

		// Legacy comparator keyword: EQUALS -> ==
		if t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "EQUALS") {
			t.Type = TOK_EQ
			t.Lexeme = "=="
			out = append(out, t)
			continue
		}

		// Some scripts use ENDIF/ENDWHILE forms as IDENT tokens; those should never
		// be evaluated as expression operands.
		if t.Type == TOK_FOR || t.Type == TOK_SECONDS {
			// These should not exist in a normal expression; drop them if they leak in.
			continue
		}

		out = append(out, t)
	}

	return out
}

func evalBoolExpr(prog *Program, tokens []Token, sigils sigilTable) (bool, error) {
	if len(tokens) == 0 {
		return false, nil
	}

	tokens = normalizeExprTokens(tokens)

	if historicalProtectedControlDependency(tokens, sigils) {
		return false, errProtectedHistoricalControl
	}

	idx := 0
	v, err := parseOr(prog, tokens, &idx, sigils)
	if err != nil {
		return false, err
	}
	if v.tainted {
		return false, errProtectedHistoricalControl
	}

	return v.asBool(), nil
}

// ----- Expression engine entry point -----
//
// evalStringExpr: given the tokens for an expression *and some trailing junk*,
// evaluate and return a string value.
//
// All callers may safely pass a larger slice; we will stop at "stop tokens"
// like DOT, COLON, FROM, TO, NEWLINE, ENDWORK, ENDWEAVE.
func evalStringExpr(prog *Program, tokens []Token, sigils sigilTable) (string, error) {
	if len(tokens) == 0 {
		return "", nil
	}

	// Trim off trailing control tokens that are not part of the expression.
	end := len(tokens)
	for idx, tok := range tokens {
		switch tok.Type {
		case TOK_DOT,
			TOK_COLON,
			TOK_NEWLINE,
			TOK_ENDWEAVE,
			TOK_ENDWORK,
			TOK_FROM:
			end = idx
			goto sliced
		}
	}
sliced:
	tokens = tokens[:end]
	if len(tokens) == 0 {
		return "", nil
	}

	// Normalize legacy tokens ("SIGIL name", "EQUALS") into expression tokens.
	tokens = normalizeExprTokens(tokens)

	i := 0
	val, err := parseOr(prog, tokens, &i, sigils)
	if err != nil {
		return "", err
	}
	return val.String(), nil
}

func evalStringExprTainted(prog *Program, tokens []Token, sigils sigilTable) (string, bool, error) {
	return evalPreparedStringExprTainted(
		prog, prepareExpression(tokens), sigils,
	)
}

// prepareExpressionTokens preserves the established expression
// boundary and normalization responsibilities.
type preparedExpression struct {
	tokens []Token
	absent bool
}

func prepareExpression(tokens []Token) preparedExpression {
	end := len(tokens)
	for idx, tok := range tokens {
		switch tok.Type {
		case TOK_DOT, TOK_COLON, TOK_NEWLINE, TOK_ENDWEAVE, TOK_ENDWORK, TOK_FROM:
			end = idx
			goto sliced
		}
	}
sliced:
	return preparedExpression{
		tokens: normalizeExprTokens(tokens[:end]),
		absent: end == 0,
	}
}

func prepareExpressionTokens(tokens []Token) []Token {
	return prepareExpression(tokens).tokens
}

// evalPreparedStringExprTainted retains the established legacy
// expression interpretation for already prepared tokens.
func evalPreparedStringExprTainted(prog *Program, prepared preparedExpression, sigils sigilTable) (string, bool, error) {
	if prepared.absent {
		return "", false, nil
	}

	i := 0
	val, err := parseOr(prog, prepared.tokens, &i, sigils)
	if err != nil {
		return "", false, err
	}

	return val.String(), val.tainted, nil
}

// Precedence:
//
// OR
// AND
// Equality (==, !=)
// Comparison (<, >, <=, >=)
// Term (+, -)
// Factor (*, /, %)
// Unary (-, NOT)
// Primary

type exprEvalPolicy uint8

const (
	exprPolicyLegacy exprEvalPolicy = iota
	exprPolicyExactInteger
)

// parseOr preserves the existing expression entry point.
func parseOr(prog *Program, tokens []Token, i *int, sigils sigilTable) (exprValue, error) {
	return parseOrWithPolicy(prog, tokens, i, sigils, exprPolicyLegacy)
}

func parseOrWithPolicy(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	if historicalProtectedArithmeticDependency(tokens[*i:], sigils) {
		return exprValue{}, errProtectedHistoricalArithmetic
	}
	left, err := parseAnd(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) && tokens[*i].Type == TOK_OR {
		*i++
		right, err := parseAnd(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		left = combineTaint(makeBool(left.asBool() || right.asBool()), left, right)
	}
	return left, nil
}

func parseAnd(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	left, err := parseEquality(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) && tokens[*i].Type == TOK_AND {
		*i++
		right, err := parseEquality(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		left = combineTaint(makeBool(left.asBool() && right.asBool()), left, right)
	}
	return left, nil
}

// legacyNumericPair distinguishes failed INTEGER conversion
// from genuinely nonnumeric operands. Exact INTEGER operators
// must dispatch before entering this compatibility path.
func legacyNumericPair(left, right exprValue) (float64, float64, bool, error) {
	lf, okL := left.asFloat()
	rf, okR := right.asFloat()

	if (left.kind == exprInt && !okL &&
		(okR || right.kind == exprInt)) ||
		(right.kind == exprInt && !okR &&
			(okL || left.kind == exprInt)) {
		return 0, 0, false, fmt.Errorf("INTEGER conversion would lose precision")
	}

	return lf, rf, okL && okR, nil
}

func parseEquality(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	left, err := parseComparison(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) && (tokens[*i].Type == TOK_EQ || tokens[*i].Type == TOK_NEQ) {
		op := tokens[*i].Type
		*i++
		right, err := parseComparison(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}

		var eq bool
		// INTEGER equality is mathematical equality.
		if left.kind == exprInt && right.kind == exprInt {
			eq = left.i.cmp(right.i) == 0
		} else {
			lf, rf, numeric, conversionErr := legacyNumericPair(left, right)
			if conversionErr != nil {
				return exprValue{}, conversionErr
			}
			if numeric {
				eq = lf == rf
			} else {
				eq = left.String() == right.String()
			}
		}

		var out exprValue
		if op == TOK_EQ {
			out = makeBool(eq)
		} else {
			out = makeBool(!eq)
		}
		left = combineTaint(out, left, right)
	}
	return left, nil
}

func parseComparison(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	left, err := parseTerm(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) &&
		(tokens[*i].Type == TOK_LT ||
			tokens[*i].Type == TOK_LTE ||
			tokens[*i].Type == TOK_GT ||
			tokens[*i].Type == TOK_GTE) {

		op := tokens[*i].Type
		*i++
		right, err := parseTerm(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}

		// INTEGER ordering never passes through binary64.
		if left.kind == exprInt && right.kind == exprInt {
			cmp := left.i.cmp(right.i)
			var res bool

			switch op {
			case TOK_LT:
				res = cmp < 0
			case TOK_LTE:
				res = cmp <= 0
			case TOK_GT:
				res = cmp > 0
			case TOK_GTE:
				res = cmp >= 0
			}

			left = combineTaint(makeBool(res), left, right)
			continue
		}

		lf, rf, numeric, conversionErr := legacyNumericPair(left, right)
		if conversionErr != nil {
			return exprValue{}, conversionErr
		}

		var res bool
		if numeric {
			switch op {
			case TOK_LT:
				res = lf < rf
			case TOK_LTE:
				res = lf <= rf
			case TOK_GT:
				res = lf > rf
			case TOK_GTE:
				res = lf >= rf
			}
		} else {
			ls := left.String()
			rs := right.String()
			switch op {
			case TOK_LT:
				res = ls < rs
			case TOK_LTE:
				res = ls <= rs
			case TOK_GT:
				res = ls > rs
			case TOK_GTE:
				res = ls >= rs
			}
		}

		left = combineTaint(makeBool(res), left, right)
	}
	return left, nil
}

func parseTerm(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	left, err := parseFactor(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) && (tokens[*i].Type == TOK_PLUS || tokens[*i].Type == TOK_MINUS) {
		op := tokens[*i].Type
		*i++
		right, err := parseFactor(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}

		// INTEGER arithmetic never passes through binary64.
		if left.kind == exprInt && right.kind == exprInt {
			var n sicInteger
			var integerErr error

			switch op {
			case TOK_PLUS:
				n, integerErr = left.i.add(right.i)
			case TOK_MINUS:
				n, integerErr = left.i.sub(right.i)
			}

			if integerErr != nil {
				return exprValue{}, integerErr
			}

			left = combineTaint(makeInteger(n), left, right)
			continue
		}

		lf, rf, numeric, conversionErr := legacyNumericPair(left, right)
		if conversionErr != nil {
			return exprValue{}, conversionErr
		}

		if numeric {
			var out exprValue
			switch op {
			case TOK_PLUS:
				out = makeFloat(lf + rf)
			case TOK_MINUS:
				out = makeFloat(lf - rf)
			}
			left = combineTaint(out, left, right)
		} else {
			if op == TOK_PLUS {
				out := makeText(left.String() + right.String())
				left = combineTaint(out, left, right)
			} else {
				return exprValue{}, fmt.Errorf("cannot apply '-' to non-numeric values")
			}
		}
	}
	return left, nil
}

func parseFactor(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	left, err := parseUnary(prog, tokens, i, sigils, policy)
	if err != nil {
		return exprValue{}, err
	}
	for *i < len(tokens) &&
		(tokens[*i].Type == TOK_STAR ||
			tokens[*i].Type == TOK_SLASH ||
			tokens[*i].Type == TOK_PERCENT) {

		op := tokens[*i].Type
		*i++
		right, err := parseUnary(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}

		// Exact INTEGER multiplication and remainder.
		// Division awaits exact rational promotion.
		if left.kind == exprInt && right.kind == exprInt &&
			op != TOK_SLASH {

			var n sicInteger
			var integerErr error

			switch op {
			case TOK_STAR:
				n, integerErr = left.i.mul(right.i)
			case TOK_PERCENT:
				n, integerErr = left.i.rem(right.i)
			}

			if integerErr != nil {
				return exprValue{}, integerErr
			}

			left = combineTaint(makeInteger(n), left, right)
			continue
		}

		lf, rf, numeric, conversionErr := legacyNumericPair(left, right)
		if conversionErr != nil {
			return exprValue{}, conversionErr
		}
		if !numeric {
			return exprValue{}, fmt.Errorf("non-numeric value in arithmetic expression")
		}

		var out exprValue
		switch op {
		case TOK_STAR:
			out = makeFloat(lf * rf)
		case TOK_SLASH:
			if rf == 0 {
				return exprValue{}, fmt.Errorf("division by zero")
			}
			out = makeFloat(lf / rf)
		case TOK_PERCENT:
			const lower = -9223372036854775808.0
			const upper = 9223372036854775808.0
			if !(lf >= lower && lf < upper &&
				rf >= lower && rf < upper) {
				return exprValue{}, fmt.Errorf("remainder operand outside int64 range")
			}
			li := int64(lf)
			ri := int64(rf)
			if ri == 0 {
				return exprValue{}, fmt.Errorf("modulo by zero")
			}
			result, err := integerFromInt64(li).rem(integerFromInt64(ri))
			if err != nil {
				return exprValue{}, err
			}
			out = makeInteger(result)
		}

		left = combineTaint(out, left, right)
	}
	return left, nil
}

func parseUnary(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	if *i >= len(tokens) {
		return exprValue{}, fmt.Errorf("unexpected end of expression")
	}

	tok := tokens[*i]

	if tok.Type == TOK_MINUS {
		*i++
		val, err := parseUnary(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		if val.kind == exprInt {
			n, integerErr := val.i.neg()

			if integerErr != nil {
				return exprValue{}, integerErr
			}

			return withTaint(makeInteger(n), val.tainted), nil
		}

		lf, ok := val.asFloat()
		if !ok {
			return exprValue{}, fmt.Errorf("cannot negate non-numeric value")
		}
		return withTaint(makeFloat(-lf), val.tainted), nil
	}

	if tok.Type == TOK_NOT {
		*i++
		val, err := parseUnary(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		return withTaint(makeBool(!val.asBool()), val.tainted), nil
	}

	return parsePrimary(prog, tokens, i, sigils, policy)
}

func evalTimePrimitiveToken(tt TokenType) (exprValue, bool) {
	switch tt {
	case TOK_TIME_NOW:
		return makeInt(time.Now().Unix()), true
	case TOK_TIME_TICK:
		return makeInt(int64(atomic.AddUint64(&sicTimeTick, 1))), true
	case TOK_TIME_UNIX_MS:
		return makeInt(time.Now().UnixMilli()), true
	case TOK_TIME_RFC3339:
		return makeText(time.Now().UTC().Format(time.RFC3339)), true
	default:
		return exprValue{}, false
	}
}

func evalTimePrimitiveName(name string) (exprValue, bool) {
	switch {
	case strings.EqualFold(name, "TIME_NOW"):
		return evalTimePrimitiveToken(TOK_TIME_NOW)
	case strings.EqualFold(name, "TIME_TICK"):
		return evalTimePrimitiveToken(TOK_TIME_TICK)
	case strings.EqualFold(name, "TIME_UNIX_MS"):
		return evalTimePrimitiveToken(TOK_TIME_UNIX_MS)
	case strings.EqualFold(name, "TIME_RFC3339"):
		return evalTimePrimitiveToken(TOK_TIME_RFC3339)
	default:
		return exprValue{}, false
	}
}

func evalHandsFunction(name string, args []exprValue) (exprValue, error) {
	arity := func(want int) error {
		if len(args) != want {
			return fmt.Errorf("%s: expected %d argument(s), got %d", strings.ToUpper(name), want, len(args))
		}
		return nil
	}

	switch strings.ToUpper(name) {
	case "LOWER":
		if err := arity(1); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextOperation("LOWER", args[0].String())
		return withTaint(makeText(result.s), args[0].tainted), nil
	case "UPPER":
		if err := arity(1); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextOperation("UPPER", args[0].String())
		return withTaint(makeText(result.s), args[0].tainted), nil
	case "TRIM":
		if err := arity(1); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextOperation("TRIM", args[0].String())
		return withTaint(makeText(result.s), args[0].tainted), nil
	case "LENGTH":
		if err := arity(1); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextOperation("LENGTH", args[0].String())
		return withTaint(makeInteger(result.i), args[0].tainted), nil
	case "CONTAINS":
		if err := arity(2); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextPredicate("CONTAINS", args[0].String(), args[1].String())
		out := makeBool(result)
		return combineTaint(out, args[0], args[1]), nil
	case "STARTS_WITH":
		if err := arity(2); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextPredicate("STARTS_WITH", args[0].String(), args[1].String())
		out := makeBool(result)
		return combineTaint(out, args[0], args[1]), nil
	case "ENDS_WITH":
		if err := arity(2); err != nil {
			return exprValue{}, err
		}
		result, _ := applyTextPredicate("ENDS_WITH", args[0].String(), args[1].String())
		out := makeBool(result)
		return combineTaint(out, args[0], args[1]), nil
	default:
		return exprValue{}, fmt.Errorf("unknown HANDS function %s", name)
	}
}

func isHandsFunctionName(name string) bool {
	switch strings.ToUpper(name) {
	case "LOWER", "UPPER", "TRIM", "LENGTH", "CONTAINS", "STARTS_WITH", "ENDS_WITH":
		return true
	default:
		return false
	}
}

func parseHandsFunctionCall(prog *Program, nameTok Token, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	name := nameTok.Lexeme
	*i++ // function name

	if *i >= len(tokens) || tokens[*i].Type != TOK_LPAREN {
		return exprValue{}, fmt.Errorf("%s: expected '(' at %s:%d:%d",
			strings.ToUpper(name), nameTok.File, nameTok.Line, nameTok.Column)
	}
	*i++ // (

	args := make([]exprValue, 0, 2)
	if *i < len(tokens) && tokens[*i].Type == TOK_RPAREN {
		*i++
		return evalHandsFunction(name, args)
	}

	for {
		arg, err := parseOrWithPolicy(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		args = append(args, arg)

		if *i >= len(tokens) {
			return exprValue{}, fmt.Errorf("%s: expected ')' in function call at %s:%d:%d",
				strings.ToUpper(name), nameTok.File, nameTok.Line, nameTok.Column)
		}
		if tokens[*i].Type == TOK_RPAREN {
			*i++
			break
		}
		if tokens[*i].Type != TOK_COMMA {
			return exprValue{}, fmt.Errorf("%s: expected ',' or ')' in function call at %s:%d:%d",
				strings.ToUpper(name), tokens[*i].File, tokens[*i].Line, tokens[*i].Column)
		}
		*i++ // ,
	}

	return evalHandsFunction(name, args)
}

func parsePrimary(prog *Program, tokens []Token, i *int, sigils sigilTable, policy exprEvalPolicy) (exprValue, error) {
	if *i >= len(tokens) {
		return exprValue{}, fmt.Errorf("unexpected end of expression")
	}

	coerce := func(val string) (exprValue, error) {
		s := strings.TrimSpace(val)

		if policy == exprPolicyExactInteger {
			n, err := parseInteger(s)
			if err == nil {
				return makeInteger(n), nil
			}
			if err == errIntegerLimit {
				return exprValue{}, err
			}
		}

		if strings.EqualFold(s, "true") {
			return makeBool(true), nil
		}
		if strings.EqualFold(s, "false") {
			return makeBool(false), nil
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return makeFloat(f), nil
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return makeInt(n), nil
		}
		return makeText(val), nil
	}

	// Exact numerical access preserves retained identity.
	// Legacy policy continues through textual coercion.
	readBinding := func(name string) (exprValue, bool, error) {
		if policy == exprPolicyExactInteger {
			if retained, ok := lookupRetainedSigilInteger(sigils, name); ok {
				return withTaint(
					makeInteger(retained),
					isInvisibleSigil(sigils, name),
				), true, nil
			}
		}

		raw, exists := lookupSigilEntry(sigils, name)
		if !exists {
			return exprValue{}, false, nil
		}

		value, err := coerce(raw)
		if err != nil {
			return exprValue{}, true, err
		}

		return withTaint(
			value,
			isInvisibleSigil(sigils, name),
		), true, nil
	}

	tok := tokens[*i]

	// Skip glue words inside expressions

	if tok.Type == TOK_FOR || tok.Type == TOK_SECONDS ||
		(tok.Type == TOK_IDENT && (strings.EqualFold(tok.Lexeme, "BY") ||
			strings.EqualFold(tok.Lexeme, "FOR") ||
			strings.EqualFold(tok.Lexeme, "SECONDS"))) {
		*i++
		return parsePrimary(prog, tokens, i, sigils, policy)
	}

	switch tok.Type {

	case TOK_STRING:
		*i++
		return makeText(tok.Lexeme), nil

	case TOK_TIME_NOW, TOK_TIME_TICK, TOK_TIME_UNIX_MS, TOK_TIME_RFC3339:
		*i++
		if v, ok := evalTimePrimitiveToken(tok.Type); ok {
			return v, nil
		}

	// "SIGIL name" legacy form
	case TOK_SIGIL:
		*i++
		if *i >= len(tokens) || tokens[*i].Type != TOK_IDENT {
			return exprValue{}, fmt.Errorf("expected SIGIL name after SIGIL at %s:%d:%d",
				tok.File, tok.Line, tok.Column)
		}
		nameTok := tokens[*i]
		name := nameTok.Lexeme
		*i++

		v, ok, err := readBinding(name)
		if !ok {
			if inOmenTry(sigils) {
				return exprValue{}, &omenError{name: "missing"} // OMEN "missing"
			}
			return exprValue{}, fmt.Errorf("unknown SIGIL %s at %s:%d:%d",
				name, nameTok.File, nameTok.Line, nameTok.Column)
		}

		if err != nil {
			return exprValue{}, err
		}
		return v, nil

	// $NAME
	case TOK_DOLLAR:
		*i++
		if *i >= len(tokens) {
			return exprValue{}, fmt.Errorf("expected SIGIL name after $ at %s:%d:%d",
				tok.File, tok.Line, tok.Column)
		}
		nameTok := tokens[*i]
		name := nameTok.Lexeme
		*i++

		if v, ok := evalTimePrimitiveToken(nameTok.Type); ok {
			return v, nil
		}
		if v, ok := evalTimePrimitiveName(name); ok {
			return v, nil
		}

		if nameTok.Type != TOK_IDENT {
			return exprValue{}, fmt.Errorf("expected SIGIL name after $ at %s:%d:%d",
				nameTok.File, nameTok.Line, nameTok.Column)
		}

		v, ok, err := readBinding(name)
		if !ok {
			if inOmenTry(sigils) {
				return exprValue{}, &omenError{name: "missing"} // OMEN "missing"
			}
			return exprValue{}, fmt.Errorf("unknown SIGIL %s at %s:%d:%d",
				name, nameTok.File, nameTok.Line, nameTok.Column)
		}

		if err != nil {
			return exprValue{}, err
		}
		return v, nil

	case TOK_NUM:
		*i++
		lex := strings.TrimSpace(tok.Lexeme)
		if strings.ContainsAny(lex, ".eE") {
			f, err := strconv.ParseFloat(lex, 64)
			if err != nil {
				return exprValue{}, fmt.Errorf("invalid float literal %q", tok.Lexeme)
			}
			return makeFloat(f), nil
		}
		n, err := parseInteger(lex)
		if err != nil {
			return exprValue{}, err
		}
		return makeInteger(n), nil

	// Bare IDENT => sigil lookup
	case TOK_IDENT:
		if isHandsFunctionName(tok.Lexeme) && *i+1 < len(tokens) && tokens[*i+1].Type == TOK_LPAREN {
			return parseHandsFunctionCall(prog, tok, tokens, i, sigils, policy)
		}

		if v, ok := evalTimePrimitiveName(tok.Lexeme); ok {
			*i++
			return v, nil
		}

		v, ok, err := readBinding(tok.Lexeme)
		if !ok {
			if inOmenTry(sigils) {
				return exprValue{}, &omenError{name: "missing"} // OMEN "missing"
			}
			return exprValue{}, fmt.Errorf("unknown SIGIL %s at %s:%d:%d",
				tok.Lexeme, tok.File, tok.Line, tok.Column)
		}

		*i++

		if err != nil {
			return exprValue{}, err
		}
		return v, nil

	case TOK_LPAREN:
		*i++
		inner, err := parseOrWithPolicy(prog, tokens, i, sigils, policy)
		if err != nil {
			return exprValue{}, err
		}
		if *i >= len(tokens) || tokens[*i].Type != TOK_RPAREN {
			return exprValue{}, fmt.Errorf("expected ')' in expression at %s:%d:%d",
				tok.File, tok.Line, tok.Column)
		}
		*i++
		return inner, nil

	case TOK_SUMMON:
		start := *i
		val, consumed, err := evalSummonExpr(prog, tokens, start, sigils)
		if err != nil {
			return exprValue{}, err
		}
		*i = start + consumed
		// SUMMON result is treated as text. (If you later want taint to flow
		// through SUMMON, you’ll need work-level tainting semantics.)
		return makeText(val), nil
	}

	return exprValue{}, fmt.Errorf("unexpected %s in expression", tok.Type)
}

// Helper: interpret a SIGIL string as bool/int/float/text.
func classifySigilValue(val string) exprValue {
	s := strings.TrimSpace(val)
	if strings.EqualFold(s, "true") {
		return makeBool(true)
	}
	if strings.EqualFold(s, "false") {
		return makeBool(false)
	}
	if strings.ContainsAny(s, ".eE") {
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return makeFloat(f)
		}
	} else {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return makeInt(n)
		}
	}
	return makeText(val)
}

// bindingSnapshot preserves a predecessor binding and its metadata.
type bindingSnapshot struct {
	// Retain complete predecessor representations.
	entry        sigilEntry
	marker       sigilEntry
	existed      bool
	hadInvisible bool
}

type ephemeralScope map[string]bindingSnapshot

// capture records the predecessor before the first temporary assignment.
func (scope ephemeralScope) capture(sigils sigilTable, name string) {
	if scope == nil {
		return
	}

	if _, captured := scope[name]; captured {
		return
	}

	scope[name] = captureSigilBinding(sigils, name)
}

// restore relinquishes temporary bindings without destroying predecessors.
func (scope ephemeralScope) restore(sigils sigilTable) {
	for name, snapshot := range scope {
		restoreSigilBinding(sigils, name, snapshot)
	}
}

// executionOutcome distinguishes explicit returns from normal completion.
type executionOutcome struct {
	returned  bool
	value     string
	canonical *sicValue
	inline    sicValue
	// redacted records publication provenance, not transferable protected data.
	redacted bool
}

// retainedExecutionReturn preserves exact historical representation and
// applies protection from the same coherent binding observation.
func retainedExecutionReturn(binding bindingSnapshot) executionOutcome {
	if !binding.existed {
		return executionOutcome{}
	}
	if binding.hadInvisible {
		return historicalTextReturn("", true)
	}
	return executionOutcome{
		returned:  true,
		value:     binding.entry.raw,
		canonical: binding.entry.canonical,
	}
}

// typedExecutionReturn carries a newly computed value without allocating
// a separate retained object solely for return propagation.
func typedExecutionReturn(value sicValue) executionOutcome {
	return executionOutcome{returned: true, inline: value}
}

func (outcome executionOutcome) typedValue() sicValue {
	if !outcome.returned || outcome.redacted {
		return sicValue{}
	}
	if outcome.canonical != nil {
		return *outcome.canonical
	}
	return outcome.inline
}

// retainedEntry realizes storage only when a historical consumer needs it.
// Existing retained references remain identical; inline values require
// materialization only at this storage boundary.
func (outcome executionOutcome) retainedEntry() sigilEntry {
	if outcome.redacted {
		return sigilEntry{raw: sicRedacted}
	}
	entry := sigilEntry{raw: outcome.value, canonical: outcome.canonical}
	if entry.canonical == nil && outcome.inline.kind != valueInvalid {
		value := outcome.inline
		entry.canonical = &value
	}
	return entry
}

// text realizes an eligible returned value only when a
// textual consumer requires it.
func (outcome executionOutcome) text() string {
	if outcome.redacted {
		return sicRedacted
	}
	if outcome.canonical != nil {
		return (sigilEntry{canonical: outcome.canonical}).text()
	}
	if outcome.inline.kind != valueInvalid {
		return (sigilEntry{canonical: &outcome.inline}).text()
	}
	return outcome.value
}

// execWork consumes an explicit return at the WORK invocation boundary.
// If captureAnswer is false, the validated answer is printed instead.
func execWork(prog *Program, w *WorkDecl, sigils sigilTable, captureAnswer bool) (string, error) {
	outcome, err := execOwnedWork(prog, w, sigils)
	if err != nil {
		return "", err
	}

	if outcome.returned {
		if captureAnswer {
			return outcome.text(), nil
		}
		fmt.Println(outcome.text())
	}

	return "", nil
}

// execOwnedWork owns lifetime cleanup without consuming returns.
// This entry presents no invocation authority.
func execOwnedWork(prog *Program, w *WorkDecl, sigils sigilTable) (executionOutcome, error) {
	return execOwnedWorkAs(prog, w, sigils, noInvocationAuthority)
}

// execAuthorizedWork verifies explicitly presented authority before any
// effect of the target can occur. The body rechecks the same credential;
// no Boolean permission is sufficient to enter a sealed WORK.
func execAuthorizedWork(prog *Program, w *WorkDecl, sigils sigilTable, authority invocationAuthority) (executionOutcome, error) {
	if !sealAuthorizes(w, authority) {
		return executionOutcome{}, &omenError{name: sicOmenSealedWork}
	}

	return execOwnedWorkAs(prog, w, sigils, authority)
}

func execOwnedWorkAs(prog *Program, w *WorkDecl, sigils sigilTable, authority invocationAuthority) (executionOutcome, error) {
	return executeOwnedWork(func(lifetime bindingLifetime) (executionOutcome, error) {
		return execWorkBody(prog, w, sigils, lifetime.scope(sigils), authority)
	})
}

// execWorkInScope executes statements without owning lifetime cleanup.
// It presents no invocation authority.
func execWorkInScope(prog *Program, w *WorkDecl, sigils sigilTable, ephemeral ephemeralScope) (executionOutcome, error) {
	return execWorkBody(prog, w, sigils, ephemeral, noInvocationAuthority)
}

func execWorkBody(prog *Program, w *WorkDecl, sigils sigilTable, ephemeral ephemeralScope, authority invocationAuthority) (executionOutcome, error) {
	prog = ensureOwnershipProgram(prog)
	tokens := cleanWorkBody(w.Body)
	i := 0

	// Recheck actual invocation authority at the execution boundary.
	// Authority is never derived from SIGIL storage or inherited by a block.
	if !sealAuthorizes(w, authority) {
		return executionOutcome{}, &omenError{name: sicOmenSealedWork}
	}

	if err := prog.lifetime.err(); err != nil {
		return executionOutcome{}, err
	}

	if w.Ephemeral {
		fmt.Printf("[SIC] Entering EPHEMERAL WORK %s.\n", w.Name)
	}

	for i < len(tokens) {
		if err := prog.lifetime.err(); err != nil {
			return executionOutcome{}, err
		}

		tok := tokens[i]

		// Skip NEWLINEs
		if tok.Type == TOK_NEWLINE {
			i++
			continue
		}

		switch tok.Type {

		case TOK_THUS:
			// THUS WE ANSWER WITH <expr>.
			outcome, next, err := execThusOutcome(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			_ = next
			return outcome, nil

		case TOK_SEND:
			// SEND BACK ...
			outcome, next, err := execSendBackOutcome(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			_ = next
			return outcome, nil

		case TOK_SAY:
			// SAY: <expr>.
			next, err := execSay(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_INVISIBLE:
			// INVISIBLE SIGIL X BE ...
			next, _, err := execInvisibleSigil(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_LET:
			// LET SIGIL name BE <expr>.
			next, err := execLet(prog, tokens, i, sigils, ephemeral)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_BIND:
			next, err := execBindJSON(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_EPHEMERAL:
			// Two forms:
			//  1) EPHEMERAL SIGIL name BE <expr>.
			//  2) EPHEMERAL: ... END EPHEMERAL
			if i+1 < len(tokens) && tokens[i+1].Type == TOK_SIGIL {
				// EPHEMERAL SIGIL ...
				next, _, err := execEphemeralSigil(prog, tokens, i, sigils, ephemeral)
				if err != nil {
					return executionOutcome{}, err
				}
				i = next
				continue
			}

			// Otherwise treat as an EPHEMERAL block.
			next, outcome, err := execEphemeralBlock(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_RAISE:
			// RAISE OMEN "name".
			next, err := execRaiseOmen(tokens, i)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_OMEN:
			// OMEN "name": ... FALLS_TO_RUIN: ... ENDOMEN.
			next, outcome, err := execOmenBlock(prog, tokens, i, sigils, ephemeral)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_WEAVE:
			// WEAVE: ... ENDWEAVE.
			next, err := execWeaveBlock(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_CHOIR:
			next, outcome, err := execChoirBlock(prog, tokens, i, sigils, ephemeral)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_WHILE:
			// WHILE condition ... ENDWHILE.
			next, outcome, err := execWhile(prog, tokens, i, sigils, ephemeral)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_ALTAR:
			next, err := execAltarBlock(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_SUMMON:
			// Standalone SUMMON as a statement.
			next, err := execSummonStmt(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_SLEEP:
			next, err := execSleep(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_LOG:
			next, err := execLog(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_IDENT:
			if strings.EqualFold(tok.Lexeme, "WRITE") {
				next, err := execWriteJSON(prog, tokens, i, sigils)
				if err != nil {
					return executionOutcome{}, err
				}
				i = next
				continue
			}

			switch tok.Lexeme {
			case "FALLS_TO_RUIN":
				next, err := execFallsToRuin(prog, tokens, i, sigils)
				if err != nil {
					return executionOutcome{}, err
				}
				i = next
				continue

			case "SLEEP":
				next, err := execSleep(prog, tokens, i, sigils)
				if err != nil {
					return executionOutcome{}, err
				}
				i = next
				continue

			}

			// other idents fall through

		case TOK_IF:
			// IF OMEN ... IS PRESENT THEN: (OMEN-aware IF)
			if i+1 < len(tokens) && tokens[i+1].Type == TOK_OMEN {
				next, outcome, err := execIfOmen(prog, tokens, i, sigils, ephemeral)
				if err != nil {
					return executionOutcome{}, err
				}
				if outcome.returned {
					return outcome, nil
				}
				i = next
				continue
			}

			// Normal IF ...
			next, outcome, err := execIf(prog, tokens, i, sigils, ephemeral)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_CHAMBER:
			next, outcome, err := execChamberBlock(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			if outcome.returned {
				return outcome, nil
			}
			i = next
			continue

		case TOK_ENTANGLE:
			next, err := execEntangle(tokens, i, prog.ownership)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_RELEASE:
			next, err := execRelease(tokens, i, prog.ownership)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue

		case TOK_ARCWORK:
			next, err := execArcworkBlock(prog, tokens, i, sigils)
			if err != nil {
				return executionOutcome{}, err
			}
			i = next
			continue
		}

		// Default: move on
		i++
	}

	return executionOutcome{}, nil
}

// ---------------- MIRRORS / JSON ----------------

func compactJSONText(raw string) (string, error) {
	var v any
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return "", fmt.Errorf("extra JSON data")
	}
	out, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func expectLexeme(tokens []Token, i int, word, context string) (int, error) {
	if i >= len(tokens) || !lexemeIs(tokens[i], word) {
		if i < len(tokens) {
			return i, fmt.Errorf("%s: expected %s at %s:%d:%d", context, word, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}
		return i, fmt.Errorf("%s: expected %s", context, word)
	}
	return i + 1, nil
}

func expectSigilName(tokens []Token, i int, context string) (string, int, error) {
	if i < len(tokens) && tokens[i].Type == TOK_SIGIL {
		i++
	}
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		if i < len(tokens) {
			return "", i, fmt.Errorf("%s: expected SIGIL name at %s:%d:%d", context, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}
		return "", i, fmt.Errorf("%s: expected SIGIL name", context)
	}
	return tokens[i].Lexeme, i + 1, nil
}

// BIND JSON FROM <expr> AS [SIGIL] name.
func execBindJSON(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i]
	i++

	var err error
	if i, err = expectLexeme(tokens, i, "JSON", "BIND JSON"); err != nil {
		return i, err
	}
	if i, err = expectLexeme(tokens, i, "FROM", "BIND JSON"); err != nil {
		return i, err
	}

	exprStart := i
	for i < len(tokens) && tokens[i].Type != TOK_AS && tokens[i].Type != TOK_DOT && tokens[i].Type != TOK_NEWLINE && tokens[i].Type != TOK_ENDWORK {
		i++
	}
	if i >= len(tokens) || tokens[i].Type != TOK_AS {
		return i, fmt.Errorf("BIND JSON: expected AS at %s:%d:%d", startTok.File, startTok.Line, startTok.Column)
	}

	val, tainted, err := evalStringExprTainted(prog, tokens[exprStart:i], sigils)
	if err != nil {
		if oe, ok := err.(*omenError); ok {
			return i, oe
		}
		return i, fmt.Errorf("BIND JSON: expression error: %v", err)
	}
	compact, err := refineJSONWithLifetime(prog.lifetime, val)
	if err != nil {
		if lifetimeErr := prog.lifetime.err(); lifetimeErr != nil {
			return i, lifetimeErr
		}
		return i, &omenError{name: "invalid_json"}
	}

	i++ // AS
	name, next, err := expectSigilName(tokens, i, "BIND JSON")
	if err != nil {
		return next, err
	}
	i = next
	if err := publishComputedMutation(prog.lifetime, sigils, name, sigilEntry{raw: compact}, tainted); err != nil {
		return i, err
	}

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

// WRITE JSON <expr> AS TEXT INTO SIGIL name.
func execWriteJSON(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i]
	i++

	var err error
	if i, err = expectLexeme(tokens, i, "JSON", "WRITE JSON"); err != nil {
		return i, err
	}

	exprStart := i
	for i < len(tokens) && tokens[i].Type != TOK_AS && tokens[i].Type != TOK_DOT && tokens[i].Type != TOK_NEWLINE && tokens[i].Type != TOK_ENDWORK {
		i++
	}
	if i >= len(tokens) || tokens[i].Type != TOK_AS {
		return i, fmt.Errorf("WRITE JSON: expected AS at %s:%d:%d", startTok.File, startTok.Line, startTok.Column)
	}

	val, tainted, err := evalStringExprTainted(prog, tokens[exprStart:i], sigils)
	if err != nil {
		if oe, ok := err.(*omenError); ok {
			return i, oe
		}
		return i, fmt.Errorf("WRITE JSON: expression error: %v", err)
	}
	compact, err := refineJSONWithLifetime(prog.lifetime, val)
	if err != nil {
		if lifetimeErr := prog.lifetime.err(); lifetimeErr != nil {
			return i, lifetimeErr
		}
		return i, &omenError{name: "invalid_json"}
	}

	i++ // AS
	if i, err = expectLexeme(tokens, i, "TEXT", "WRITE JSON"); err != nil {
		return i, err
	}
	if i, err = expectLexeme(tokens, i, "INTO", "WRITE JSON"); err != nil {
		return i, err
	}
	name, next, err := expectSigilName(tokens, i, "WRITE JSON")
	if err != nil {
		return next, err
	}
	i = next
	entry := sigilEntry{raw: compact}
	if isAltarResponseControl(name) {
		// Existing destination protection also disqualifies publication.
		entry = qualifyResponseAssignment(name, entry, tainted || isInvisibleSigil(sigils, name))
	}
	if err := publishComputedMutation(prog.lifetime, sigils, name, entry, tainted); err != nil {
		return i, err
	}

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

func execSleep(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i] // TOK_SLEEP or TOK_IDENT("SLEEP")
	i++                   // after SLEEP

	// Optional FOR (either keyword token or IDENT)
	if i < len(tokens) && (tokens[i].Type == TOK_FOR ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "FOR"))) {
		i++
	}

	// Duration expression until SECONDS / DOT / NEWLINE / ENDWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK &&
		tokens[i].Type != TOK_SECONDS &&
		!(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SECONDS")) {
		i++
	}

	if exprStart == i {
		return i, fmt.Errorf("SLEEP: expected duration at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Admit observable duration before evaluating its payload.
	if historicalProtectedControlDependency(tokens[exprStart:i], sigils) {
		return i, errProtectedHistoricalControl
	}
	// Evaluate duration expression
	exprTokens := normalizeExprTokens(tokens[exprStart:i])
	idx := 0
	v, err := parseOr(prog, exprTokens, &idx, sigils)
	if err != nil {
		return i, err
	}

	if v.tainted {
		return i, errProtectedHistoricalControl
	}
	if idx != len(exprTokens) {
		return i, fmt.Errorf("SLEEP: incomplete duration expression")
	}
	duration, err := historicalTemporalDuration(v)
	if err != nil {
		return i, fmt.Errorf("SLEEP: %w at %s:%d:%d", err, startTok.File, startTok.Line, startTok.Column)
	}

	// Optional SECONDS token or IDENT("SECONDS")
	if i < len(tokens) && (tokens[i].Type == TOK_SECONDS ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SECONDS"))) {
		i++
	}

	// Optional DOT
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, prog.lifetime.wait(duration)
}

// ---------------- SAY ----------------

// SAY: <expr>.
func execSay(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	i++ // after SAY

	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, fmt.Errorf("SAY: expected COLON after SAY at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++

	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}
	exprEnd := i

	msg, tainted, err := evalStringExprTainted(prog, tokens[exprStart:exprEnd], sigils)
	if err != nil {
		return i, err
	}

	fmt.Println("[SIC SAY]", redactIfTainted(msg, tainted))

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

// ---------------- SCRIBE / LOG ----------------
//
// SCRIBE: <expr>.
// LOG: <expr>.
// (SCRIBE is the ritual name; LOG is a legacy alias.)
func execLog(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i] // TOK_LOG, lexeme "LOG" or "SCRIBE"
	i++                   // after LOG / SCRIBE

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, fmt.Errorf("%s: expected COLON after %s at %s:%d:%d",
			startTok.Lexeme, startTok.Lexeme,
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // after COLON

	// Collect expression until DOT / NEWLINE / ENDWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	msg, tainted, err := evalStringExprTainted(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return i, err
	}

	if err := publishScribe(prog.lifetime, os.Stdout, msg, tainted); err != nil {
		return i, err
	}

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, nil
}

// parseSigilTarget parses the "target sigil name" in a few ergonomic forms:
//
//	LET SIGIL NAME BE ...
//	LET NAME BE ...
//	LET $NAME BE ...        (if '$' is tokenized as TOK_SIGIL)
//
// It returns (name, newIndex, error).
func parseSigilTarget(tokens []Token, i int) (string, int, error) {
	if i >= len(tokens) {
		return "", i, fmt.Errorf("expected SIGIL name")
	}

	// Optional keyword SIGIL:
	// - lexer emits TOK_SIGIL for keyword "SIGIL"
	// - tolerate IDENT "SIGIL" too, just in case
	if tokens[i].Type == TOK_SIGIL {
		i++
		if i >= len(tokens) {
			return "", i, fmt.Errorf("expected name after SIGIL")
		}
	}

	// Optional '$' marker
	if i < len(tokens) && tokens[i].Type == TOK_DOLLAR {
		i++
		if i >= len(tokens) {
			return "", i, fmt.Errorf("expected name after $")
		}
	}

	// Name must be IDENT (also allow "$NAME" glued into IDENT if you want)
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return "", i, fmt.Errorf("expected SIGIL name")
	}

	name := tokens[i].Lexeme
	if strings.HasPrefix(name, "$") {
		name = strings.TrimPrefix(name, "$")
	}
	if name == "" {
		return "", i, fmt.Errorf("empty SIGIL name")
	}

	return name, i + 1, nil
}

// execInvisibleSigil executes:
//
//	INVISIBLE SIGIL <name> BE <expr>.
//
// Also tolerates "INVISIBLE <name> BE <expr>." (SIGIL keyword optional)
func execInvisibleSigil(prog *Program, tokens []Token, i int, sigils sigilTable) (next int, name string, err error) {
	startTok := tokens[i] // IDENT "INVISIBLE" (or TOK_INVISIBLE later)
	i++

	// Optional SIGIL keyword
	if i < len(tokens) && tokens[i].Type == TOK_SIGIL {
		i++
	}

	// Name
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return i, "", fmt.Errorf("INVISIBLE: expected SIGIL name at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	name = tokens[i].Lexeme
	i++

	// Expect BE
	if i >= len(tokens) || !(tokens[i].Type == TOK_BE ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "BE"))) {
		return i, "", fmt.Errorf("INVISIBLE: expected BE after SIGIL %s at %s:%d:%d",
			name, tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++

	// Expression until DOT / NEWLINE / ENDWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	entry, tainted, err := evalAssignmentInitializer(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return i, "", err
	}

	entry = qualifyResponseAssignment(
		name, entry, tainted,
	)
	assignSigilRepresentation(
		sigils, name, entry, true,
	)

	// Optional DOT
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, name, nil
}

// ---------------- LET SIGIL ----------------
//
// Accepts all of:
//
//	LET SIGIL name BE <expr>.
//	LET name BE <expr>.
//	LET $name BE <expr>.          (tolerated; treated same as name)
//
// Also supports:
//
//	LET EPHEMERAL SIGIL name BE <expr>.
//	LET EPHEMERAL name BE <expr>.

// isDirectSummonInitializer recognizes a deliberately narrow,
// complete invocation shape without executing any computation.
// Other expressions remain under the general expression evaluator.
func isDirectSummonInitializer(tokens []Token) bool {
	if len(tokens) < 3 ||
		tokens[0].Type != TOK_SUMMON ||
		tokens[1].Type != TOK_WORK ||
		tokens[2].Type != TOK_IDENT {
		return false
	}

	if len(tokens) == 3 {
		return true
	}

	if tokens[3].Type != TOK_WITH {
		return false
	}

	i := 4

	if i < len(tokens) && tokens[i].Type == TOK_SIGIL {
		i++
	}

	if i+1 != len(tokens) {
		return false
	}

	switch tokens[i].Type {
	case TOK_IDENT, TOK_STRING, TOK_UNUSED:
		return true
	default:
		return false
	}
}

// evalAssignmentInitializer preserves eligible canonical outcomes
// while retaining the established textual interpretation of all
// other assignment expressions.
func evalAssignmentInitializer(prog *Program, tokens []Token, sigils sigilTable) (sigilEntry, bool, error) {
	prepared := prepareExpression(tokens)

	if isDirectSummonInitializer(prepared.tokens) {
		outcome, consumed, err := evalSummonOutcome(
			prog, prepared.tokens, 0, sigils,
		)
		if err != nil {
			return sigilEntry{}, false, err
		}

		// Eligibility must agree with the invocation consumer.
		// Never repeat an invocation after it has executed.
		if consumed != len(prepared.tokens) {
			return sigilEntry{}, false, fmt.Errorf(
				"internal SUMMON initializer boundary mismatch",
			)
		}

		if !outcome.returned {
			return sigilEntry{}, false, nil
		}

		// SUMMON outcomes have already crossed the WORK
		// confidentiality boundary. Preserve that established
		// behavior rather than introducing new taint semantics.
		return outcome.retainedEntry(), false, nil
	}

	raw, tainted, err := evalPreparedStringExprTainted(
		prog, prepared, sigils,
	)
	if err != nil {
		return sigilEntry{}, false, err
	}

	return sigilEntry{raw: raw}, tainted, nil
}

// assignSigilRepresentation commits a validated initializer without
// forcing textual realization or clearing existing invisibility.
func assignSigilRepresentation(sigils sigilTable, name string, entry sigilEntry, invisible bool) {
	storeSigilBinding(sigils, name, entry, invisible)
}

func execLet(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, error) {
	startTok := tokens[i] // TOK_LET
	i++

	isEphemeral := false
	isInvisible := false

	// Allow modifiers in any order and tolerate IDENT forms.
	for i < len(tokens) {
		switch tokens[i].Type {
		case TOK_EPHEMERAL:
			isEphemeral = true
			i++
			continue
		case TOK_INVISIBLE:
			isInvisible = true
			i++
			continue
		case TOK_IDENT:
			if strings.EqualFold(tokens[i].Lexeme, "EPHEMERAL") {
				isEphemeral = true
				i++
				continue
			}
			if strings.EqualFold(tokens[i].Lexeme, "INVISIBLE") {
				isInvisible = true
				i++
				continue
			}
		}
		break
	}

	// Parse target name:
	//   LET [EPHEMERAL] [INVISIBLE] SIGIL X BE ...
	//   LET [EPHEMERAL] [INVISIBLE] X BE ...
	//   LET [EPHEMERAL] [INVISIBLE] $X BE ...
	name, next, err := parseSigilTarget(tokens, i)
	if err != nil {
		return i, fmt.Errorf("LET: %v at %s:%d:%d", err, startTok.File, startTok.Line, startTok.Column)
	}
	i = next

	// Expect BE (TOK_BE or IDENT "BE")
	if i >= len(tokens) || !(tokens[i].Type == TOK_BE ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "BE"))) {
		return i, fmt.Errorf("LET: expected BE after SIGIL %s at %s:%d:%d",
			name, tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++ // after BE

	// Expression until DOT / NEWLINE / ENDWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	entry, tainted, err := evalAssignmentInitializer(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return i, err
	}

	if isEphemeral {
		ephemeral.capture(sigils, name)
	}

	// Preserve existing visibility semantics while
	// transferring the initializer representation.
	entry = qualifyResponseAssignment(
		name, entry, tainted,
	)
	assignSigilRepresentation(
		sigils, name, entry, isInvisible || tainted,
	)

	// Optional trailing DOT
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, nil
}

// EPHEMERAL SIGIL name BE <expr>.
//
// Binds a temporary sigil using the owning scope's restoration ledger.
// The predecessor is captured before assignment.
func execEphemeralSigil(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, string, error) {
	i++ // after EPHEMERAL

	// Optional LET: "EPHEMERAL LET SIGIL ..." is tolerated.
	if i < len(tokens) && tokens[i].Type == TOK_LET {
		i++
	}

	// Parse sigil target name:
	//   EPHEMERAL SIGIL X BE ...
	//   EPHEMERAL X BE ...          (allowed)
	//   EPHEMERAL $X BE ...         (if lexer supports)
	name, next, err := parseSigilTarget(tokens, i)
	if err != nil {
		return i, "", fmt.Errorf("EPHEMERAL: %v", err)
	}
	i = next

	// Expect BE (either TOK_BE or IDENT "BE")
	if i >= len(tokens) ||
		!(tokens[i].Type == TOK_BE ||
			(tokens[i].Type == TOK_IDENT && tokens[i].Lexeme == "BE")) {
		return i, "", fmt.Errorf("EPHEMERAL: expected BE after SIGIL %s at %s:%d:%d",
			name, tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++ // after BE

	// Expression until DOT / NEWLINE / ENDWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	entry, tainted, err := evalAssignmentInitializer(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return i, "", err
	}
	ephemeral.capture(sigils, name)
	entry = qualifyResponseAssignment(
		name, entry, tainted,
	)
	assignSigilRepresentation(
		sigils, name, entry, tainted,
	)

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, name, nil
}

// ENTANGLE CORE calc_space WITH "STACK".
// ENTANGLE calc_space.
// For now, ENTANGLE is bookkeeping only: we track which core names
// are "entangled" inside the current CHAMBER.
func execEntangle(
	tokens []Token,
	i int,
	ownership map[string]bool,
) (int, error) {
	startTok := tokens[i] // TOK_ENTANGLE
	i++

	// Optional CORE keyword.
	if i < len(tokens) && tokens[i].Type == TOK_CORE {
		i++
	}

	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return i, fmt.Errorf("ENTANGLE: expected core name at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	name := tokens[i].Lexeme
	i++

	// Optional: WITH <mode> (ignored for now).
	if i < len(tokens) && tokens[i].Type == TOK_WITH {
		i++
		if i < len(tokens) && (tokens[i].Type == TOK_STRING || tokens[i].Type == TOK_IDENT) {
			i++ // storage mode, ignored for now
		}
	}

	// Optional trailing DOT.
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	// Bookkeeping.
	if !claimCoreOwnership(ownership, name) {
		return i, fmt.Errorf("ENTANGLE: core %s entangled twice in same CHAMBER at %s:%d:%d",
			name, startTok.File, startTok.Line, startTok.Column)
	}
	return i, nil
}

// RELEASE calc_space.
func execRelease(
	tokens []Token,
	i int,
	ownership map[string]bool,
) (int, error) {
	startTok := tokens[i] // TOK_RELEASE
	i++

	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return i, fmt.Errorf("RELEASE: expected core name at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	name := tokens[i].Lexeme
	i++

	// Optional trailing DOT.
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	if !releaseCoreOwnership(ownership, name) {
		return i, fmt.Errorf("RELEASE: core %s not entangled in this CHAMBER at %s:%d:%d",
			name, startTok.File, startTok.Line, startTok.Column)
	}
	return i, nil
}

// ---------------- THUS WE ANSWER ----------------

// THUS WE ANSWER WITH <expr>.
// THUS WE ANSWER <expr>.   (WITH is optional)
func execThus(prog *Program, tokens []Token, i int, sigils sigilTable) (string, int, error) {
	outcome, next, err := execThusOutcome(prog, tokens, i, sigils)
	if err != nil {
		return "", next, err
	}
	return outcome.text(), next, nil
}

func execThusOutcome(prog *Program, tokens []Token, i int, sigils sigilTable) (executionOutcome, int, error) {
	// tokens[i] = TOK_THUS
	i++

	// Expect WE
	if i >= len(tokens) || tokens[i].Type != TOK_WE {
		return executionOutcome{}, i, fmt.Errorf("THUS: expected WE after THUS at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++

	// Expect ANSWER
	if i >= len(tokens) || tokens[i].Type != TOK_ANSWER {
		return executionOutcome{}, i, fmt.Errorf("THUS: expected ANSWER after WE at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++

	// Optional WITH:
	// - legacy form: IDENT "WITH"
	// - current form: TOK_WITH
	if i < len(tokens) &&
		((tokens[i].Type == TOK_IDENT && tokens[i].Lexeme == "WITH") ||
			tokens[i].Type == TOK_WITH) {
		i++
	}

	// Now everything up to DOT / NEWLINE / ENDWORK is the expression
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	val, tainted, err := evalStringExprTainted(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return executionOutcome{}, i, err
	}

	// Optional trailing dot
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return historicalTextReturn(val, tainted), i, nil
}

// SEND BACK canticle
//
// Forms:
//
//	SEND BACK "literal".
//	SEND BACK left + right.
//	SEND BACK SIGIL answer.
//
// BACK is required in CHANT scrolls, but we match by lexeme so the
// token type (IDENT vs keyword) can't break us. We also tolerate an
// optional colon:  SEND BACK: "OK".
// execSendBack preserves the established textual interface.
func execSendBack(prog *Program, tokens []Token, i int, sigils sigilTable) (string, int, error) {
	outcome, next, err := execSendBackOutcome(prog, tokens, i, sigils)
	if err != nil {
		return "", next, err
	}
	return outcome.text(), next, nil
}

// execSendBackOutcome retains eligible computational identity.
// Protected values are reduced to the established redaction
// representation before crossing the return boundary.
func execSendBackOutcome(prog *Program, tokens []Token, i int, sigils sigilTable) (executionOutcome, int, error) {

	startTok := tokens[i] // "SEND"
	i++

	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	if i >= len(tokens) || !strings.EqualFold(tokens[i].Lexeme, "BACK") {
		return executionOutcome{}, i, fmt.Errorf(
			"SEND BACK: expected BACK after SEND at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column,
		)
	}
	i++

	if i < len(tokens) && tokens[i].Type == TOK_COLON {
		i++
	}

	// Preserve raw text for standalone explicit SIGIL references.
	// Compound expressions use the general taint-aware evaluator.
	if i+1 < len(tokens) &&
		tokens[i].Type == TOK_SIGIL &&
		tokens[i+1].Type == TOK_IDENT &&
		(i+2 == len(tokens) ||
			tokens[i+2].Type == TOK_DOT ||
			tokens[i+2].Type == TOK_NEWLINE ||
			tokens[i+2].Type == TOK_ENDWORK) {
		i++

		if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
			return executionOutcome{}, i, fmt.Errorf(
				"SEND BACK: expected SIGIL name after SIGIL at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column,
			)
		}
		name := tokens[i].Lexeme
		binding := captureSigilBinding(sigils, name)
		if !binding.existed {
			if inOmenTry(sigils) {
				return executionOutcome{}, i, &omenError{name: "missing"}
			}
			return executionOutcome{}, i, fmt.Errorf(
				"unknown SIGIL %s at %s:%d:%d",
				name, tokens[i].File,
				tokens[i].Line, tokens[i].Column,
			)
		}
		i++

		if i < len(tokens) && tokens[i].Type == TOK_DOT {
			i++
		}

		return retainedExecutionReturn(binding), i, nil
	}

	// General: SEND BACK <expr>.
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}
	exprEnd := i

	val, tainted, err := evalStringExprTainted(prog, tokens[exprStart:exprEnd], sigils)
	if err != nil {
		return executionOutcome{}, i, err
	}

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return historicalTextReturn(val, tainted), i, nil
}

// ---------------- IF / ELSE / END ----------------

// Classic SIGIL-based IF:
//
// IF SIGIL name EQUALS "World" THEN:
//
//	SAY: "hi".
//
// ELSE:
//
//	SAY: "nope".
//
// END.
func execIf(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, executionOutcome, error) {
	startTok := tokens[i]
	i++ // after IF

	// Optional NEWLINEs
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	// ---- Parse condition as tokens up to THEN / COLON ----
	condStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_COLON &&
		!(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "THEN")) {
		i++
	}
	condTokens := tokens[condStart:i]
	if len(condTokens) == 0 {
		return i, executionOutcome{}, fmt.Errorf("IF: expected condition after IF at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Optional THEN
	if i < len(tokens) && tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "THEN") {
		i++
	}

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, executionOutcome{}, fmt.Errorf("IF: expected COLON after condition at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // after COLON

	// Skip NEWLINEs
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	thenStart := i
	elseStart := -1
	endPos := -1

	// We consider both:
	//   END.      (TOK_END + optional DOT)
	//   ENDIF.    (IDENT "ENDIF" + optional DOT)
	depth := 1
	for j := i; j < len(tokens); j++ {
		t := tokens[j]

		// END EPHEMERAL closes an EPHEMERAL block, not an IF.
		if t.Type == TOK_END && j+1 < len(tokens) &&
			tokens[j+1].Type == TOK_EPHEMERAL {
			j++
			continue
		}

		// Nested IF
		if t.Type == TOK_IF {
			depth++
			continue
		}

		// ELSE only at current depth
		if t.Type == TOK_ELSE && depth == 1 {
			elseStart = j
			continue
		}

		// END closes an IF if depth==1, otherwise reduces nesting.
		if t.Type == TOK_END {
			if depth == 1 {
				endPos = j
				break
			}
			depth--
			continue
		}

		// ENDIF (often lexed as IDENT)
		if t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "ENDIF") {
			if depth == 1 {
				endPos = j
				break
			}
			depth--
			continue
		}
	}

	if endPos == -1 {
		// Match your existing wording style
		return i, executionOutcome{}, fmt.Errorf("IF: unmatched ENDIF for IF at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Evaluate condition (boolean expression)
	cond, err := evalBoolExpr(prog, condTokens, sigils)
	if err != nil {
		return i, executionOutcome{}, err
	}

	if cond {
		thenEnd := endPos
		if elseStart != -1 {
			thenEnd = elseStart
		}
		if outcome, err := execBlockInScope(prog, tokens[thenStart:thenEnd], sigils, ephemeral); err != nil || outcome.returned {
			return endPos + 1, outcome, err
		}
	} else if elseStart != -1 {
		k := elseStart + 1

		// Optional COLON
		if k < endPos && tokens[k].Type == TOK_COLON {
			k++
		}
		// Skip NEWLINEs
		for k < endPos && tokens[k].Type == TOK_NEWLINE {
			k++
		}
		if outcome, err := execBlockInScope(prog, tokens[k:endPos], sigils, ephemeral); err != nil || outcome.returned {
			return endPos + 1, outcome, err
		}
	}

	// Resume after END/ENDIF and optional DOT
	k := endPos + 1
	if k < len(tokens) && tokens[k].Type == TOK_DOT {
		k++
	}
	return k, executionOutcome{}, nil
}

// OMEN-based IF:
//
// IF OMEN "network_failure" IS PRESENT THEN:
//
//	...
//
// END.
func execIfOmen(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, executionOutcome, error) {
	startTok := tokens[i]
	i++ // after IF

	// Expect OMEN
	if i >= len(tokens) || tokens[i].Type != TOK_OMEN {
		return i, executionOutcome{}, fmt.Errorf("IF OMEN: expected OMEN after IF at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++

	// OMEN name: STRING or IDENT
	if i >= len(tokens) ||
		(tokens[i].Type != TOK_STRING && tokens[i].Type != TOK_IDENT) {
		return i, executionOutcome{}, fmt.Errorf("IF OMEN: expected OMEN name at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	omenName := tokens[i].Lexeme
	i++

	// Optional "IS PRESENT"
	if i+1 < len(tokens) &&
		tokens[i].Type == TOK_IDENT && tokens[i].Lexeme == "IS" &&
		tokens[i+1].Type == TOK_IDENT && tokens[i+1].Lexeme == "PRESENT" {
		i += 2
	}

	// Optional THEN
	if i < len(tokens) &&
		tokens[i].Type == TOK_IDENT &&
		tokens[i].Lexeme == "THEN" {
		i++
	}

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, executionOutcome{}, fmt.Errorf("IF OMEN: expected COLON after condition at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++ // after COLON

	// Skip NEWLINEs
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	// Find ELSE / END boundaries
	thenStart := i
	elseStart := -1
	endPos := -1
	depth := 1

	for j := i; j < len(tokens); j++ {
		t := tokens[j]

		// END EPHEMERAL closes an EPHEMERAL block, not an IF.
		if t.Type == TOK_END && j+1 < len(tokens) &&
			tokens[j+1].Type == TOK_EPHEMERAL {
			j++
			continue
		}
		if t.Type == TOK_IF {
			depth++
		} else if t.Type == TOK_ELSE && depth == 1 {
			elseStart = j
		} else if t.Type == TOK_END && depth == 1 {
			endPos = j
			break
		} else if t.Type == TOK_END && depth > 1 {
			depth--
		}
	}

	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf("IF OMEN: unmatched END for IF at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	cond := omenPresent(sigils, omenName)

	if cond {
		thenEnd := endPos
		if elseStart != -1 {
			thenEnd = elseStart
		}
		if outcome, err := execBlockInScope(prog, tokens[thenStart:thenEnd], sigils, ephemeral); err != nil || outcome.returned {
			return endPos + 1, outcome, err
		}
	} else if elseStart != -1 {
		k := elseStart + 1
		if k < endPos && tokens[k].Type == TOK_COLON {
			k++
		}
		for k < endPos && tokens[k].Type == TOK_NEWLINE {
			k++
		}
		if outcome, err := execBlockInScope(prog, tokens[k:endPos], sigils, ephemeral); err != nil || outcome.returned {
			return endPos + 1, outcome, err
		}
	}

	return endPos + 1, executionOutcome{}, nil
}

// EPHEMERAL SIGIL name BE <expr>.

// ---------------- WHILE ----------------
//
// WHILE SIGIL count EQUALS "0":
//
//	SAY: "Loop turn " + count + ".".
//	ARCWORK:
//	    RAISE SIGIL count BY 1.
//	ENDARCWORK
//
// ENDWHILE.
func execWhile(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, executionOutcome, error) {
	startTok := tokens[i] // TOK_WHILE
	i++                   // after WHILE

	// Skip NEWLINEs
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	// Condition tokens until COLON
	condStart := i
	for i < len(tokens) && tokens[i].Type != TOK_COLON {
		i++
	}
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, executionOutcome{}, fmt.Errorf("WHILE: expected COLON after condition at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	condTokens := tokens[condStart:i]
	i++ // after COLON

	// Skip NEWLINEs before body
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	// Find matching ENDWHILE (token or IDENT)
	bodyStart := i
	endPos := -1
	depth := 1
	for j := i; j < len(tokens); j++ {
		t := tokens[j]

		if t.Type == TOK_WHILE {
			depth++
			continue
		}
		if t.Type == TOK_ENDWHILE || (t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "ENDWHILE")) {
			depth--
			if depth == 0 {
				endPos = j
				break
			}
		}
	}
	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf("WHILE: unmatched ENDWHILE for WHILE at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Safety cap
	const maxWhileIterations = 100000
	iterations := 0

	for {
		if err := prog.lifetime.err(); err != nil {
			return endPos + 1, executionOutcome{}, err
		}

		if iterations >= maxWhileIterations {
			return endPos + 1, executionOutcome{}, fmt.Errorf("WHILE: exceeded %d iterations", maxWhileIterations)
		}
		iterations++

		ok, err := evalBoolExpr(prog, condTokens, sigils)
		if err != nil {
			return endPos + 1, executionOutcome{}, err
		}
		if !ok {
			break
		}

		if outcome, err := execBlockInScope(prog, tokens[bodyStart:endPos], sigils, ephemeral); err != nil || outcome.returned {
			return endPos + 1, outcome, err
		}
	}

	// Resume just after ENDWHILE (and optional '.')
	k := endPos + 1
	if k < len(tokens) && tokens[k].Type == TOK_DOT {
		k++
	}
	return k, executionOutcome{}, nil
}

// ---------------- CHAMBER v0.1 ----------------
//
// CHAMBER my_scope:
//     LET SIGIL gold BE "999".
//     SAY: "Inside: " + gold + ".".
// ENDCHAMBER.
//
// Semantics v0.1:
// - CHAMBER creates a *scoped* execution environment.
// - We clone the parent's sigils into a child table.
// - We execute the body using execWork on a synthetic WorkDecl.
// - Any changes made inside the CHAMBER (even non-EPHEMERAL) are discarded
//   when we return; the parent sigils are untouched.

// CHAMBER name:
//
//	...
//
// ENDCHAMBER.
//
// For now, CHAMBER:
//   - clones the current sigils into a child scope
//   - executes its body
//   - discards any sigil changes on exit
//   - enforces ENTANGLE/RELEASE correctness within its body
func execChamberBlock(prog *Program, tokens []Token, i int, sigils sigilTable) (int, executionOutcome, error) {
	startTok := tokens[i] // TOK_CHAMBER
	i++

	// Optional CHAMBER name.
	if i < len(tokens) && tokens[i].Type == TOK_IDENT {
		// chamberName := tokens[i].Lexeme // currently unused
		i++
	}

	// Expect COLON.
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, executionOutcome{}, fmt.Errorf("CHAMBER: expected COLON after header at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // move past COLON

	bodyStart := i

	// Find matching ENDCHAMBER, respecting nesting.
	depth := 1
	endPos := -1
	for j := i; j < len(tokens); j++ {
		t := tokens[j]
		switch t.Type {
		case TOK_CHAMBER:
			depth++
		case TOK_ENDCHAMBER:
			depth--
			if depth == 0 {
				endPos = j
				goto foundEnd
			}
		}
	}
foundEnd:

	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf("CHAMBER: unmatched ENDCHAMBER for CHAMBER at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// New sigil scope (does not leak back out of the chamber).
	childSigils := cloneSigils(sigils)

	// CHAMBER owns an independent execution view.
	// The enclosing context is never replaced or mutated.
	chamberProgram := freshOwnershipProgram(prog)

	// Execute the chamber body.
	outcome, err := execBlock(chamberProgram, tokens[bodyStart:endPos], childSigils)
	if err != nil {
		return endPos + 1, executionOutcome{}, err
	}

	// Check for entangle leaks.
	if !coreOwnershipComplete(chamberProgram.ownership) {
		return endPos + 1, executionOutcome{}, fmt.Errorf(
			"EPHEMERAL: entangle leak in CHAMBER at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column,
		)
	}

	// Move index to just after ENDCHAMBER (and optional trailing DOT).
	i = endPos + 1
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, outcome, nil
}

// execBlockInScope executes a block using its enclosing lifetime registry.
func execBlockInScope(prog *Program, tokens []Token, sigils sigilTable, ephemeral ephemeralScope) (executionOutcome, error) {
	w := &WorkDecl{
		Name: "BLOCK",
		Body: tokens,
	}

	return execWorkInScope(prog, w, sigils, ephemeral)
}

// execBlock executes a block with an independent lifetime registry.
func execBlock(prog *Program, tokens []Token, sigils sigilTable) (executionOutcome, error) {
	w := &WorkDecl{
		Name: "BLOCK",
		Body: tokens,
	}
	return execOwnedWork(prog, w, sigils)
}

// execBlockWithOmen owns a protected body's lifetime and propagates
// explicit returns, typed OMENs, and ordinary errors separately.
func execBlockWithOmen(prog *Program, tokens []Token, sigils sigilTable) (executionOutcome, *omenError, error) {
	w := &WorkDecl{
		Name: "BLOCK",
		Body: tokens,
	}
	outcome, err := execOwnedWork(prog, w, sigils)
	if err == nil {
		return outcome, nil, nil
	}
	if oe, ok := err.(*omenError); ok {
		return executionOutcome{}, oe, nil
	}
	return executionOutcome{}, nil, err
}

// ---------------- OMEN statements ----------------

// RAISE OMEN "network_failure".
func execRaiseOmen(tokens []Token, i int) (int, error) {
	startTok := tokens[i] // RAISE
	i++

	// Expect OMEN
	if i >= len(tokens) || tokens[i].Type != TOK_OMEN {
		return i, fmt.Errorf("RAISE: expected OMEN after RAISE at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++

	// Expect STRING omen name
	if i >= len(tokens) || tokens[i].Type != TOK_STRING {
		return i, fmt.Errorf("RAISE: expected OMEN name string after OMEN at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	omenName := tokens[i].Lexeme
	i++

	// Skip until DOT / NEWLINE / ENDWORK
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	// Explicitly raised OMENs interrupt execution.
	return i, &omenError{name: omenName}
}

// FALLS_TO_RUIN: <expr>.
// Logs the recovery message and clears all OMENs.
func execFallsToRuin(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i]
	i++ // after FALLS_TO_RUIN

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, fmt.Errorf("FALLS_TO_RUIN: expected COLON after FALLS_TO_RUIN at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // after COLON

	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}

	msg, tainted, err := evalStringExprTainted(prog, tokens[exprStart:i], sigils)
	if err != nil {
		return i, err
	}

	fmt.Println("[SIC RUIN]", redactIfTainted(msg, tainted))
	clearAllOmens(sigils)

	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

// ---------------- OMEN / FALLS_TO_RUIN ----------------
//
// OMEN "network_failure":
//
//	... risky operations ...
//
// FALLS_TO_RUIN:
//
//	... recovery / logging ...
//
// ENDOMEN.
func execOmenBlock(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, executionOutcome, error) {
	startTok := tokens[i] // TOK_OMEN
	i++

	// Expect STRING omen name
	if i >= len(tokens) || tokens[i].Type != TOK_STRING {
		return i, executionOutcome{}, fmt.Errorf(
			"OMEN: expected OMEN name string after OMEN at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column,
		)
	}
	omenName := tokens[i].Lexeme
	i++

	// Optional COLON
	if i < len(tokens) && tokens[i].Type == TOK_COLON {
		i++
	}

	// Body starts here
	bodyStart := i

	// Find FALLS_TO_RUIN (if any) and ENDOMEN, respecting nesting.
	ruinStart := -1
	endPos := -1
	depth := 1

	// Track previous token type so we only treat OMEN at a statement boundary
	// as a nested block, not the OMEN in "RAISE OMEN" or "IF OMEN".
	prevType := TOK_NEWLINE

	for j := i; j < len(tokens); j++ {
		t := tokens[j]

		// Nested OMEN blocks: only when OMEN appears at a statement boundary.
		if t.Type == TOK_OMEN &&
			(prevType == TOK_NEWLINE ||
				prevType == TOK_COLON ||
				prevType == TOK_END ||
				prevType == TOK_ENDWEAVE ||
				prevType == TOK_ENDWORK ||
				prevType == TOK_ENDOMEN ||
				prevType == TOK_ENDCHAMBER ||
				prevType == TOK_ENDALTAR) {
			depth++
			prevType = t.Type
			continue
		}

		// ENDOMEN closes one level of OMEN
		if t.Type == TOK_ENDOMEN {
			depth--
			if depth == 0 {
				endPos = j
				break
			}
			prevType = t.Type
			continue
		}

		// Only notice FALLS_TO_RUIN at the top level of *this* OMEN
		if depth == 1 && t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "FALLS_TO_RUIN") {
			ruinStart = j
		}

		prevType = t.Type
	}

	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf(
			"OMEN: unmatched ENDOMEN for OMEN at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column,
		)
	}

	// The try-body ends at FALLS_TO_RUIN if present, otherwise ENDOMEN.
	tryEnd := endPos
	if ruinStart != -1 {
		tryEnd = ruinStart
	}

	// ------------------------------
	// Option A: mark "inside OMEN try"
	// ONLY while running the protected body.
	// ------------------------------
	if sigils == nil {
		sigils = newSigilTable()
	}
	// Preserve the enclosing OMEN context across nested execution.
	previousOmenContext, hadOmenContext := lookupSigilEntry(sigils, sicOmenTryMetaKey)
	writeSigilEntry(sigils, sicOmenTryMetaKey, "1")

	outcome, raised, err := execBlockWithOmen(prog, tokens[bodyStart:tryEnd], sigils)

	if hadOmenContext {
		writeSigilEntry(sigils, sicOmenTryMetaKey, previousOmenContext)
	} else {
		deleteSigilEntry(sigils, sicOmenTryMetaKey)
	}

	if err != nil {
		return endPos + 1, executionOutcome{}, err
	}

	// A successful return is not an OMEN.
	if outcome.returned {
		return endPos + 1, outcome, nil
	}

	// If no OMEN was raised, skip any FALLS_TO_RUIN block.
	if raised == nil {
		return endPos + 1, executionOutcome{}, nil
	}

	// If a different OMEN was raised, bubble it up.
	if !omenIdentityMatches(raised.name, omenName) {
		return endPos + 1, executionOutcome{}, raised
	}

	// Matching OMEN: completed ordinary mutations remain intact.
	// The protected body's lifetime ledger has already restored
	// or removed its temporary bindings before recovery.

	// Without a recovery handler, propagate the OMEN.
	if ruinStart == -1 {
		return endPos + 1, executionOutcome{}, raised
	}

	// RUIN block starts after "FALLS_TO_RUIN" and optional COLON/NEWLINEs.
	k := ruinStart + 1
	if k < endPos && tokens[k].Type == TOK_COLON {
		k++
	}
	for k < endPos && tokens[k].Type == TOK_NEWLINE {
		k++
	}

	// Recovery inherits the immediately enclosing lifetime owner.
	if outcome, err := execBlockInScope(prog, tokens[k:endPos], sigils, ephemeral); err != nil || outcome.returned {
		return endPos + 1, outcome, err
	}

	return endPos + 1, executionOutcome{}, nil
}

// ---------------- EPHEMERAL block ----------------
//
// EPHEMERAL:
//
//	LET SIGIL SECRET BE "doom".
//	SAY: "Inside ONE_SHOT, SECRET is " + SECRET + ".".
//
// END EPHEMERAL.
func execEphemeralBlock(prog *Program, tokens []Token, i int, sigils sigilTable) (int, executionOutcome, error) {
	startTok := tokens[i] // TOK_EPHEMERAL
	i++                   // after EPHEMERAL

	// Optional COLON
	if i < len(tokens) && tokens[i].Type == TOK_COLON {
		i++
	}

	// Body starts here
	bodyStart := i

	endPos := -1
	depth := 1

	for j := i; j < len(tokens); j++ {
		t := tokens[j]

		// Consume END EPHEMERAL as one closing delimiter.
		if t.Type == TOK_END && j+1 < len(tokens) &&
			tokens[j+1].Type == TOK_EPHEMERAL {
			depth--
			if depth == 0 {
				endPos = j
				break
			}
			j++
			continue
		}

		if t.Type != TOK_EPHEMERAL {
			continue
		}

		// EPHEMERAL SIGIL is a declaration, not a block.
		if j+1 < len(tokens) && tokens[j+1].Type == TOK_SIGIL {
			continue
		}

		// LET may contain EPHEMERAL and INVISIBLE modifiers
		// in either order. Neither modifier opens a block.
		k := j - 1
		for k >= bodyStart && (tokens[k].Type == TOK_INVISIBLE ||
			tokens[k].Type == TOK_EPHEMERAL) {
			k--
		}
		if k >= bodyStart && tokens[k].Type == TOK_LET {
			continue
		}

		// Remaining EPHEMERAL tokens are block openers.
		// Preserve the existing optional-colon syntax.
		depth++
	}

	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf("EPHEMERAL: unmatched END EPHEMERAL for block at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Execute the EPHEMERAL body.
	if outcome, err := execBlock(prog, tokens[bodyStart:endPos], sigils); err != nil || outcome.returned {
		return endPos + 1, outcome, err
	}

	// Skip past "END EPHEMERAL" and optional trailing DOT.
	k := endPos + 2 // skip END + EPHEMERAL
	if k < len(tokens) && tokens[k].Type == TOK_DOT {
		k++
	}
	return k, executionOutcome{}, nil
}

// ---------------- ARCWORK v0.1 ----------------
//
// ARCWORK:
//
//	RAISE SIGIL count BY 1.
//	LOWER SIGIL health BY 5.
//
// ENDARCWORK.
func execArcworkBlock(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i]
	i++ // after ARCWORK

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, fmt.Errorf("ARCWORK: expected COLON after ARCWORK at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // after COLON

	for i < len(tokens) {
		tok := tokens[i]

		if tok.Type == TOK_NEWLINE {
			i++
			continue
		}

		// ENDARCWORK.
		if tok.Type == TOK_IDENT && tok.Lexeme == "ENDARCWORK" {
			i++
			if i < len(tokens) && tokens[i].Type == TOK_DOT {
				i++
			}
			return i, nil
		}

		// RAISE SIGIL ...
		if tok.Type == TOK_RAISE {
			next, err := execArcRaise(prog, tokens, i, sigils)
			if err != nil {
				return next, err
			}
			i = next
			continue
		}

		// LOWER SIGIL ...
		if tok.Type == TOK_IDENT && tok.Lexeme == "LOWER" {
			next, err := execArcLowerWithLifetime(prog.lifetime, tokens, i, sigils)
			if err != nil {
				return next, err
			}
			i = next
			continue
		}

		return i, fmt.Errorf("ARCWORK: unexpected token %s at %s:%d:%d",
			tok.Type, tok.File, tok.Line, tok.Column)
	}

	return i, fmt.Errorf("ARCWORK: missing ENDARCWORK for block starting at %s:%d:%d",
		startTok.File, startTok.Line, startTok.Column)
}

func readArcOperand(tokens []Token, i int, sigils sigilTable) (sicInteger, bool, int, error) {
	if i >= len(tokens) {
		return sicInteger{}, false, i, fmt.Errorf("ARCWORK: missing operand")
	}
	tok := tokens[i]

	switch tok.Type {
	case TOK_NUM:
		v, err := parseInteger(tok.Lexeme)
		if err != nil {
			if err == errIntegerLimit {
				return sicInteger{}, false, i + 1, err
			}
			return sicInteger{}, false, i + 1, fmt.Errorf("ARCWORK: invalid number %q", tok.Lexeme)
		}
		return v, false, i + 1, nil

	case TOK_SIGIL:
		i++
		if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
			return sicInteger{}, false, i, fmt.Errorf("ARCWORK: expected SIGIL name after SIGIL at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}
		name := tokens[i].Lexeme
		v, err := getSigilInt(sigils, name)
		return v, isInvisibleSigil(sigils, name), i + 1, err

	case TOK_IDENT:
		// bare SIGIL name
		name := tok.Lexeme
		v, err := getSigilInt(sigils, name)
		return v, isInvisibleSigil(sigils, name), i + 1, err

	default:
		return sicInteger{}, false, i + 1, fmt.Errorf("ARCWORK: unexpected operand token %s at %s:%d:%d",
			tok.Type, tok.File, tok.Line, tok.Column)
	}
}

// decodeArcRaiseDestination preserves exact INTEGER
// identity while retaining legacy fractional storage.
func decodeArcRaiseDestination(raw string) (exprValue, error) {
	s := strings.TrimSpace(raw)

	if s == "" {
		return makeInteger(integerFromInt64(0)), nil
	}

	n, err := parseInteger(s)
	if err == nil {
		return makeInteger(n), nil
	}

	if err == errIntegerLimit {
		return exprValue{}, err
	}

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return exprValue{}, fmt.Errorf(
			"destination must be numeric",
		)
	}

	return makeFloat(f), nil
}

// addArcRaiseValues uses exact INTEGER arithmetic
// whenever both operands retain INTEGER identity.
// readArcRaiseDestination preserves retained INTEGER identity.
func readArcRaiseDestination(sigils sigilTable, name string) (exprValue, error) {
	if retained, ok := lookupRetainedSigilInteger(sigils, name); ok {
		return makeInteger(retained), nil
	}
	raw, _ := getSigil(sigils, name)
	return decodeArcRaiseDestination(raw)
}

func addArcRaiseValues(cur, amt exprValue) (string, error) {
	if cur.kind == exprInt && amt.kind == exprInt {
		result, err := cur.i.add(amt.i)
		if err != nil {
			return "", err
		}
		return result.String(), nil
	}

	cf, okC := cur.asFloat()
	af, okA := amt.asFloat()

	if (cur.kind == exprInt && !okC) ||
		(amt.kind == exprInt && !okA) {
		return "", fmt.Errorf(
			"INTEGER conversion would lose precision",
		)
	}

	if !okC || !okA {
		return "", fmt.Errorf("amount must be numeric")
	}

	result := cf + af

	// Never cast a legacy float outside the
	// representable int64 interval.
	if result >= -9223372036854775808.0 &&
		result < 9223372036854775808.0 &&
		float64(int64(result)) == result {
		return strconv.FormatInt(int64(result), 10), nil
	}

	return strconv.FormatFloat(result, 'g', -1, 64), nil
}

func execArcRaise(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i] // TOK_RAISE
	i++                   // after RAISE

	// Skip NEWLINEs
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	if i >= len(tokens) {
		return i, fmt.Errorf("RAISE: expected target after RAISE at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Optional leading '$' before name (tolerated)
	if i < len(tokens) && (tokens[i].Type == TOK_DOLLAR || tokens[i].Type == TOK_SIGIL) {
		i++
	}

	// Name must be IDENT
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return i, fmt.Errorf("RAISE: expected SIGIL name after RAISE at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	name := tokens[i].Lexeme
	i++

	// Consume the optional statement separator before
	// entering expression evaluation.
	if i < len(tokens) && tokens[i].Type == TOK_IDENT &&
		strings.EqualFold(tokens[i].Lexeme, "BY") {
		i++
	}

	// Amount expression until DOT/NEWLINE/ENDARCWORK
	exprStart := i
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		!(tokens[i].Type == TOK_IDENT && lexemeIs(tokens[i], "ENDARCWORK")) {
		i++
	}
	if exprStart == i {
		return i, fmt.Errorf("RAISE: expected amount after SIGIL %s at %s:%d:%d",
			name, startTok.File, startTok.Line, startTok.Column)
	}

	if err := prog.lifetime.err(); err != nil {
		return i, err
	}

	// Evaluate amount using existing expression parser (normalized)
	amtTokens := normalizeExprTokens(tokens[exprStart:i])
	idx := 0
	amtVal, err := parseOrWithPolicy(prog, amtTokens, &idx, sigils, exprPolicyExactInteger)
	if err != nil {
		return i, err
	}

	// Evaluate and validate before committing.
	curVal, err := readArcRaiseDestination(sigils, name)
	if err != nil {
		return i, fmt.Errorf(
			"RAISE: destination SIGIL %s: %w", name, err,
		)
	}

	if curVal.kind == exprInt && amtVal.kind == exprInt {
		result, err := curVal.i.add(amtVal.i)
		if err != nil {
			return i, fmt.Errorf(
				"RAISE: SIGIL %s: %w", name, err,
			)
		}
		retained := valueFromInteger(result)
		if err := publishComputedMutation(prog.lifetime, sigils, name, sigilEntry{canonical: &retained}, amtVal.tainted); err != nil {
			return i, err
		}
	} else {
		result, err := addArcRaiseValues(curVal, amtVal)
		if err != nil {
			return i, fmt.Errorf(
				"RAISE: SIGIL %s: %w", name, err,
			)
		}
		if err := publishComputedMutation(prog.lifetime, sigils, name, sigilEntry{raw: result}, amtVal.tainted); err != nil {
			return i, err
		}
	}

	// Optional DOT
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}

	return i, nil
}

func execArcLower(tokens []Token, i int, sigils sigilTable) (int, error) {
	return execArcLowerWithLifetime(executionLifetime{}, tokens, i, sigils)
}

func execArcLowerWithLifetime(lifetime executionLifetime, tokens []Token, i int, sigils sigilTable) (int, error) {
	if err := lifetime.err(); err != nil {
		return i, err
	}
	startTok := tokens[i]
	i++ // after LOWER

	// Expect SIGIL
	if i >= len(tokens) || tokens[i].Type != TOK_SIGIL {
		return i, fmt.Errorf("ARCWORK LOWER: expected SIGIL after LOWER at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++

	// SIGIL name
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return i, fmt.Errorf("ARCWORK LOWER: expected SIGIL name after SIGIL at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	name := tokens[i].Lexeme
	i++

	// BY
	if i >= len(tokens) || tokens[i].Type != TOK_IDENT || tokens[i].Lexeme != "BY" {
		return i, fmt.Errorf("ARCWORK LOWER: expected BY after SIGIL %s at %s:%d:%d",
			name, tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
	}
	i++

	delta, tainted, next, err := readArcOperand(tokens, i, sigils)
	if err != nil {
		return next, err
	}
	i = next

	cur, err := getSigilInt(sigils, name)
	if err != nil {
		return i, err
	}
	result, err := cur.sub(delta)
	if err != nil {
		return i, err
	}
	retained := valueFromInteger(result)
	if err := publishComputedMutation(lifetime, sigils, name, sigilEntry{canonical: &retained}, tainted); err != nil {
		return i, err
	}

	// consume until DOT / NEWLINE / ENDWORK
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

// ---------------- WEAVE ----------------
//
// WEAVE:
//
//	SUMMON WORK Alpha WITH SIGIL "one".
//	SUMMON WORK Beta  WITH SIGIL "two".
//
// ENDWEAVE.
func execWeaveBlock(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i]
	i++ // after WEAVE

	// Expect COLON
	if i >= len(tokens) || tokens[i].Type != TOK_COLON {
		return i, fmt.Errorf("WEAVE: expected COLON after WEAVE at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++ // after COLON

	for i < len(tokens) {
		if err := prog.lifetime.err(); err != nil {
			return i, err
		}

		tok := tokens[i]

		if tok.Type == TOK_NEWLINE {
			i++
			continue
		}

		if tok.Type == TOK_ENDWEAVE {
			i++
			if i < len(tokens) && tokens[i].Type == TOK_DOT {
				i++
			}
			return i, nil
		}

		if tok.Type == TOK_SUMMON {
			next, err := execSummonStmt(prog, tokens, i, sigils)
			if err != nil {
				return next, err
			}
			i = next
			continue
		}

		return i, fmt.Errorf("WEAVE: unexpected token %s at %s:%d:%d",
			tok.Type, tok.File, tok.Line, tok.Column)
	}

	return i, fmt.Errorf("WEAVE: missing ENDWEAVE for block starting at %s:%d:%d",
		startTok.File, startTok.Line, startTok.Column)
}

// ---------------- CHOIR ----------------
//
// CHOIR:
//
//	SUMMON WORK A WITH SIGIL "x".
//	SUMMON WORK B WITH SIGIL "y".
//
// ENDCHOIR.
//
// Semantics (v0.4):
// - Each SUMMON runs in parallel, bounded by a worker pool.
// - Each task receives an isolated sigil environment (clone).
// - First error is returned after all tasks complete.
func execChoirBlock(prog *Program, tokens []Token, i int, sigils sigilTable, ephemeral ephemeralScope) (int, executionOutcome, error) {
	startTok := tokens[i] // TOK_CHOIR
	i++                   // after CHOIR

	// Optional modifier: INVISIBLE
	// Meaning: tasks inherit invisible sigils too (explicit opt-in).
	inheritInvisible := false
	if i < len(tokens) && (tokens[i].Type == TOK_INVISIBLE ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "INVISIBLE"))) {
		inheritInvisible = true
		i++
	}

	// Optional: SEAL <value> (default seal for SUMMONs in this CHOIR)
	choirSealVal := ""
	choirHasSeal := false

	if i < len(tokens) && (tokens[i].Type == TOK_SEAL ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SEAL"))) {

		i++ // consume SEAL

		// allow newlines between SEAL and value
		for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
			i++
		}
		if i >= len(tokens) {
			return i, executionOutcome{}, fmt.Errorf("CHOIR: missing SEAL value at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}

		switch tokens[i].Type {
		case TOK_STRING:
			choirSealVal = tokens[i].Lexeme
			i++
		case TOK_IDENT:
			// treat IDENT as sigil lookup (same convention as SUMMON)
			choirSealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++
		case TOK_SIGIL:
			i++
			if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
				return i, executionOutcome{}, fmt.Errorf("CHOIR: expected SIGIL name after SEAL SIGIL at %s:%d:%d",
					tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
			}
			choirSealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++
		default:
			return i, executionOutcome{}, fmt.Errorf("CHOIR: invalid SEAL value token %s at %s:%d:%d",
				tokens[i].Type, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}

		choirHasSeal = true
	}

	// Optional colon: "CHOIR:" vs "CHOIR"
	if i < len(tokens) && tokens[i].Type == TOK_COLON {
		i++
	}

	// Skip leading newlines
	for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
		i++
	}

	// Find ENDCHOIR
	endPos := -1
	for j := i; j < len(tokens); j++ {
		t := tokens[j]
		if t.Type == TOK_ENDCHOIR ||
			(t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "ENDCHOIR")) {
			endPos = j
			break
		}
	}
	if endPos == -1 {
		return i, executionOutcome{}, fmt.Errorf("CHOIR: missing ENDCHOIR for block starting at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Locate optional BIND_CHANT within CHOIR body.
	// It is an IDENT keyword: BIND_CHANT (optionally with ':')
	bindPos := -1
	for j := i; j < endPos; j++ {
		t := tokens[j]
		if t.Type == TOK_IDENT && strings.EqualFold(t.Lexeme, "BIND_CHANT") {
			bindPos = j
			break
		}
	}

	// Summon phase ends at bindPos if present, else endPos
	summonEnd := endPos
	if bindPos != -1 {
		summonEnd = bindPos
	}

	// Collect starting indices of SUMMON statements inside CHOIR summon-phase.
	var starts []int
	j := i
	for j < summonEnd {
		tok := tokens[j]

		if tok.Type == TOK_NEWLINE {
			j++
			continue
		}

		// ENDCHOIR terminates the body — not a statement
		if tok.Type == TOK_ENDCHOIR ||
			(tok.Type == TOK_IDENT && strings.EqualFold(tok.Lexeme, "ENDCHOIR")) {
			break
		}

		if tok.Type != TOK_SUMMON {
			return j, executionOutcome{}, fmt.Errorf(
				"CHOIR: only SUMMON statements are allowed before BIND_CHANT (got %s) at %s:%d:%d",
				tok.Type, tok.File, tok.Line, tok.Column,
			)
		}

		stmtStart := j
		starts = append(starts, stmtStart)

		// Walk to end of this statement: DOT / NEWLINE / BIND_CHANT / ENDCHOIR
		for j < summonEnd &&
			tokens[j].Type != TOK_DOT &&
			tokens[j].Type != TOK_NEWLINE {
			j++
		}
		if j < summonEnd && tokens[j].Type == TOK_DOT {
			j++
		}

		// Skip blank lines
		for j < summonEnd && tokens[j].Type == TOK_NEWLINE {
			j++
		}
	}

	if err := prog.lifetime.err(); err != nil {
		return endPos + 1, executionOutcome{}, err
	}

	// ---- SNAPSHOT ONCE (determinism) ----
	// baseSnapshot is what every task sees (then each gets its own copy).
	baseSnapshot := newSigilTable()
	if inheritInvisible {
		// Copy everything including invisibility meta markers.
		copySigilEntries(baseSnapshot, sigils)
	} else {
		// Default: only visible sigils.
		cloneVisibleSigils(baseSnapshot, sigils)
	}

	// CHOIR default SEAL is explicitly delegated authority. It is
	// presented directly to each top-level CHOIR SUMMON and is never
	// placed in SIGIL storage, so it cannot be fabricated by a
	// binding nor inherited by nested invocations.
	choirAuthority := noInvocationAuthority
	if choirHasSeal {
		choirAuthority = presentedSeal(choirSealVal)
	}

	// If no SUMMONs, we still might have a BIND_CHANT to run.
	if len(starts) > 0 {

		results := make([]error, len(starts))

		runIndexedUndertakings(
			len(starts),
			choirWorkerCount(sigils),
			func(index int) {
				if err := prog.lifetime.err(); err != nil {
					results[index] = err
					return
				}

				taskSigils := newSigilTableWithCapacity(
					countSigilEntries(baseSnapshot) + 8,
				)

				copySigilEntries(
					taskSigils, baseSnapshot,
				)

				_, err := execSummonStmtWith(
					freshOwnershipProgram(prog),
					tokens,
					starts[index],
					taskSigils,
					choirAuthority,
				)

				results[index] = err
			},
		)

		// All workers have completed before cancellation
		// or an ordinary failure is propagated.
		if err := prog.lifetime.err(); err != nil {
			return endPos + 1, executionOutcome{}, err
		}

		// Deterministic error: first failing SUMMON in source order.
		for _, err := range results {
			if err != nil {
				k := endPos + 1
				if k < len(tokens) && tokens[k].Type == TOK_DOT {
					k++
				}
				return k, executionOutcome{}, err
			}
		}
	}

	if err := prog.lifetime.err(); err != nil {
		return endPos + 1, executionOutcome{}, err
	}

	// If there's a BIND_CHANT block, run it now (in parent sigil env)
	if bindPos != -1 {
		k := bindPos + 1

		// Optional colon after BIND_CHANT
		if k < endPos && tokens[k].Type == TOK_COLON {
			k++
		}

		// Skip leading newlines
		for k < endPos && tokens[k].Type == TOK_NEWLINE {
			k++
		}

		// Execute statements until ENDCHOIR
		if k < endPos {
			if outcome, err := execBlockInScope(prog, tokens[k:endPos], sigils, ephemeral); err != nil || outcome.returned {
				after := endPos + 1
				if after < len(tokens) && tokens[after].Type == TOK_DOT {
					after++
				}
				return after, outcome, err
			}
		}
	}

	// Resume after ENDCHOIR (and optional DOT)
	k := endPos + 1
	if k < len(tokens) && tokens[k].Type == TOK_DOT {
		k++
	}
	return k, executionOutcome{}, nil
}

// choirWorkerCount reads a SIGIL override, else uses runtime default.
// Suggested: SIGIL CHOIR_WORKERS BE 4.
func choirWorkerCount(sigils sigilTable) int {
	raw, ok := lookupSigilEntry(sigils, "CHOIR_WORKERS")
	if !ok || strings.TrimSpace(raw) == "" {
		// Default: a sane small number for edge devices (phone).
		// You can later switch to runtime.NumCPU().
		return 4
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 4
	}
	return n
}

// ---------------- ALTAR / ROUTE Canticle ----------------
//
// ALTAR my_server AT PORT 15080:
//
//	ROUTE GET "/hello" TO WORK HELLO.
//
// ENDALTAR.
//
// ALTAR AT :15080:
//
//	ROUTE GET "/hello" TO WORK HELLO.
//	ROUTE GET "/ok"    TO SEND BACK "OK".
//	ROUTE GET "/sum"   TO SEND BACK "1 + 2 * 3".
//
// ENDALTAR.
//
// v1 semantics:
// - Start (or reuse) an HTTP server at given addr.
// - Register each ROUTE inside this ALTAR block.
// execAltarBlock executes an ALTAR block.
//
// Supported header forms (all equivalent):
//
//	ALTAR AT :15081 SEAL "altar_key":
//	ALTAR AT :15081 SEALED SEAL "altar_key":
//	ALTAR AT :15081:
//	    SEAL "altar_key"
//	    ROUTE ...
//	ALTAR AT :15081:
//	    SEALED SEAL "altar_key"
//	    ROUTE ...
//
// Rules:
//   - SEAL/SEALED are header-only. If seen in the body, fail loudly.
//   - First bind may set a seal (if provided). Subsequent ALTAR blocks must
//     present matching SEAL to modify routes once sealed.
func execAltarBlock(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	startTok := tokens[i] // TOK_ALTAR
	i++

	skipNewlines := func() {
		for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
			i++
		}
	}

	// Expect: AT
	if i >= len(tokens) || tokens[i].Type != TOK_AT {
		return i, fmt.Errorf("ALTAR: expected AT after ALTAR at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}
	i++

	// ---------- parse address after AT ----------
	if i >= len(tokens) {
		return i, fmt.Errorf("ALTAR: expected port or address after AT")
	}

	var addr string
	tok := tokens[i]

	switch tok.Type {
	case TOK_STRING:
		addr = tok.Lexeme
		i++

	case TOK_COLON:
		if i+1 >= len(tokens) || tokens[i+1].Type != TOK_NUM {
			return i, fmt.Errorf("ALTAR: expected numeric port after ':' at %s:%d:%d",
				tok.File, tok.Line, tok.Column)
		}
		addr = ":" + tokens[i+1].Lexeme
		i += 2

	case TOK_NUM:
		addr = ":" + tok.Lexeme
		i++

	default:
		return i, fmt.Errorf("ALTAR: invalid address token %s at %s:%d:%d",
			tok.Type, tok.File, tok.Line, tok.Column)
	}

	// ------------------------------------------------------------
	// Parse SEAL/SEALED in TWO possible places:
	//   (A) Inline header: ALTAR AT :15081 SEAL "k":
	//   (B) Prelude lines: ALTAR AT :15081:
	//          SEAL "k".
	//          ROUTE ...
	//
	// We collect header modifiers until we reach ROUTE/ENDALTAR.
	// ------------------------------------------------------------

	sealVal := ""
	hasSeal := false
	declaredSealed := false

	parseSealValue := func() error {
		// assumes current token is SEAL or IDENT "SEAL"
		i++ // consume SEAL
		hasSeal = true

		skipNewlines()

		if i >= len(tokens) {
			return fmt.Errorf("ALTAR: missing SEAL value at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}

		switch tokens[i].Type {
		case TOK_STRING:
			sealVal = tokens[i].Lexeme
			i++

		case TOK_IDENT:
			// treat IDENT as sigil lookup
			sealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++

		case TOK_SIGIL:
			i++
			if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
				return fmt.Errorf("ALTAR: expected SIGIL name after SEAL SIGIL at %s:%d:%d",
					tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
			}
			sealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++

		default:
			return fmt.Errorf("ALTAR: invalid SEAL value token %s at %s:%d:%d",
				tokens[i].Type, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}

		// optional ":" or "." after seal line/value (be forgiving)
		skipNewlines()
		if i < len(tokens) && (tokens[i].Type == TOK_COLON || tokens[i].Type == TOK_DOT) {
			i++
		}

		return nil
	}

	// Optional inline header modifiers (before the first header colon)
	skipNewlines()

	// inline: optional SEALED
	if i < len(tokens) && tokens[i].Type == TOK_SEALED {
		declaredSealed = true
		i++
		skipNewlines()
	}

	// inline: optional SEAL ...
	if i < len(tokens) && (tokens[i].Type == TOK_SEAL ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SEAL"))) {
		if err := parseSealValue(); err != nil {
			return i, err
		}
	}

	// Optional colon that begins the ALTAR block header/body
	skipNewlines()
	if i < len(tokens) && tokens[i].Type == TOK_COLON {
		i++
	}

	// Prelude header lines INSIDE the block, before first ROUTE/ENDALTAR:
	//   SEALED
	//   SEAL "x"
	// are allowed here.
	for {
		skipNewlines()
		if i >= len(tokens) {
			break
		}

		// stop when body begins for real
		if tokens[i].Type == TOK_ROUTE || tokens[i].Type == TOK_ENDALTAR {
			break
		}

		// SEALED line
		if tokens[i].Type == TOK_SEALED || (tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SEALED")) {
			declaredSealed = true
			i++
			// optional ":" or "." after SEALED line
			skipNewlines()
			if i < len(tokens) && (tokens[i].Type == TOK_COLON || tokens[i].Type == TOK_DOT) {
				i++
			}
			continue
		}

		// SEAL line
		if tokens[i].Type == TOK_SEAL || (tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SEAL")) {
			if err := parseSealValue(); err != nil {
				return i, err
			}
			continue
		}

		// If it's neither ROUTE/ENDALTAR nor a header modifier, that's a hard error.
		return i, fmt.Errorf("ALTAR: expected SEALED, SEAL, ROUTE, or ENDALTAR, got %s at %s:%d:%d",
			tokens[i].Type, tokens[i].File, tokens[i].Line, tokens[i].Column)
	}
	// If they wrote SEALED but forgot SEAL
	if declaredSealed && !hasSeal {
		return i, fmt.Errorf("ALTAR: SEALED requires SEAL <value> at %s:%d:%d",
			startTok.File, startTok.Line, startTok.Column)
	}

	// Activation is reported after successful publication.

	// Preserve legacy singleton ownership while
	// keeping a fresh service private until success.
	altarMu.Lock()
	defer altarMu.Unlock()

	srv := globalAltar
	fresh := srv == nil

	if fresh {
		srv = &altarServer{
			addr:       addr,
			mux:        http.NewServeMux(),
			registered: make(map[string]bool),
		}

		if hasSeal && strings.TrimSpace(sealVal) != "" {
			srv.seal = sealVal
		}
	} else if srv.addr != addr {
		return i, fmt.Errorf(
			"ALTAR: server already bound to %s, cannot rebind to %s",
			srv.addr, addr,
		)
	}

	if srv.seal != "" {
		if !hasSeal || sealVal != srv.seal {
			return i, &omenError{name: "sealed_altar"}
		}
	}

	var pending []altarRoute

	// ---------- parse ROUTE statements ----------
	for i < len(tokens) {
		tok := tokens[i]

		if tok.Type == TOK_NEWLINE {
			i++
			continue
		}

		// If someone tries to put SEAL/SEALED after routes begin, fail loudly.
		if tok.Type == TOK_SEAL || (tok.Type == TOK_IDENT && strings.EqualFold(tok.Lexeme, "SEAL")) {
			return i, &omenError{name: "altar_seal_in_body"}
		}

		if tok.Type == TOK_ENDALTAR {
			i++

			if i < len(tokens) &&
				tokens[i].Type == TOK_DOT {
				i++
			}

			if err := srv.publishAltarRoutes(
				pending,
			); err != nil {
				return i, err
			}

			if fresh {
				globalAltar = srv
			}

			fmt.Printf(
				"[SIC ALTAR] ALTAR active at %s.\n",
				addr,
			)

			return i, nil
		}

		if tok.Type != TOK_ROUTE {
			return i, fmt.Errorf("ALTAR: expected ROUTE or ENDALTAR, got %s at %s:%d:%d",
				tok.Type, tok.File, tok.Line, tok.Column)
		}
		i++ // after ROUTE

		// HTTP method
		if i >= len(tokens) ||
			!((tokens[i].Type == TOK_GET) ||
				(tokens[i].Type == TOK_POST) ||
				(tokens[i].Type == TOK_PUT) ||
				(tokens[i].Type == TOK_DELETE)) {
			return i, fmt.Errorf("ALTAR: expected HTTP method after ROUTE at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}
		method := strings.ToUpper(tokens[i].Lexeme)
		i++

		// Path
		if i >= len(tokens) {
			return i, fmt.Errorf("ALTAR: missing path after method %s at %s:%d:%d",
				method, tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}

		var path string

		switch tokens[i].Type {
		case TOK_STRING:
			// Allow: ROUTE GET "/hello/world" TO ...
			path = tokens[i].Lexeme
			i++

		case TOK_IDENT:
			// Allow: ROUTE GET /hello (if lexer ever produces "/hello" as IDENT)
			path = tokens[i].Lexeme
			i++

		case TOK_SLASH:
			// Allow: ROUTE GET / hello / world TO ...
			// Build a path out of alternating "/" + IDENT pieces.
			path = "/"
			i++

			// Optional first segment after leading slash
			if i < len(tokens) && tokens[i].Type == TOK_IDENT {
				path += tokens[i].Lexeme
				i++
			}

			for i < len(tokens) && tokens[i].Type == TOK_SLASH {
				path += "/"
				i++
				if i < len(tokens) && tokens[i].Type == TOK_IDENT {
					path += tokens[i].Lexeme
					i++
				}
			}

		default:
			return i, fmt.Errorf("ALTAR: invalid path token %s at %s:%d:%d",
				tokens[i].Type, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}

		// Expect IDENT "TO"
		if i >= len(tokens) {
			return i, fmt.Errorf(
				"ALTAR: missing TO after ROUTE %s %s",
				method, path,
			)
		}
		if !(tokens[i].Type == TOK_IDENT &&
			strings.EqualFold(tokens[i].Lexeme, "TO")) {
			return i, fmt.Errorf("ALTAR: expected TO after ROUTE %s %s at %s:%d:%d",
				method, path, tokens[i].File, tokens[i].Line, tokens[i].Column)
		}
		i++ // after TO

		if i >= len(tokens) {
			return i, fmt.Errorf("ALTAR: expected WORK or SEND after TO at %s:%d:%d",
				tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
		}

		// 1) ROUTE ... TO WORK <handler>.
		if tokens[i].Type == TOK_WORK {
			i++
			if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
				return i, fmt.Errorf("ALTAR: expected WORK name after WORK at %s:%d:%d",
					tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column)
			}
			handlerName := tokens[i].Lexeme
			i++

			if i < len(tokens) && tokens[i].Type == TOK_DOT {
				i++
			}

			// Stage mapped WORK invocation.

			pth := path
			h := handlerName
			parent := sigils

			pending = append(pending, altarRoute{
				method: method,
				path:   pth,
				handler: func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					work := findWork(prog, h)
					if work == nil {
						http.Error(w, "handler not found", http.StatusNotFound)
						return
					}

					requestProgram, cancel :=
						newAltarExecutionProgram(prog, r)
					defer cancel()

					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					child := newAltarRequestEnvironment(parent, r)

					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					outcome, err := execOwnedWork(
						requestProgram,
						work,
						child,
					)
					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, err,
					) {
						return
					}

					if err != nil {
						http.Error(w, "internal error", http.StatusInternalServerError)
						return
					}
					if rejectUnqualifiedAltarResponse(
						w, child,
					) {
						return
					}

					body := pickResponseBodyDeferred(func() string {
						if !outcome.returned {
							return "OK"
						}
						return outcome.text()
					}, child)
					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					deliverGovernedAltarResponse(
						w, r, requestProgram.lifetime,
						body, child,
					)
				},
			})
			continue
		}

		// 2) ROUTE ... TO SEND BACK <expr>.
		if tokens[i].Type == TOK_SEND {
			i++

			for i < len(tokens) && tokens[i].Type == TOK_NEWLINE {
				i++
			}

			if i < len(tokens) && strings.EqualFold(tokens[i].Lexeme, "BACK") {
				i++
				if i < len(tokens) && tokens[i].Type == TOK_COLON {
					i++
				}
			}

			exprStart := i
			for i < len(tokens) &&
				tokens[i].Type != TOK_DOT &&
				tokens[i].Type != TOK_NEWLINE &&
				tokens[i].Type != TOK_ENDALTAR {
				i++
			}
			exprEnd := i

			exprTokens := make([]Token, exprEnd-exprStart)
			copy(exprTokens, tokens[exprStart:exprEnd])

			if i < len(tokens) && tokens[i].Type == TOK_DOT {
				i++
			}

			// Stage inline response invocation.

			pth := path
			exprCopy := exprTokens
			parent := sigils

			pending = append(pending, altarRoute{
				method: method,
				path:   pth,
				handler: func(
					w http.ResponseWriter,
					r *http.Request,
				) {

					requestProgram, cancel :=
						newAltarExecutionProgram(prog, r)
					defer cancel()

					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					child := newAltarRequestEnvironment(parent, r)

					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					val, tainted, err := evalStringExprTainted(
						requestProgram,
						exprCopy,
						child,
					)
					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, err,
					) {
						return
					}

					if err != nil {
						http.Error(w, "internal error", http.StatusInternalServerError)
						return
					}
					if rejectUnqualifiedAltarResponse(
						w, child,
					) {
						return
					}

					val = pickResponseBody(redactIfTainted(val, tainted), child)
					if altarLifetimeTerminated(
						w, r, requestProgram.lifetime, nil,
					) {
						return
					}

					deliverGovernedAltarResponse(
						w, r, requestProgram.lifetime,
						val, child,
					)
				},
			})
			continue
		}

		return i, fmt.Errorf("ALTAR: expected WORK or SEND after TO at %s:%d:%d",
			tokens[i].File, tokens[i].Line, tokens[i].Column)
	}

	return i, fmt.Errorf("ALTAR: missing ENDALTAR for block starting at %s:%d:%d",
		startTok.File, startTok.Line, startTok.Column)
}

// SUMMON as a statement: ignore the returned value, keep side-effects.
// Also consume trailing '.' or newline so WEAVE doesn't see stray tokens.
func execSummonStmt(prog *Program, tokens []Token, i int, sigils sigilTable) (int, error) {
	return execSummonStmtWith(prog, tokens, i, sigils, noInvocationAuthority)
}

// execSummonStmtWith executes a SUMMON statement with optional
// delegated authority (the CHOIR default SEAL). An explicit SEAL
// clause on the SUMMON takes precedence over delegation.
func execSummonStmtWith(prog *Program, tokens []Token, i int, sigils sigilTable, delegated invocationAuthority) (int, error) {
	_, consumed, err := evalSummonOutcomeWith(prog, tokens, i, sigils, delegated)
	if err != nil {
		return i + consumed, err
	}
	i += consumed

	// Consume any trailing junk up to DOT / NEWLINE / ENDWEAVE / ENDWORK
	for i < len(tokens) &&
		tokens[i].Type != TOK_DOT &&
		tokens[i].Type != TOK_NEWLINE &&
		tokens[i].Type != TOK_ENDWEAVE &&
		tokens[i].Type != TOK_ENDWORK {
		i++
	}
	if i < len(tokens) && tokens[i].Type == TOK_DOT {
		i++
	}
	return i, nil
}

// ---------------- Expression evaluation (strings + SUMMON) ----------------

// SUMMON expression:
//
//	SUMMON WORK GREETING WITH SIGIL "World"
//
// evalSummonExpr preserves the established textual expression
// interface while the invocation mechanism retains its outcome.
func evalSummonExpr(prog *Program, tokens []Token, start int, sigils sigilTable) (string, int, error) {
	outcome, consumed, err := evalSummonOutcome(prog, tokens, start, sigils)
	if err != nil {
		return "", consumed, err
	}
	if !outcome.returned {
		return "", consumed, nil
	}
	return outcome.text(), consumed, nil
}

// evalSummonOutcome executes an isolated invocation and preserves
// its validated return representation after lifetime cleanup.
func evalSummonOutcome(prog *Program, tokens []Token, start int, sigils sigilTable) (executionOutcome, int, error) {
	return evalSummonOutcomeWith(prog, tokens, start, sigils, noInvocationAuthority)
}

func evalSummonOutcomeWith(prog *Program, tokens []Token, start int, sigils sigilTable, delegated invocationAuthority) (executionOutcome, int, error) {
	if err := prog.lifetime.err(); err != nil {
		return executionOutcome{}, 0, err
	}

	i := start // tokens[i] is TOK_SUMMON

	i++
	if i >= len(tokens) || tokens[i].Type != TOK_WORK {
		return executionOutcome{}, 0, fmt.Errorf(
			"SUMMON: expected WORK after SUMMON at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column,
		)
	}
	i++

	if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
		return executionOutcome{}, 0, fmt.Errorf(
			"SUMMON: expected WORK name after WORK at %s:%d:%d",
			tokens[i-1].File, tokens[i-1].Line, tokens[i-1].Column,
		)
	}
	targetName := tokens[i].Lexeme
	i++

	argEntry := sigilEntry{}
	argFromSigil := ""       // if the arg was IDENT, track which sigil name
	argWasInvisible := false // if argFromSigil was invisible, propagate invisibility

	sealVal := ""
	hasSeal := false

	// Optional: WITH SIGIL <arg>
	if i < len(tokens) && tokens[i].Type == TOK_WITH {
		i++
		if i < len(tokens) && tokens[i].Type == TOK_SIGIL {
			i++
		}

		if i >= len(tokens) {
			return executionOutcome{}, 0, fmt.Errorf("SUMMON: missing argument after WITH")
		}

		switch tokens[i].Type {
		case TOK_STRING:
			argEntry = sigilEntry{raw: tokens[i].Lexeme}
			i++

		case TOK_IDENT:
			// Treat as sigil name (explicit reference = intentional)
			argFromSigil = tokens[i].Lexeme
			binding := captureSigilBinding(sigils, argFromSigil)
			argEntry = binding.entry
			argWasInvisible = binding.hadInvisible
			i++

		case TOK_UNUSED:
			argEntry = sigilEntry{}
			i++

		default:
			return executionOutcome{}, 0, fmt.Errorf(
				"SUMMON: unsupported argument token %s at %s:%d:%d",
				tokens[i].Type, tokens[i].File, tokens[i].Line, tokens[i].Column,
			)
		}
	}

	target := findWork(prog, targetName)
	if target == nil {
		return executionOutcome{}, 0, fmt.Errorf("SUMMON: WORK %s not found", targetName)
	}

	// If SUMMON didn't specify SEAL explicitly, allow the CHOIR
	// default seal, which arrives only as delegated authority.
	if !hasSeal && delegated.present && strings.TrimSpace(delegated.seal) != "" {
		sealVal = delegated.seal
		hasSeal = true
	}

	// Optional: SEAL <value>
	if i < len(tokens) && (tokens[i].Type == TOK_SEAL ||
		(tokens[i].Type == TOK_IDENT && strings.EqualFold(tokens[i].Lexeme, "SEAL"))) {

		i++
		hasSeal = true

		if i >= len(tokens) {
			return executionOutcome{}, 0, fmt.Errorf("SUMMON: missing SEAL value")
		}

		switch tokens[i].Type {
		case TOK_STRING:
			sealVal = tokens[i].Lexeme
			i++

		case TOK_IDENT:
			sealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++

		case TOK_SIGIL:
			i++
			if i >= len(tokens) || tokens[i].Type != TOK_IDENT {
				return executionOutcome{}, 0, fmt.Errorf("SUMMON: expected SIGIL name after SEAL SIGIL")
			}
			sealVal, _ = getSigil(sigils, tokens[i].Lexeme)
			i++

		default:
			return executionOutcome{}, 0, fmt.Errorf("SUMMON: invalid SEAL value token %s", tokens[i].Type)
		}
	}

	// Authority is the explicitly presented seal only. It is not
	// stored in the child environment.
	authority := noInvocationAuthority
	if hasSeal {
		authority = presentedSeal(sealVal)
	}

	// ✅ ENFORCE SEALED WORKS BEFORE RUNNING THEM
	// Missing or wrong seal => raise OMEN and do not execute target.
	//
	// This pre-check exists so a rejected SUMMON reports how many
	// tokens it consumed, as before. It is not the authority
	// boundary: execAuthorizedWork re-verifies independently.
	if !sealAuthorizes(target, authority) {
		consumed := i - start
		return executionOutcome{}, consumed, &omenError{name: sicOmenSealedWork}
	}

	// Build child environment:
	// - inherit only VISIBLE sigils by default
	// - transfer the argument representation to the first param
	childSigils := newVisibleSigilSnapshot(sigils)

	// If the callee expects a first parameter, bind it.
	if len(target.SigilParams) > 0 {
		param := target.SigilParams[0]
		// Preserve protection on explicitly transferred invisible arguments.
		// Parameter binding transfers representation,
		// not external response authority.
		bindInvocationParameter(
			childSigils, param, argEntry,
			argFromSigil != "" && argWasInvisible,
		)
	}

	outcome, err := execAuthorizedWork(prog, target, childSigils, authority)
	if err != nil {
		return executionOutcome{}, 0, err
	}
	if err := prog.lifetime.err(); err != nil {
		return executionOutcome{}, 0, err
	}

	consumed := i - start
	return outcome, consumed, nil
}

func evalExpr(prog *Program, tokens []Token, i int, sigils sigilTable) (string, int, error) {
	start := i

	// ---- Parse left operand ----
	leftTok := tokens[i]
	var leftVal string

	switch leftTok.Type {
	case TOK_IDENT:
		v, ok := lookupSigilEntry(sigils, leftTok.Lexeme)
		if !ok {
			return "", 0, fmt.Errorf("unknown SIGIL %s at %s:%d:%d",
				leftTok.Lexeme, leftTok.File, leftTok.Line, leftTok.Column)
		}
		leftVal = v
		i++

	case TOK_STRING:
		leftVal = leftTok.Lexeme
		i++

	case TOK_NUM:
		leftVal = leftTok.Lexeme
		i++

	default:
		return "", 0, fmt.Errorf("unexpected %s in expr at %s:%d:%d",
			leftTok.Type, leftTok.File, leftTok.Line, leftTok.Column)
	}

	// ---- Check if there's an operator ----
	if i >= len(tokens) || tokens[i].Type != TOK_PLUS {
		// Single value expression
		return leftVal, i - start, nil
	}

	// We saw a +
	i++ // consume +

	// ---- Parse right operand ----
	if i >= len(tokens) {
		return "", 0, fmt.Errorf("expected right operand after +")
	}

	rightTok := tokens[i]
	var rightVal string

	switch rightTok.Type {
	case TOK_IDENT:
		v, ok := lookupSigilEntry(sigils, rightTok.Lexeme)
		if !ok {
			return "", 0, fmt.Errorf("unknown SIGIL %s", rightTok.Lexeme)
		}
		rightVal = v
		i++

	case TOK_STRING:
		rightVal = rightTok.Lexeme
		i++

	case TOK_NUM:
		rightVal = rightTok.Lexeme
		i++

	default:
		return "", 0, fmt.Errorf("unexpected %s after +", rightTok.Type)
	}

	// ---- Evaluate the expression ----

	// Try numeric addition first
	if lv, err1 := strconv.Atoi(leftVal); err1 == nil {
		if rv, err2 := strconv.Atoi(rightVal); err2 == nil {
			return fmt.Sprintf("%d", lv+rv), i - start, nil
		}
	}

	// Otherwise: string concatenation
	return leftVal + rightVal, i - start, nil
}
