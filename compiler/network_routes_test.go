package compiler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func routeProbe(
	method, path, response string,
) altarRoute {
	return altarRoute{
		method: method,
		path:   path,
		handler: func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			writeAltarResponse(
				w, response, newSigilTable(),
			)
		},
	}
}

func routeAssert(
	t *testing.T,
	handler http.Handler,
	method, path string,
	status int,
	body, allow string,
) {
	t.Helper()

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(
		recorder,
		httptest.NewRequest(method, path, nil),
	)

	if recorder.Code != status ||
		recorder.Body.String() != body ||
		recorder.Header().Get("Allow") != allow {
		t.Fatalf(
			"%s %s: got %d %q Allow=%q; want %d %q Allow=%q",
			method, path,
			recorder.Code,
			recorder.Body.String(),
			recorder.Header().Get("Allow"),
			status, body, allow,
		)
	}
}

func routeNewService() *altarServer {
	return &altarServer{
		addr:       "127.0.0.1:0",
		mux:        http.NewServeMux(),
		registered: make(map[string]bool),
	}
}

func TestNetworkRoutesMethodIdentity(t *testing.T) {
	mux, identities, err := buildAltarDispatch(
		[]altarRoute{
			routeProbe("GET", "/probe", "GET"),
			routeProbe("POST", "/probe", "POST"),
			routeProbe("PUT", "/probe", "PUT"),
			routeProbe("DELETE", "/probe", "DELETE"),
			routeProbe("GET", "/health", "ALIVE"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(identities) != 5 {
		t.Fatal("route identities collapsed")
	}

	for _, method := range []string{
		"GET", "POST", "PUT", "DELETE",
	} {
		routeAssert(
			t, mux, method, "/probe",
			200, method+"\n", "",
		)
	}

	for _, method := range []string{
		"HEAD", "OPTIONS", "PATCH",
	} {
		routeAssert(
			t, mux, method, "/probe",
			405, "method not allowed\n",
			"DELETE, GET, POST, PUT",
		)
	}

	routeAssert(
		t, mux, "GET", "/unknown",
		404, "404 page not found\n", "",
	)
}

func TestNetworkRoutesPatternCompatibility(t *testing.T) {
	mux, _, err := buildAltarDispatch(
		[]altarRoute{
			routeProbe("GET", "/tree/", "SUBTREE"),
			routeProbe("GET", "/tree/exact", "EXACT"),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	routeAssert(
		t, mux, "GET", "/tree/child",
		200, "SUBTREE\n", "",
	)

	routeAssert(
		t, mux, "GET", "/tree/exact",
		200, "EXACT\n", "",
	)

	native := http.NewServeMux()

	native.HandleFunc(
		"/tree/",
		routeProbe(
			"GET", "/tree/", "SUBTREE",
		).handler,
	)

	native.HandleFunc(
		"/tree/exact",
		routeProbe(
			"GET", "/tree/exact", "EXACT",
		).handler,
	)

	expected := httptest.NewRecorder()
	actual := httptest.NewRecorder()

	native.ServeHTTP(
		expected,
		httptest.NewRequest("GET", "/tree", nil),
	)

	mux.ServeHTTP(
		actual,
		httptest.NewRequest("GET", "/tree", nil),
	)

	t.Logf(
		"Native redirect: %d %q; SIC redirect: %d %q",
		expected.Code,
		expected.Header().Get("Location"),
		actual.Code,
		actual.Header().Get("Location"),
	)

	if expected.Code != http.StatusMovedPermanently &&
		expected.Code != http.StatusTemporaryRedirect {
		t.Fatalf(
			"unexpected native redirect: %d",
			expected.Code,
		)
	}

	if expected.Header().Get("Location") != "/tree/" {
		t.Fatal("native redirect destination changed")
	}

	if actual.Code != expected.Code ||
		actual.Header().Get("Location") !=
			expected.Header().Get("Location") ||
		actual.Body.String() != expected.Body.String() {
		t.Fatalf(
			"redirect mismatch: native=%d %q %q; SIC=%d %q %q",
			expected.Code,
			expected.Header().Get("Location"),
			expected.Body.String(),
			actual.Code,
			actual.Header().Get("Location"),
			actual.Body.String(),
		)
	}
}

func TestNetworkRoutesInvalidCollections(t *testing.T) {
	cases := [][]altarRoute{
		{
			routeProbe("GET", "/same", "A"),
			routeProbe("GET", "/same", "B"),
		},
		{
			routeProbe("GET", "/valid", "A"),
			routeProbe("GET", "invalid", "B"),
		},
		{
			routeProbe("GET", "/valid", "A"),
			routeProbe("PATCH", "/invalid", "B"),
		},
		{
			routeProbe("GET", "/valid", "A"),
			routeProbe("GET", "/{broken", "B"),
		},
		{
			routeProbe("GET", "/{x}/b", "A"),
			routeProbe("GET", "/a/{y}", "B"),
		},
		{
			routeProbe("GET", "/valid", "A"),
			{method: "GET", path: "/nil"},
		},
	}

	for index, routes := range cases {
		mux, identities, err := buildAltarDispatch(routes)

		if err == nil || mux != nil || identities != nil {
			t.Fatalf(
				"invalid collection %d published",
				index,
			)
		}
	}
}

func TestNetworkRoutesFailedBindPublication(t *testing.T) {
	occupied, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer occupied.Close()

	srv := routeNewService()
	srv.addr = occupied.Addr().String()

	t.Cleanup(func() {
		shutdownLifecycleProbe(t, srv)
	})

	err = srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/unpublished", "NO"),
		},
	)

	if err == nil {
		t.Fatal("occupied listener activated")
	}

	if srv.routeRegistry == nil {
		t.Fatal("expected reusable internal registry")
	}

	if srv.routeRegistry.current.Load() != nil ||
		len(srv.routeRegistry.routes) != 0 ||
		len(srv.registered) != 0 {
		t.Fatal("failed bind published candidate")
	}

	routeAssert(
		t, srv.mux, "GET", "/unpublished",
		404, "404 page not found\n", "",
	)

	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}

	err = srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/health", "ALIVE"),
		},
	)

	if err != nil {
		t.Fatal("retry:", err)
	}

	readLifecycleProbe(t, srv.boundAddress())

	routeAssert(
		t, srv.mux, "GET", "/unpublished",
		404, "404 page not found\n", "",
	)
}

func TestNetworkRoutesExtension(t *testing.T) {
	srv := routeNewService()
	srv.started = true

	if err := srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/first", "FIRST"),
		},
	); err != nil {
		t.Fatal(err)
	}

	previous := srv.routeRegistry.current.Load()

	err := srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/unpublished", "NO"),
			routeProbe("GET", "/first", "DUPLICATE"),
		},
	)

	if err == nil {
		t.Fatal("duplicate extension accepted")
	}

	if srv.routeRegistry.current.Load() != previous ||
		len(srv.registered) != 1 {
		t.Fatal("failed extension altered registry")
	}

	routeAssert(
		t, srv.mux, "GET", "/unpublished",
		404, "404 page not found\n", "",
	)

	if err := srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("POST", "/first", "POST"),
			routeProbe("GET", "/second", "SECOND"),
		},
	); err != nil {
		t.Fatal(err)
	}

	routeAssert(
		t, srv.mux, "GET", "/first",
		200, "FIRST\n", "",
	)

	routeAssert(
		t, srv.mux, "POST", "/first",
		200, "POST\n", "",
	)

	routeAssert(
		t, srv.mux, "GET", "/second",
		200, "SECOND\n", "",
	)

	// A previously acquired immutable generation
	// remains unchanged after the extension.
	routeAssert(
		t, previous, "POST", "/first",
		405, "method not allowed\n", "GET",
	)

	routeAssert(
		t, previous, "GET", "/second",
		404, "404 page not found\n", "",
	)
}

func routeLegacyIsolation(t *testing.T) {
	t.Helper()

	altarMu.Lock()
	previous := globalAltar
	globalAltar = nil
	altarMu.Unlock()

	t.Cleanup(func() {
		altarMu.Lock()
		current := globalAltar
		globalAltar = previous
		altarMu.Unlock()

		if current != nil {
			shutdownLifecycleProbe(t, current)
		}
	})
}

func routeLegacyDeclaration(
	t *testing.T,
	address, header, routes, works string,
	parent sigilTable,
) error {
	t.Helper()

	source := `LANGUAGE "SIC 1.0".
SCROLL route_qualification
MODE CHANT.

WORK MAIN WITH SIGIL UNUSED AS TEXT:
    ALTAR AT "` + address + `" ` + header + `:
` + routes + `
    ENDALTAR.
ENDWORK.

` + works

	parser := NewParser(
		NewLexer(source, "route_qualification.sic"),
	)

	prog := parser.ParseProgram()

	if len(parser.Errors()) != 0 {
		t.Fatalf(
			"fixture parse errors: %v",
			parser.Errors(),
		)
	}

	main := findWork(prog, "MAIN")

	if main == nil {
		t.Fatal("fixture MAIN not found")
	}

	_, err := execWork(
		prog, main, parent, true,
	)

	return err
}

func routeLegacyCurrent() *altarServer {
	altarMu.Lock()
	defer altarMu.Unlock()

	return globalAltar
}

func routeActualHTTP(
	t *testing.T,
	address, method, path string,
	expectedStatus int,
	expectedBody string,
) {
	t.Helper()

	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
		},
	}

	request, err := http.NewRequest(
		method,
		"http://"+address+path,
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	response, err := client.Do(request)

	if err != nil {
		t.Fatal(err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		t.Fatal(err)
	}

	if response.StatusCode != expectedStatus ||
		string(body) != expectedBody {
		t.Fatalf(
			"%s %s: %d %q",
			method, path,
			response.StatusCode, string(body),
		)
	}
}

func TestNetworkRoutesLegacyMixedDispatch(t *testing.T) {
	routeLegacyIsolation(t)

	err := routeLegacyDeclaration(
		t, "127.0.0.1:0", "",
		`ROUTE GET "/probe" TO WORK OBSERVE.
         ROUTE POST "/probe" TO SEND BACK "POST".`,
		`WORK OBSERVE WITH SIGIL UNUSED AS TEXT:
             SEND BACK "GET".
         ENDWORK.`,
		newSigilTable(),
	)

	if err != nil {
		t.Fatal(err)
	}

	srv := routeLegacyCurrent()

	if srv == nil || srv.boundAddress() == "" {
		t.Fatal("valid service not activated")
	}

	address := srv.boundAddress()

	routeActualHTTP(
		t, address, "GET", "/probe",
		200, "GET\n",
	)

	routeActualHTTP(
		t, address, "POST", "/probe",
		200, "POST\n",
	)

	routeAssert(
		t, srv.mux, "PUT", "/probe",
		405, "method not allowed\n", "GET, POST",
	)
}

func TestNetworkRoutesLegacyFailureNonpublication(t *testing.T) {
	routeLegacyIsolation(t)

	address := "127.0.0.1:0"

	cases := []string{
		`ROUTE GET "/first" TO SEND BACK "FIRST".
         ROUTE GET "/first" TO SEND BACK "DUPLICATE".`,

		`ROUTE GET "/first" TO SEND BACK "FIRST".
         ROUTE GET "invalid" TO SEND BACK "INVALID".`,

		`ROUTE GET "/first" TO SEND BACK "FIRST".
         SEAL "misplaced".`,
	}

	for index, routes := range cases {
		err := routeLegacyDeclaration(
			t, address, "", routes, "",
			newSigilTable(),
		)

		if err == nil {
			t.Fatalf(
				"invalid declaration %d accepted",
				index,
			)
		}

		if routeLegacyCurrent() != nil {
			t.Fatalf(
				"invalid declaration %d published service",
				index,
			)
		}

		if index == 2 {
			var omen *omenError

			if !errors.As(err, &omen) ||
				omen.name != "altar_seal_in_body" {
				t.Fatalf(
					"misplaced seal consequence: %v",
					err,
				)
			}
		}
	}

	if err := routeLegacyDeclaration(
		t, address, "",
		`ROUTE GET "/health" TO SEND BACK "ALIVE".`,
		"", newSigilTable(),
	); err != nil {
		t.Fatal("valid retry:", err)
	}

	readLifecycleProbe(
		t, routeLegacyCurrent().boundAddress(),
	)
}

func TestNetworkRoutesLegacyBindFailure(t *testing.T) {
	routeLegacyIsolation(t)

	occupied, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)

	if err != nil {
		t.Fatal(err)
	}

	defer occupied.Close()

	address := occupied.Addr().String()

	routes :=
		`ROUTE GET "/health" TO SEND BACK "ALIVE".`

	err = routeLegacyDeclaration(
		t, address, `SEAL "first_key"`,
		routes, "", newSigilTable(),
	)

	if err == nil ||
		routeLegacyCurrent() != nil {
		t.Fatal("failed bind published singleton")
	}

	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}

	err = routeLegacyDeclaration(
		t, address, `SEAL "second_key"`,
		routes, "", newSigilTable(),
	)

	if err != nil {
		t.Fatal("bind retry:", err)
	}

	srv := routeLegacyCurrent()

	if srv == nil || srv.seal != "second_key" {
		t.Fatal("failed bind retained obsolete authority")
	}

	readLifecycleProbe(t, srv.boundAddress())
}

func TestNetworkRoutesLegacySealedExtension(t *testing.T) {
	routeLegacyIsolation(t)

	address := "127.0.0.1:0"
	parent := newSigilTable()

	err := routeLegacyDeclaration(
		t, address, `SEAL "altar_key"`,
		`ROUTE GET "/first" TO SEND BACK "FIRST".`,
		"", parent,
	)

	if err != nil {
		t.Fatal(err)
	}

	srv := routeLegacyCurrent()
	bound := srv.boundAddress()
	previous := srv.routeRegistry.current.Load()

	for _, header := range []string{
		"",
		`SEAL "wrong_key"`,
	} {
		err := routeLegacyDeclaration(
			t, address, header,
			`ROUTE GET "/denied" TO SEND BACK "NO".`,
			"", parent,
		)

		var omen *omenError

		if !errors.As(err, &omen) ||
			omen.name != "sealed_altar" {
			t.Fatalf(
				"incorrect authority failure: %v",
				err,
			)
		}

		if srv.routeRegistry.current.Load() != previous {
			t.Fatal("denied extension altered dispatch")
		}
	}

	err = routeLegacyDeclaration(
		t, address, `SEAL "altar_key"`,
		`ROUTE GET "/unpublished" TO SEND BACK "NO".
         ROUTE GET "/first" TO SEND BACK "DUPLICATE".`,
		"", parent,
	)

	if err == nil ||
		srv.routeRegistry.current.Load() != previous {
		t.Fatal("failed authorized extension published")
	}

	err = routeLegacyDeclaration(
		t, address, `SEAL "altar_key"`,
		`ROUTE GET "/second" TO SEND BACK "SECOND".`,
		"", parent,
	)

	if err != nil {
		t.Fatal(err)
	}

	if routeLegacyCurrent() != srv ||
		srv.boundAddress() != bound {
		t.Fatal("extension replaced service or listener")
	}

	routeActualHTTP(
		t, bound, "GET", "/first",
		200, "FIRST\n",
	)

	routeActualHTTP(
		t, bound, "GET", "/second",
		200, "SECOND\n",
	)

	for _, path := range []string{
		"/denied", "/unpublished",
	} {
		routeActualHTTP(
			t, bound, "GET", path,
			404, "404 page not found\n",
		)
	}
}

func TestNetworkRoutesLegacySnapshotTiming(t *testing.T) {
	parent := newSigilTable()

	writeSigilEntry(parent, "reading", "INITIAL")

	mux := registerReturnAltar(
		t,
		`ROUTE GET "/reading" TO SEND BACK reading.`,
		"",
		parent,
	)

	routeAssert(
		t, mux, "GET", "/reading",
		200, "INITIAL\n", "",
	)

	writeSigilEntry(parent, "reading", "UPDATED")

	routeAssert(
		t, mux, "GET", "/reading",
		200, "UPDATED\n", "",
	)
}

func TestNetworkRoutesLegacyUnknownWork(t *testing.T) {
	mux := registerReturnAltar(
		t,
		`ROUTE GET "/missing" TO WORK NONEXISTENT.`,
		"",
		newSigilTable(),
	)

	routeAssert(
		t, mux, "GET", "/missing",
		404, "handler not found\n", "",
	)
}

func TestNetworkRoutesLegacyProtectedResponse(t *testing.T) {
	mux := registerReturnAltar(
		t,
		`ROUTE GET "/protected" TO SEND BACK REQUEST_PATH.`,
		"",
		newSigilTable(),
	)

	routeAssert(
		t, mux, "GET", "/protected",
		200, "[REDACTED]\n", "",
	)
}

func TestNetworkRoutesShutdownPublication(t *testing.T) {
	srv := routeNewService()

	entered := make(chan struct{}, 1)
	released := make(chan struct{})

	var once sync.Once

	release := func() {
		once.Do(func() {
			close(released)
		})
	}

	t.Cleanup(func() {
		release()
		shutdownLifecycleProbe(t, srv)
	})

	active := altarRoute{
		method: "GET",
		path:   "/active",
		handler: func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			entered <- struct{}{}

			select {
			case <-released:
				writeAltarResponse(
					w, "COMPLETED", newSigilTable(),
				)
			case <-r.Context().Done():
				return
			}
		},
	}

	if err := srv.publishAltarRoutes(
		[]altarRoute{active},
	); err != nil {
		t.Fatal(err)
	}

	previous := srv.routeRegistry.current.Load()
	address := srv.boundAddress()

	result := make(chan error, 1)

	go func() {
		client := &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				DisableKeepAlives: true,
			},
		}

		response, err := client.Get(
			"http://" + address + "/active",
		)

		if err != nil {
			result <- err
			return
		}

		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)

		if err == nil &&
			(response.StatusCode != 200 ||
				string(body) != "COMPLETED\n") {
			err = fmt.Errorf(
				"active response corrupted",
			)
		}

		result <- err
	}()

	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not enter handler")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Millisecond,
	)

	err := srv.shutdown(ctx)
	cancel()

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("shutdown deadline: %v", err)
	}

	err = srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/denied", "NO"),
		},
	)

	if err == nil {
		t.Fatal("publication during shutdown accepted")
	}

	if srv.routeRegistry.current.Load() != previous ||
		len(srv.registered) != 1 {
		t.Fatal("shutdown rejection altered routes")
	}

	release()

	awaitLifecycleResult(t, result)

	shutdownLifecycleProbe(t, srv)

	if err := srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/health", "ALIVE"),
		},
	); err != nil {
		t.Fatal("restart publication:", err)
	}

	readLifecycleProbe(t, srv.boundAddress())

	routeAssert(
		t, srv.mux, "GET", "/denied",
		404, "404 page not found\n", "",
	)
}

func TestNetworkRoutesConcurrentPublication(t *testing.T) {
	srv := routeNewService()
	srv.started = true

	if err := srv.publishAltarRoutes(
		[]altarRoute{
			routeProbe("GET", "/stable", "STABLE"),
		},
	); err != nil {
		t.Fatal(err)
	}

	const readers = 32
	const requests = 64
	const extensions = 32

	failures := make(chan error, readers+extensions)

	start := make(chan struct{})

	var wg sync.WaitGroup

	wg.Add(readers + extensions)

	for index := 0; index < readers; index++ {
		go func() {
			defer wg.Done()
			<-start

			for n := 0; n < requests; n++ {
				recorder := httptest.NewRecorder()

				srv.mux.ServeHTTP(
					recorder,
					httptest.NewRequest(
						"GET", "/stable", nil,
					),
				)

				if recorder.Code != 200 ||
					recorder.Body.String() != "STABLE\n" {
					failures <- fmt.Errorf(
						"published route disrupted",
					)
					return
				}
			}
		}()
	}

	for index := 0; index < extensions; index++ {
		go func(index int) {
			defer wg.Done()
			<-start

			path := fmt.Sprintf(
				"/extension/%d", index,
			)

			if err := srv.publishAltarRoutes(
				[]altarRoute{
					routeProbe("GET", path, "ADDED"),
					routeProbe("POST", path, "POST"),
				},
			); err != nil {
				failures <- err
			}
		}(index)
	}

	close(start)
	wg.Wait()
	close(failures)

	for err := range failures {
		t.Error(err)
	}

	if len(srv.registered) != 1+extensions*2 {
		t.Fatal("concurrent extension identities lost")
	}

	for index := 0; index < extensions; index++ {
		path := fmt.Sprintf(
			"/extension/%d", index,
		)

		routeAssert(
			t, srv.mux, "GET", path,
			200, "ADDED\n", "",
		)

		routeAssert(
			t, srv.mux, "POST", path,
			200, "POST\n", "",
		)
	}

	t.Logf(
		"Concurrent request checks: %d; concurrent extensions: %d",
		readers*requests, extensions,
	)
}

func TestNetworkRoutesAllowDeterminism(t *testing.T) {
	routes := []altarRoute{
		routeProbe("POST", "/probe", "POST"),
		routeProbe("DELETE", "/probe", "DELETE"),
		routeProbe("GET", "/probe", "GET"),
	}

	for index := 0; index < 64; index++ {
		mux, _, err := buildAltarDispatch(routes)

		if err != nil {
			t.Fatal(err)
		}

		recorder := httptest.NewRecorder()

		mux.ServeHTTP(
			recorder,
			httptest.NewRequest(
				"OPTIONS", "/probe", nil,
			),
		)

		if recorder.Code != 405 ||
			recorder.Header().Get("Allow") !=
				"DELETE, GET, POST" ||
			strings.TrimSpace(
				recorder.Body.String(),
			) != "method not allowed" {
			t.Fatal("unstable method rejection")
		}
	}
}

func TestNetworkRoutesNativeTransportParity(t *testing.T) {
	routes := []altarRoute{
		routeProbe("GET", "/tree/", "SUBTREE"),
		routeProbe("POST", "/tree/", "POST"),
		routeProbe("GET", "/tree/exact", "EXACT"),
	}

	native := http.NewServeMux()

	native.HandleFunc(
		"/tree/",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case "GET":
				writeAltarResponse(
					w, "SUBTREE", newSigilTable(),
				)
			case "POST":
				writeAltarResponse(
					w, "POST", newSigilTable(),
				)
			default:
				w.Header().Set("Allow", "GET, POST")

				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
			}
		},
	)

	native.HandleFunc(
		"/tree/exact",
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" {
				w.Header().Set("Allow", "GET")

				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)

				return
			}

			writeAltarResponse(
				w, "EXACT", newSigilTable(),
			)
		},
	)

	srv := routeNewService()

	// Existing registration-only fixture convention.
	srv.started = true

	if err := srv.publishAltarRoutes(routes); err != nil {
		t.Fatal(err)
	}

	generation := srv.routeRegistry.current.Load()

	if generation == nil {
		t.Fatal("missing dispatch generation")
	}

	cases := []struct {
		method string
		target string
	}{
		{"GET", "/tree"},
		{"POST", "/tree"},
		{"GET", "/tree?x=1"},
		{"GET", "/tree/"},
		{"POST", "/tree/"},
		{"GET", "/tree/child"},
		{"GET", "/tree/exact"},
		{"POST", "/tree/exact"},
		{"GET", "/tree//child"},
		{"GET", "/tree/./child"},
		{"GET", "/tree/../tree/child"},
		{"GET", "/unknown"},
		{"HEAD", "/tree/"},
		{"OPTIONS", "/tree/"},
	}

	observe := func(
		handler http.Handler,
		method, target string,
	) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()

		handler.ServeHTTP(
			recorder,
			httptest.NewRequest(
				method, target, nil,
			),
		)

		return recorder
	}

	candidates := []struct {
		name    string
		handler http.Handler
	}{
		{"dispatch", generation},
		{"service", srv.mux},
	}

	for _, tc := range cases {
		expected := observe(
			native, tc.method, tc.target,
		)

		for _, candidate := range candidates {
			actual := observe(
				candidate.handler,
				tc.method,
				tc.target,
			)

			same := actual.Code == expected.Code &&
				actual.Body.String() ==
					expected.Body.String()

			for _, header := range []string{
				"Location",
				"Allow",
				"Content-Type",
			} {
				if actual.Header().Get(header) !=
					expected.Header().Get(header) {
					same = false
				}
			}

			if !same {
				t.Errorf(
					"%s %s %s: native=%d %q %v; SIC=%d %q %v",
					candidate.name,
					tc.method,
					tc.target,
					expected.Code,
					expected.Body.String(),
					expected.Header(),
					actual.Code,
					actual.Body.String(),
					actual.Header(),
				)
			}
		}
	}

	t.Logf(
		"Native transport parity checks: %d",
		len(cases)*len(candidates),
	)
}
