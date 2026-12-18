package compiler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestAssociatedMetadataExpiredInheritedAnswer(t *testing.T) {
	value := valueFromText("old sample")
	value.observation = newObservationMetadata("SIMULATED", time.Unix(1000, 0), time.Second, true)
	parent := newSigilTable()
	storeSigilBinding(parent, "sample", canonicalEntry(value), false)
	route := canonical.AltarRoute{
		Answer: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "sample"},
	}
	handler := newCanonicalRouteHandler("metadata.sic", nil, route, parent)
	response := httptest.NewRecorder()
	handler(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusInternalServerError || response.Body.String() != "internal error\n" {
		t.Fatalf("expired inherited sample published: %d %q", response.Code, response.Body.String())
	}
}
