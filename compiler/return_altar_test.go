package compiler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Register real SIC routes without starting a network listener.
func registerReturnAltar(
	t *testing.T,
	routes string,
	works string,
	parent sigilTable,
	frames ...map[string]bool,
) *http.ServeMux {
	t.Helper()

	const addr = "127.0.0.1:0"

	altarMu.Lock()
	previous := globalAltar

	srv := &altarServer{
		addr:       addr,
		mux:        http.NewServeMux(),
		registered: make(map[string]bool),
		started:    true,
	}

	globalAltar = srv
	altarMu.Unlock()

	t.Cleanup(func() {
		altarMu.Lock()
		globalAltar = previous
		altarMu.Unlock()
	})

	src := `LANGUAGE "SIC 1.0".
SCROLL return_altar_test
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    ALTAR AT "` + addr + `":
` + routes + `
    ENDALTAR.
ENDWORK.

` + works

	lx := NewLexer(src, "return_altar_test.sic")
	p := NewParser(lx)
	prog := p.ParseProgram()
	if len(frames) > 0 {
		prog = ownershipProgramView(prog, frames[0])
	}

	if errs := p.Errors(); len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs)
	}

	main := findWork(prog, "MAIN")

	if main == nil {
		t.Fatal("MAIN WORK not found")
	}

	if _, err := execWork(
		prog, main, parent, true,
	); err != nil {
		t.Fatalf("ALTAR registration failed: %v", err)
	}

	return srv.mux
}

func TestReturnAltar(t *testing.T) {
	forms := []struct {
		name    string
		keyword string
	}{
		{"SendBack", "SEND BACK "},
		{"Thus", "THUS WE ANSWER WITH "},
	}

	cases := []struct {
		name        string
		body        string
		status      int
		response    string
		contentType string
		header      string
	}{
		{
			name:     "Direct",
			body:     `{{RETURN}}"returned".`,
			status:   200,
			response: "returned\n",
		},
		{
			name: "Nested",
			body: `
    IF 1 EQUALS 1 THEN:
        {{RETURN}}"nested".
    END.
    RAISE OMEN "unreachable".
`,
			status:   200,
			response: "nested\n",
		},
		{
			name: "Empty",
			body: `
    IF 1 EQUALS 1 THEN:
        {{RETURN}}"".
    END.
    RAISE OMEN "unreachable".
`,
			status:   200,
			response: "",
		},
		{
			name: "NormalCompletion",
			body: `
    LET SIGIL COMPLETED BE "yes".
`,
			status:   200,
			response: "OK\n",
		},
		{
			name: "ResponseControls",
			body: `
    INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    INVISIBLE SIGIL RESPONSE_CONTENT_TYPE BE "application/json".
    INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "verified".
    {{RETURN}}"123".
`,
			status:      201,
			response:    "123\n",
			contentType: "application/json",
			header:      "verified",
		},
		{
			name: "BodyOverride",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "override".
    {{RETURN}}"original".
`,
			status:   200,
			response: "override\n",
		},
		{
			name: "EmptyOverride",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "".
    {{RETURN}}"original".
`,
			status:   200,
			response: "",
		},
		{
			name: "WhitespaceOverride",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "   ".
    {{RETURN}}"original".
`,
			status:   200,
			response: "   \n",
		},
		{
			name: "OverrideWithoutReturn",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "override".
`,
			status:   200,
			response: "override\n",
		},
		{
			name: "EphemeralControls",
			body: `
    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_BODY BE "temporary".
    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "temporary".
    {{RETURN}}"persistent".
`,
			status:   200,
			response: "persistent\n",
		},
		{
			name: "RestoredControls",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "original".
    INVISIBLE SIGIL RESPONSE_STATUS BE "202".
    INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "original".

    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_BODY BE "temporary".
    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    LET EPHEMERAL INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "temporary".

    {{RETURN}}"returned".
`,
			status:   202,
			response: "original\n",
			header:   "original",
		},
		{
			name: "UnhandledOmen",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "rejected".
    INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "rejected".
    RAISE OMEN "request_failure".
    {{RETURN}}"unreachable".
`,
			status:   500,
			response: "internal error\n",
		},
		{
			name: "RuntimeFailure",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "rejected".
    INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "rejected".
    LET SIGIL VALUE BE SIGIL MISSING_PROBE.
    {{RETURN}}"unreachable".
`,
			status:   500,
			response: "internal error\n",
		},
		{
			name: "ReleasedChamber",
			body: `
    CHAMBER LOCAL_SCOPE:
        ENTANGLE CORE local_core WITH "STACK".
        RELEASE local_core.
        {{RETURN}}"validated".
    ENDCHAMBER.
    RAISE OMEN "unreachable".
`,
			status:   200,
			response: "validated\n",
		},
		{
			name: "UnreleasedChamber",
			body: `
    INVISIBLE SIGIL RESPONSE_BODY BE "rejected".
    INVISIBLE SIGIL RESPONSE_STATUS BE "201".
    INVISIBLE SIGIL RESPONSE_HEADER_X_Probe BE "rejected".

    CHAMBER LOCAL_SCOPE:
        ENTANGLE CORE local_core WITH "STACK".
        {{RETURN}}"invalid".
        RELEASE local_core.
    ENDCHAMBER.
`,
			status:   500,
			response: "internal error\n",
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					frame := map[string]bool{"parent_core": true}

					body := strings.ReplaceAll(
						tc.body,
						"{{RETURN}}",
						form.keyword,
					)

					works := `
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
` + body + `
ENDWORK.
`

					mux := registerReturnAltar(
						t,
						`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
						works,
						fixtureNewSigilTable(),
						frame,
					)

					req := httptest.NewRequest(
						http.MethodGet,
						"/probe",
						nil,
					)

					rec := httptest.NewRecorder()
					mux.ServeHTTP(rec, req)

					if rec.Code != tc.status {
						t.Errorf(
							"status: got %d, want %d",
							rec.Code, tc.status,
						)
					}

					if got := rec.Body.String(); got != tc.response {
						t.Errorf(
							"body: got %q, want %q",
							got, tc.response,
						)
					}

					expectedType := tc.contentType
					if expectedType == "" {
						expectedType = "text/plain; charset=utf-8"
					}

					if got := rec.Header().Get("Content-Type"); got != expectedType {
						t.Errorf(
							"content type: got %q, want %q",
							got, expectedType,
						)
					}

					if got := rec.Header().Get("X-Probe"); got != tc.header {
						t.Errorf(
							"header: got %q, want %q",
							got, tc.header,
						)
					}

					if len(frame) != 1 || !frame["parent_core"] {
						t.Error("ownership frame leaked")
					}
				})
			}
		})
	}
}

func TestReturnAltarInline(t *testing.T) {
	cases := []struct {
		name   string
		expr   string
		status int
		body   string
	}{
		{
			"Nonempty",
			`"inline"`,
			200,
			"inline\n",
		},
		{
			"Empty",
			`""`,
			200,
			"",
		},
		{
			"Whitespace",
			`"   "`,
			200,
			"   \n",
		},
		{
			"Failure",
			`SIGIL MISSING_PROBE`,
			500,
			"internal error\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			routes := `ROUTE GET "/probe" TO SEND BACK ` +
				tc.expr + `.`

			mux := registerReturnAltar(
				t,
				routes,
				"",
				fixtureNewSigilTable(),
			)

			rec := httptest.NewRecorder()

			mux.ServeHTTP(
				rec,
				httptest.NewRequest(
					http.MethodGet, "/probe", nil,
				),
			)

			if rec.Code != tc.status {
				t.Errorf(
					"status: got %d, want %d",
					rec.Code, tc.status,
				)
			}

			if got := rec.Body.String(); got != tc.body {
				t.Errorf(
					"body: got %q, want %q",
					got, tc.body,
				)
			}
		})
	}
}

func TestReturnAltarRequestIsolation(t *testing.T) {
	parent := fixtureSigilTableFromEntries(map[string]string{
		"SHARED": "parent",
	})

	works := `
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
    LET SIGIL OBSERVED BE SHARED.
    LET SIGIL SHARED BE "child".
    LET SIGIL CHILD_ONLY BE "private".
    LET EPHEMERAL INVISIBLE SIGIL TEMP BE "temporary".

    SEND BACK OBSERVED.
ENDWORK.
`

	mux := registerReturnAltar(
		t,
		`ROUTE GET "/probe" TO WORK ALTAR_RETURN_PROBE.`,
		works,
		parent,
	)

	for i := 0; i < 5; i++ {
		rec := httptest.NewRecorder()

		mux.ServeHTTP(
			rec,
			httptest.NewRequest(
				http.MethodGet, "/probe", nil,
			),
		)

		if rec.Code != 200 {
			t.Errorf(
				"request %d: status %d",
				i, rec.Code,
			)
		}

		if got := rec.Body.String(); got != "parent\n" {
			t.Errorf(
				"request %d: unexpected body %q",
				i, got,
			)
		}

		assertLifetimeValue(
			t, parent, "SHARED", "parent",
		)

		for _, name := range []string{
			"OBSERVED",
			"CHILD_ONLY",
			"REQUEST_METHOD",
			"REQUEST_PATH",
		} {
			if _, exists := fixtureLookupSigilEntry(parent, name); exists {
				t.Errorf(
					"request state escaped: %s",
					name,
				)
			}
		}

		assertEphemeralRemoved(t, parent, "TEMP")
	}
}
