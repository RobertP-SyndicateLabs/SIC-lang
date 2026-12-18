package compiler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/RobertP-SyndicateLabs/SIC-lang/canonical"
)

func TestMetadataMigrationExternalPublicationMatrix(t *testing.T) {
	now := time.Unix(2000, 0)
	fresh := newObservationMetadata("MEASURED", now.Add(-time.Second), time.Hour, true)
	stale := newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	invalid := newObservationMetadata("INVALID", now, time.Hour, true)
	cases := []*observationMetadata{nil, fresh, stale, invalid}
	for hi, history := range cases {
		for ci, candidate := range cases {
			e := &canonicalExecutor{observation: history}
			a := assessCanonicalAltarPublication(e, candidate, now)
			want := combineObservationMetadata(history, candidate)
			if !q36Same(a.dependency, want) || a.err != want.freshnessAt(now) {
				t.Fatalf("baseline combined validation changed: history=%d candidate=%d", hi, ci)
			}
			if a.comparison.historical != history.freshnessAt(now) ||
				a.comparison.candidate != candidate.freshnessAt(now) {
				t.Fatal("separate publication decision changed")
			}
			if e.observation != history {
				t.Fatal("assessment mutated history")
			}
			if a.err == nil && a.comparison.enforcedError() != nil {
				t.Fatal("combined validation weakened an independent rejection")
			}
		}
	}
}

func TestMetadataMigrationScopeFailurePrecedence(t *testing.T) {
	now := time.Now()
	sentinel := errors.New("persistent provider failure")
	scope := &observationScope{failure: sentinel}
	ctx := context.WithValue(context.Background(), observationScopeKey{}, scope)
	e := &canonicalExecutor{lifetime: newExecutionLifetime(ctx)}
	a := assessCanonicalAltarPublication(e, nil, now)
	if a.err != sentinel || a.comparison.agreement() != observationPublicationBothPermit {
		t.Fatal("scope failure bypassed")
	}
	e.observation = newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	a = assessCanonicalAltarPublication(e, nil, now)
	if !errors.Is(a.err, errObservationStale) || scope.failure != sentinel {
		t.Fatal("historical precedence or persistent failure changed")
	}
}

// The original handler logic is used as an independent differential
// reference. Both paths delegate cancellation to the existing host policy.
func q38BaselineFailure(w http.ResponseWriter, r *http.Request, lifetime executionLifetime, err error) bool {
	if altarLifetimeTerminated(w, r, lifetime, err) {
		return true
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return true
	}
	return false
}

func TestMetadataMigrationExternalConsequenceParity(t *testing.T) {
	ordinary := errors.New("PRIVATE_INTERNAL_FAILURE")
	cases := []error{
		nil, ordinary, errObservationStale, context.Canceled,
		context.DeadlineExceeded,
		&CanonicalRuntimeError{Source: "PRIVATE_SOURCE", Code: "C1-R008", Cause: ordinary},
		&CanonicalRuntimeError{Code: "C1-R018", Cause: context.Canceled},
	}
	for _, cancelRequest := range []bool{false, true} {
		for _, cancelLifetime := range []bool{false, true} {
			for _, failure := range cases {
				reqctx, reqcancel := context.WithCancel(context.Background())
				lifectx, lifecancel := context.WithCancel(context.Background())
				if cancelRequest {
					reqcancel()
				}
				if cancelLifetime {
					lifecancel()
				}
				req := httptest.NewRequest(http.MethodGet, "/status", nil).WithContext(reqctx)
				lifetime := newExecutionLifetime(lifectx)
				old, new := httptest.NewRecorder(), httptest.NewRecorder()
				before := q38BaselineFailure(old, req, lifetime, failure)
				after := canonicalAltarConsequenceHandled(new, req, lifetime, failure)
				reqcancel()
				lifecancel()
				if before != after || old.Code != new.Code || old.Body.String() != new.Body.String() ||
					!reflect.DeepEqual(old.Header(), new.Header()) {
					t.Fatalf("external consequence parity changed: request=%t lifetime=%t failure=%v", cancelRequest, cancelLifetime, failure)
				}
			}
		}
	}
}

func TestMetadataMigrationActualExternalFailure(t *testing.T) {
	now := time.Now()
	fresh := newObservationMetadata("MEASURED", now, time.Hour, true)
	stale := newObservationMetadata("SIMULATED", now.Add(-time.Minute), time.Second, true)
	for _, dep := range []*observationMetadata{nil, fresh, stale} {
		value := valueFromText("PRIVATE_OMEN")
		value.observation = dep
		// WORK is isolated from registration bindings; raise a literal OMEN
		// there, and independently qualify associated ANSWER publication.
		work := &canonical.Undertaking{
			Name: "Status", ReturnType: "TEXT",
			Body: []canonical.Instruction{{
				Kind:       canonical.Failure,
				Expression: &canonical.Expression{Kind: canonical.TextExpression, Value: "PRIVATE_OMEN"},
			}},
		}
		env := newSigilTable()
		storeSigilBinding(env, "status", canonicalEntry(value), false)
		routes := []canonical.AltarRoute{
			{Work: "Status"},
			{Answer: &canonical.Expression{Kind: canonical.ReferenceExpression, Value: "missing"}},
		}
		for _, route := range routes {
			handler := newCanonicalRouteHandler("PRIVATE_SOURCE", map[string]*canonical.Undertaking{"Status": work}, route, env)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/status", nil))
			if recorder.Code != http.StatusInternalServerError || recorder.Body.String() != "internal error\n" {
				t.Fatalf("failure disclosed diagnostic: status=%d body=%q", recorder.Code, recorder.Body.String())
			}
		}
		// A real associated ANSWER uses the normal publication path.
		handler := newCanonicalRouteHandler("source", nil, canonical.AltarRoute{Answer: q36Ref("status")}, env)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/status", nil))
		wantCode, wantBody := http.StatusOK, "PRIVATE_OMEN\n"
		if dep == stale {
			wantCode, wantBody = http.StatusInternalServerError, "internal error\n"
		}
		if recorder.Code != wantCode || recorder.Body.String() != wantBody {
			t.Fatalf("associated response changed: status=%d body=%q", recorder.Code, recorder.Body.String())
		}
	}
}

func TestMetadataMigrationGenerationResourceComposition(t *testing.T) {
	scope, filesystem := metadataLiveObservationScope(t)
	ctx := context.WithValue(context.Background(), observationScopeKey{}, scope)
	old, err := scope.generationValueFor(ctx, "memory.available")
	if err != nil {
		t.Fatal(err)
	}
	metadataWaitForNaturalExpiry(t, old.observation)
	fresh, err := scope.generationValueFor(ctx, "memory.available")
	if err != nil {
		t.Fatal(err)
	}
	if scope.generation != 2 || filesystem.memoryReads.Load() != 2 {
		t.Fatal("candidate generation did not reacquire")
	}
	now := time.Now()
	if old.observation.freshnessAt(now) == nil || fresh.observation.freshnessAt(now) != nil {
		t.Fatal("generation replacement renewed old dependency or yielded stale value")
	}

	e := &canonicalExecutor{lifetime: newExecutionLifetime(ctx)}
	frame := q36Frame(old, fresh)
	e.evaluateOutcome(q36Ref("a"), frame)
	latest := e.evaluateOutcome(q36Ref("b"), frame).value
	a := assessCanonicalAltarPublication(e, e.valuePublicationDependency(latest), now)
	if a.comparison.agreement() != observationPublicationHistoricalOnlyReject || a.err == nil {
		t.Fatal("historical gate retired before authorization")
	}

	e.evaluateOutcome(q36Binary(canonical.OpAdd), frame)
	independent := e.evaluateOutcome(&canonical.Expression{Kind: canonical.TextExpression, Value: "SERVICE READY"}, frame).value
	if independent.observation != nil || e.reachabilityObservation == nil {
		t.Fatal("resource continuation lost or contaminated independent value")
	}
	a = assessCanonicalAltarPublication(e, e.valuePublicationDependency(independent), now)
	if a.comparison.agreement() != observationPublicationBothReject || a.err == nil {
		t.Fatal("old resource continuation became publishable after replacement")
	}

	// Independent executor consuming only the fresh retained value.
	isolated := &canonicalExecutor{lifetime: newExecutionLifetime(ctx)}
	latest = isolated.evaluateOutcome(q36Ref("b"), frame).value
	a = assessCanonicalAltarPublication(isolated, isolated.valuePublicationDependency(latest), now)
	if a.err != nil || a.comparison.agreement() != observationPublicationBothPermit {
		t.Fatalf("fresh independent candidate rejected: %v", a.err)
	}
}
