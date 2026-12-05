package compiler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReturnAltarConfidentiality(t *testing.T) {
	const private = "altar_private_probe"
	const redacted = "[REDACTED]\n"

	forms := []struct {
		name    string
		keyword string
		inline  bool
	}{
		{"SendBack", "SEND BACK ", false},
		{"Thus", "THUS WE ANSWER WITH ", false},
		{"Inline", "SEND BACK ", true},
	}

	cases := []struct {
		name       string
		setup      string
		expression string
		want       string
		mappedOnly bool
	}{
		{
			name:       "PublicLiteral",
			expression: `"public_probe"`,
			want:       "public_probe\n",
		},
		{
			name:       "PublicInheritance",
			expression: "PUBLIC_VALUE",
			want:       "public_probe\n",
		},
		{
			name:       "ExplicitEmpty",
			expression: `""`,
			want:       "",
		},
		{
			name:       "PublicWhitespace",
			expression: `"   "`,
			want:       "   \n",
		},
		{
			name:       "RequestMethod",
			expression: "REQUEST_METHOD",
			want:       redacted,
		},
		{
			name:       "RequestPath",
			expression: "REQUEST_PATH",
			want:       redacted,
		},
		{
			name:       "RequestQuery",
			expression: "REQUEST_QUERY",
			want:       redacted,
		},
		{
			name:       "QueryParameter",
			expression: "Q_NAME",
			want:       redacted,
		},
		{
			name:       "RequestBody",
			expression: "REQUEST_BODY",
			want:       redacted,
		},
		{
			name:       "Concatenation",
			expression: `"prefix_" + REQUEST_BODY + "_suffix"`,
			want:       redacted,
		},
		{
			name:       "HandsTransformation",
			expression: "UPPER(REQUEST_BODY)",
			want:       redacted,
		},
		{
			name:       "NestedSummon",
			expression: "SUMMON WORK CHILD WITH SIGIL REQUEST_BODY",
			want:       redacted,
		},
		{
			name:       "LocalInvisible",
			setup:      `INVISIBLE SIGIL LOCAL_SECRET BE "` + private + `".`,
			expression: "LOCAL_SECRET",
			want:       redacted,
			mappedOnly: true,
		},
		{
			name: "EphemeralInvisible",
			setup: `
LET EPHEMERAL INVISIBLE SIGIL TEMP BE "` + private + `".
`,
			expression: "TEMP",
			want:       redacted,
			mappedOnly: true,
		},
	}

	for _, form := range forms {
		t.Run(form.name, func(t *testing.T) {
			for _, tc := range cases {
				if form.inline && tc.mappedOnly {
					continue
				}

				t.Run(tc.name, func(t *testing.T) {
					parent := fixtureSigilTableFromEntries(map[string]string{
						"PUBLIC_VALUE": "public_probe",
					})

					setSigilInvisible(
						parent, "PARENT_SECRET", private,
					)

					const route = `ROUTE POST "/private_probe" TO `

					works := `
WORK CHILD WITH SIGIL ARG AS TEXT:
    ` + form.keyword + `ARG.
    RAISE OMEN "unreachable_child".
ENDWORK.
`

					routes := route

					if form.inline {
						routes += form.keyword +
							tc.expression + "."
					} else {
						routes += "WORK ALTAR_RETURN_PROBE."

						works += `
WORK ALTAR_RETURN_PROBE WITH SIGIL UNUSED AS TEXT:
` + tc.setup + "\n" +
							form.keyword + tc.expression + `.
    RAISE OMEN "unreachable_handler".
ENDWORK.
`
					}

					mux := registerReturnAltar(
						t, routes, works, parent,
					)

					req := httptest.NewRequest(
						http.MethodPost,
						"/private_probe?name="+private,
						strings.NewReader(private),
					)

					rec := httptest.NewRecorder()
					mux.ServeHTTP(rec, req)

					if rec.Code != http.StatusOK {
						t.Errorf(
							"status: got %d, want 200",
							rec.Code,
						)
					}

					got := rec.Body.String()

					if strings.Contains(got, private) ||
						strings.Contains(
							got, strings.ToUpper(private),
						) {
						t.Error(
							"protected request data escaped HTTP boundary",
						)
					}

					if got != tc.want {
						t.Errorf(
							"body: got %q, want %q",
							got, tc.want,
						)
					}

					if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
						t.Errorf(
							"unexpected content type: %q",
							ct,
						)
					}

					if got := rec.Header().Get("X-Probe"); got != "" {
						t.Errorf(
							"unexpected response header: %q",
							got,
						)
					}

					assertLifetimeValue(
						t, parent, "PUBLIC_VALUE", "public_probe",
					)

					assertLifetimeValue(
						t, parent, "PARENT_SECRET", private,
					)

					if !isInvisibleSigil(parent, "PARENT_SECRET") {
						t.Error("parent confidentiality changed")
					}

					for _, name := range []string{
						"REQUEST_METHOD",
						"REQUEST_PATH",
						"REQUEST_QUERY",
						"REQUEST_BODY",
						"Q_NAME",
						"ARG",
						"LOCAL_SECRET",
						"TEMP",
					} {
						assertEphemeralRemoved(t, parent, name)
					}
				})
			}
		})
	}
}
